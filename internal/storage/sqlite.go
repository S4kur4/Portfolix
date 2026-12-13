package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	_ "modernc.org/sqlite"
)

const CurrentSchemaVersion = 2

// Risk profile app_settings keys matching v0.1.15 RiskProfilePersistence exactly.
const (
	KeyRiskLevel               = "risk_profile_level"
	KeyRiskConfigured          = "risk_profile_configured"
	KeyRiskVersion             = "risk_profile_version"
	KeyRiskPositionLimit       = "risk_position_limit"
	KeyRiskAssetLimit          = "risk_asset_limit"
	KeyRiskCryptoLimit         = "risk_crypto_limit"
	KeyRiskForeignCurrency     = "risk_foreign_currency_limit"
	KeyRiskLiquidityMin        = "risk_liquidity_minimum"
	KeyRiskGoal                = "risk_profile_goal"
	KeyRiskHorizon             = "risk_profile_horizon"
	KeyRiskExperience          = "risk_profile_experience"
	KeyRiskDrawdown            = "risk_profile_drawdown"
	KeyRiskReviewCadenceMonths = "risk_profile_review_cadence_months"
	KeyRiskUpdatedAt           = "risk_profile_updated_at"

	// v0.2.0 unified prose memory key (auto-migrates legacy ai_memory_items on first read).
	KeyAIUnifiedMemory          = "ai_unified_memory_summary"
	KeyAIUnifiedMemoryUpdatedAt = "ai_unified_memory_updated_at"
)

// Repository manages all 22 SQLite tables compatible with Portfolix v0.1.15 and v0.2.0.
type Repository struct {
	db   *sql.DB
	path string
	mu   sync.Mutex
}

// Open opens (or creates) the Portfolix SQLite database with WAL mode, 0700/0600 permissions, and full 22-table schema migration.
func Open(dbPath string) (*Repository, error) {
	if dbPath == "" {
		dbPath = core.DefaultDatabasePath("app.portfolix.mac")
	}
	isMemory := dbPath == ":memory:"
	isNew := true
	if !isMemory {
		if _, err := os.Stat(dbPath); err == nil {
			isNew = false
		}
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("create data directory: %w", err)
		}
		_ = os.Chmod(dir, 0o700)
	}

	dsn := dbPath
	if !isMemory {
		dsn = "file:" + dbPath + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // Serialize writes cleanly on SQLite.

	repo := &Repository{db: db, path: dbPath}
	if err := repo.configureAndMigrate(isNew, isMemory); err != nil {
		_ = db.Close()
		return nil, err
	}
	return repo, nil
}

// Path returns the filesystem path of the SQLite database.
func (r *Repository) Path() string { return r.path }

// DB exposes the underlying *sql.DB for internal read/transaction helpers.
func (r *Repository) DB() *sql.DB { return r.db }

// Close closes the underlying SQLite connection.
func (r *Repository) Close() error {
	if r == nil || r.db == nil {
		return nil
	}
	return r.db.Close()
}

func (r *Repository) configureAndMigrate(isNew, isMemory bool) error {
	pragmas := []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA busy_timeout = 5000",
	}
	if !isMemory {
		pragmas = append(pragmas, "PRAGMA journal_mode = WAL", "PRAGMA synchronous = NORMAL")
	}
	for _, p := range pragmas {
		if _, err := r.db.Exec(p); err != nil {
			return fmt.Errorf("pragma %q: %w", p, err)
		}
	}

	var userVer int
	if err := r.db.QueryRow("PRAGMA user_version").Scan(&userVer); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}

	if userVer < CurrentSchemaVersion {
		tx, err := r.db.Begin()
		if err != nil {
			return err
		}
		var dummy int
		hasExisting := tx.QueryRow("SELECT 1 FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' LIMIT 1").Scan(&dummy) == nil

		if err := applySchemaDDL(tx); err != nil {
			_ = tx.Rollback()
			return err
		}
		if isNew && !hasExisting {
			nowISO := time.Now().UTC().Format(time.RFC3339)
			_, _ = tx.Exec(`INSERT OR IGNORE INTO app_settings(key, value, updated_at) VALUES (?, ?, ?)`, domain.StarterStateKey, "pending", nowISO)
			_, _ = tx.Exec(`INSERT OR IGNORE INTO app_settings(key, value, updated_at) VALUES (?, ?, ?)`, domain.DemoStateSettingKey, "pending", nowISO)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", CurrentSchemaVersion)); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		if !isMemory {
			_ = os.Chmod(r.path, 0o600)
			_ = os.Chmod(r.path+"-wal", 0o600)
			_ = os.Chmod(r.path+"-shm", 0o600)
		}
	}
	return nil
}

// applySchemaDDL creates all 22 tables and indexes identical to Portfolix v0.1.15.
func applySchemaDDL(tx *sql.Tx) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS position_reconciliations (id TEXT PRIMARY KEY NOT NULL, asset_id TEXT NOT NULL, sequence INTEGER NOT NULL, payload_json TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS reconciliation_asset ON position_reconciliations(asset_id, sequence)`,
		`CREATE TABLE IF NOT EXISTS position_opening_balances (position_id TEXT PRIMARY KEY NOT NULL, payload_json TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS position_trades (id TEXT PRIMARY KEY NOT NULL, trade_date TEXT NOT NULL, payload_json TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS position_closures (
			id TEXT PRIMARY KEY NOT NULL,
			position_id TEXT NOT NULL,
			trade_date TEXT NOT NULL,
			fees_cny TEXT NOT NULL,
			reversed_at TEXT,
			payload_json TEXT NOT NULL
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_active_position_closure ON position_closures(position_id) WHERE reversed_at IS NULL`,
		`CREATE TABLE IF NOT EXISTS assets (
			id TEXT PRIMARY KEY NOT NULL,
			symbol TEXT NOT NULL,
			name TEXT NOT NULL,
			category TEXT NOT NULL,
			quote_currency TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE(symbol, category)
		)`,
		`CREATE TABLE IF NOT EXISTS positions (
			id TEXT PRIMARY KEY NOT NULL,
			asset_id TEXT NOT NULL UNIQUE REFERENCES assets(id),
			quantity TEXT NOT NULL,
			total_cost TEXT NOT NULL,
			average_cost TEXT NOT NULL,
			cost_currency TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS latest_quotes (
			asset_id TEXT PRIMARY KEY NOT NULL REFERENCES assets(id),
			price TEXT NOT NULL,
			currency TEXT NOT NULL,
			source TEXT NOT NULL,
			quote_time TEXT NOT NULL,
			fetched_at TEXT NOT NULL,
			freshness TEXT NOT NULL,
			weekly_trend_json TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS position_revisions (
			id TEXT PRIMARY KEY NOT NULL,
			position_id TEXT NOT NULL,
			operation TEXT NOT NULL,
			snapshot_json TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS portfolio_snapshots (
			snapshot_date TEXT PRIMARY KEY NOT NULL,
			total_value_cny TEXT NOT NULL,
			total_cost_cny TEXT NOT NULL,
			total_profit_cny TEXT NOT NULL,
			profit_rate TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS asset_price_snapshots (
			id TEXT PRIMARY KEY NOT NULL,
			asset_id TEXT NOT NULL,
			snapshot_date TEXT NOT NULL,
			name TEXT NOT NULL,
			symbol TEXT NOT NULL,
			category TEXT NOT NULL,
			quote_currency TEXT NOT NULL,
			quantity TEXT NOT NULL,
			average_cost TEXT NOT NULL,
			latest_price TEXT NOT NULL,
			market_value_cny TEXT NOT NULL,
			source TEXT NOT NULL,
			quote_time TEXT NOT NULL,
			freshness TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE(asset_id, snapshot_date)
		)`,
		`CREATE TABLE IF NOT EXISTS app_settings (
			key TEXT PRIMARY KEY NOT NULL,
			value TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_analysis_runs (
			id TEXT PRIMARY KEY NOT NULL,
			trigger TEXT NOT NULL,
			status TEXT NOT NULL,
			analysis_mode TEXT NOT NULL,
			model TEXT NOT NULL,
			provider TEXT NOT NULL,
			privacy_mode TEXT NOT NULL,
			risk_profile_version INTEGER NOT NULL,
			input_fingerprint TEXT NOT NULL,
			started_at TEXT NOT NULL,
			finished_at TEXT,
			used_fallback INTEGER NOT NULL,
			error_code TEXT,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_analysis_artifacts (
			run_id TEXT PRIMARY KEY NOT NULL REFERENCES ai_analysis_runs(id) ON DELETE CASCADE,
			input_json TEXT NOT NULL,
			research_results_json TEXT NOT NULL,
			research_brief_json TEXT NOT NULL,
			raw_report_json TEXT NOT NULL,
			repaired_report_json TEXT,
			final_report_json TEXT NOT NULL,
			guardrail_result_json TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_analysis_reports (
			id TEXT PRIMARY KEY NOT NULL,
			run_id TEXT NOT NULL REFERENCES ai_analysis_runs(id) ON DELETE CASCADE,
			prompt_version TEXT NOT NULL,
			risk_profile_version INTEGER NOT NULL,
			generated_at TEXT NOT NULL,
			report_json TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_agent_run_traces (
			run_id TEXT PRIMARY KEY NOT NULL REFERENCES ai_analysis_runs(id) ON DELETE CASCADE,
			trace_json TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_agent_evidence_ledgers (
			run_id TEXT PRIMARY KEY NOT NULL REFERENCES ai_analysis_runs(id) ON DELETE CASCADE,
			evidence_json TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_agent_loop_states (
			run_id TEXT PRIMARY KEY NOT NULL REFERENCES ai_analysis_runs(id) ON DELETE CASCADE,
			state_json TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_analysis_sources (
			id TEXT PRIMARY KEY NOT NULL,
			run_id TEXT NOT NULL REFERENCES ai_analysis_runs(id) ON DELETE CASCADE,
			report_id TEXT NOT NULL REFERENCES ai_analysis_reports(id) ON DELETE CASCADE,
			title TEXT NOT NULL,
			url TEXT NOT NULL,
			domain TEXT NOT NULL,
			asset_name TEXT NOT NULL,
			credibility TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_guardrail_results (
			id TEXT PRIMARY KEY NOT NULL,
			run_id TEXT NOT NULL REFERENCES ai_analysis_runs(id) ON DELETE CASCADE,
			validator TEXT NOT NULL,
			status TEXT NOT NULL,
			result_json TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_analysis_chat_messages (
			id TEXT PRIMARY KEY NOT NULL,
			created_at TEXT NOT NULL,
			payload_json TEXT NOT NULL,
			thread_id TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS ai_chat_threads (
			id TEXT PRIMARY KEY NOT NULL,
			title TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ai_memory_items (
			id TEXT PRIMARY KEY NOT NULL,
			category TEXT NOT NULL,
			content TEXT NOT NULL,
			related_asset TEXT,
			source TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_analysis_chat_thread ON ai_analysis_chat_messages(thread_id, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_memory_items_updated ON ai_memory_items(updated_at)`,
		`CREATE INDEX IF NOT EXISTS idx_assets_search ON assets(category, symbol, name)`,
		`CREATE INDEX IF NOT EXISTS idx_asset_price_snapshots_date ON asset_price_snapshots(snapshot_date, asset_id)`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("schema DDL: %w\nSQL: %s", err, s)
		}
	}
	return nil
}

// --- App Settings ---

func (r *Repository) GetSetting(key string) (string, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var val string
	err := r.db.QueryRow(`SELECT value FROM app_settings WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

func (r *Repository) SetSetting(key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	nowISO := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.Exec(
		`INSERT INTO app_settings(key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, nowISO,
	)
	return err
}

func (r *Repository) DeleteSetting(key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, err := r.db.Exec(`DELETE FROM app_settings WHERE key = ?`, key)
	return err
}

// --- Risk Profile ---

func (r *Repository) LoadRiskProfile(now time.Time) (domain.RiskProfile, error) {
	prof := domain.DefaultBalancedRiskProfile(now)
	if v, ok, _ := r.GetSetting(KeyRiskConfigured); ok {
		prof.Configured = v == "true"
	} else {
		prof.Configured = false
	}
	if v, ok, _ := r.GetSetting(KeyRiskLevel); ok && v != "" {
		prof.Tier = domain.RiskProfileTier(v)
	}
	if v, ok, _ := r.GetSetting(KeyRiskVersion); ok {
		if n, err := strconv.Atoi(v); err == nil {
			prof.Version = n
		}
	}
	if v, ok, _ := r.GetSetting(KeyRiskPositionLimit); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			prof.PositionLimit = f
		}
	}
	if v, ok, _ := r.GetSetting(KeyRiskAssetLimit); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			prof.RiskAssetLimit = f
		}
	}
	if v, ok, _ := r.GetSetting(KeyRiskCryptoLimit); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			prof.CryptoLimit = f
		}
	}
	if v, ok, _ := r.GetSetting(KeyRiskForeignCurrency); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			prof.ForeignCurrencyLimit = f
		}
	}
	if v, ok, _ := r.GetSetting(KeyRiskLiquidityMin); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			prof.LiquidityMinimum = f
		}
	}
	if v, ok, _ := r.GetSetting(KeyRiskDrawdown); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			prof.MaxDrawdownLimit = f
		}
	}
	if v, ok, _ := r.GetSetting(KeyRiskGoal); ok && v != "" {
		prof.InvestmentGoal = v
	}
	if v, ok, _ := r.GetSetting(KeyRiskHorizon); ok && v != "" {
		prof.InvestmentHorizon = v
	}
	if v, ok, _ := r.GetSetting(KeyRiskExperience); ok && v != "" {
		prof.InvestmentExperience = v
	}
	if v, ok, _ := r.GetSetting(KeyRiskReviewCadenceMonths); ok {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			prof.ReviewCadenceMonths = n
		}
	}
	if v, ok, _ := r.GetSetting(KeyRiskUpdatedAt); ok && v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			prof.UpdatedAt = t
		}
	}
	return prof, nil
}

func (r *Repository) SaveRiskProfile(prof domain.RiskProfile) error {
	now := prof.UpdatedAt
	if now.IsZero() {
		now = time.Now()
	}
	ver := prof.Version
	if ver <= 0 {
		ver = 1
	}
	pairs := map[string]string{
		KeyRiskConfigured:          "true",
		KeyRiskLevel:               string(prof.Tier),
		KeyRiskVersion:             strconv.Itoa(ver),
		KeyRiskPositionLimit:       strconv.FormatFloat(prof.PositionLimit, 'f', -1, 64),
		KeyRiskAssetLimit:          strconv.FormatFloat(prof.RiskAssetLimit, 'f', -1, 64),
		KeyRiskCryptoLimit:         strconv.FormatFloat(prof.CryptoLimit, 'f', -1, 64),
		KeyRiskForeignCurrency:     strconv.FormatFloat(prof.ForeignCurrencyLimit, 'f', -1, 64),
		KeyRiskLiquidityMin:        strconv.FormatFloat(prof.LiquidityMinimum, 'f', -1, 64),
		KeyRiskDrawdown:            strconv.FormatFloat(prof.MaxDrawdownLimit, 'f', -1, 64),
		KeyRiskGoal:                prof.InvestmentGoal,
		KeyRiskHorizon:             prof.InvestmentHorizon,
		KeyRiskExperience:          prof.InvestmentExperience,
		KeyRiskReviewCadenceMonths: strconv.Itoa(prof.ReviewCadenceMonths),
		KeyRiskUpdatedAt:           now.UTC().Format(time.RFC3339),
	}
	for k, v := range pairs {
		if err := r.SetSetting(k, v); err != nil {
			return err
		}
	}
	return nil
}

// --- Positions & Quotes ---

func (r *Repository) LoadPositions() ([]domain.Position, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	rows, err := r.db.Query(`
		SELECT
			p.id, a.symbol, a.name, a.category, a.quote_currency,
			p.quantity, p.total_cost, p.average_cost, p.created_at, p.updated_at,
			COALESCE(q.price, p.average_cost),
			COALESCE(q.source, '手工价格'),
			COALESCE(q.quote_time, ''),
			COALESCE(q.fetched_at, p.updated_at),
			COALESCE(q.freshness, '手工价格'),
			COALESCE(q.weekly_trend_json, '[]')
		FROM positions p
		INNER JOIN assets a ON a.id = p.asset_id
		LEFT JOIN latest_quotes q ON q.asset_id = a.id
		ORDER BY p.created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Position
	for rows.Next() {
		var (
			id, sym, name, cat, cur                         string
			qtyStr, totalCostStr, avgCostStr, cAt, uAt      string
			priceStr, source, quoteTime, fetchedAt, fresh   string
			trendJSON                                       string
		)
		if err := rows.Scan(
			&id, &sym, &name, &cat, &cur,
			&qtyStr, &totalCostStr, &avgCostStr, &cAt, &uAt,
			&priceStr, &source, &quoteTime, &fetchedAt, &fresh, &trendJSON,
		); err != nil {
			return nil, err
		}
		qty, _ := decimal.NewFromString(qtyStr)
		totalCost, _ := decimal.NewFromString(totalCostStr)
		avgCost, _ := decimal.NewFromString(avgCostStr)
		price, _ := decimal.NewFromString(priceStr)
		var trend []float64
		_ = json.Unmarshal([]byte(trendJSON), &trend)
		createdAt, _ := time.Parse(time.RFC3339, cAt)
		updatedAt, _ := time.Parse(time.RFC3339, uAt)
		fAt, _ := time.Parse(time.RFC3339, fetchedAt)

		list = append(list, domain.Position{
			ID:            id,
			Name:          name,
			Symbol:        sym,
			Category:      domain.AssetCategory(cat),
			QuoteCurrency: domain.DisplayCurrency(cur),
			Quantity:      qty,
			TotalCost:     totalCost,
			AverageCost:   avgCost,
			LatestPrice:   price,
			Source:        source,
			QuoteTime:     quoteTime,
			FetchedAt:     fAt,
			Freshness:     domain.Freshness(fresh),
			WeeklyTrend:   trend,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
			CostKnown:     true,
		})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	// Hydrate CostKnown from reconciliations and NeedsOpeningReview from opening balances.
	recons, _ := r.loadReconciliationsLocked()
	coreRecons := toCoreReconciliations(recons)
	openings, _ := r.loadOpeningBalancesLocked()
	reviewMap := make(map[string]bool, len(openings))
	for _, ob := range openings {
		if !ob.IsReversed() && ob.RequiresReview {
			reviewMap[ob.ID] = true
		}
	}

	// Hydrate prior-day baseline unit value for Today's P&L.
	todayStr := time.Now().Format("2006-01-02")
	for i := range list {
		list[i].CostKnown = core.ReconciliationCostKnown(coreRecons, list[i].ID, nil, todayStr)
		list[i].NeedsOpeningReview = reviewMap[list[i].ID]
		if prevUnit, ok := r.latestPriorUnitValueCNYLocked(list[i].ID, todayStr); ok {
			list[i].YesterdayUnitValCNY = &prevUnit
		}
	}
	return list, nil
}

func (r *Repository) latestPriorUnitValueCNYLocked(assetID, beforeDay string) (decimal.Decimal, bool) {
	var qtyStr, mvStr string
	err := r.db.QueryRow(`
		SELECT quantity, market_value_cny FROM asset_price_snapshots
		WHERE asset_id = ? AND snapshot_date < ?
		ORDER BY snapshot_date DESC LIMIT 1
	`, assetID, beforeDay).Scan(&qtyStr, &mvStr)
	if err != nil {
		return decimal.Zero, false
	}
	qty, err1 := decimal.NewFromString(qtyStr)
	mv, err2 := decimal.NewFromString(mvStr)
	if err1 != nil || err2 != nil || !qty.IsPositive() {
		return decimal.Zero, false
	}
	return mv.Div(qty), true
}

// UpsertPosition persists an asset, its active position, its latest quote, and today's asset_price_snapshots row atomically.
func (r *Repository) UpsertPosition(pos domain.Position, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if pos.ID == "" {
		pos.ID = strings.ToUpper(uuid.NewString())
	}
	if pos.CreatedAt.IsZero() {
		pos.CreatedAt = now
	}
	pos.UpdatedAt = now
	if pos.FetchedAt.IsZero() {
		pos.FetchedAt = now
	}
	if pos.Quantity.IsPositive() {
		pos.AverageCost = pos.TotalCost.Div(pos.Quantity)
	}
	trendBytes, _ := json.Marshal(pos.WeeklyTrend)
	if len(trendBytes) == 0 || string(trendBytes) == "null" {
		trendBytes = []byte("[]")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	cAt := pos.CreatedAt.UTC().Format(time.RFC3339)
	uAt := pos.UpdatedAt.UTC().Format(time.RFC3339)
	fAt := pos.FetchedAt.UTC().Format(time.RFC3339)

	if _, err := tx.Exec(`
		INSERT INTO assets(id, symbol, name, category, quote_currency, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			symbol = excluded.symbol,
			name = excluded.name,
			category = excluded.category,
			quote_currency = excluded.quote_currency,
			updated_at = excluded.updated_at
	`, pos.ID, pos.Symbol, pos.Name, string(pos.Category), string(pos.QuoteCurrency), cAt, uAt); err != nil {
		_ = tx.Rollback()
		return err
	}

	if _, err := tx.Exec(`
		INSERT INTO positions(id, asset_id, quantity, total_cost, average_cost, cost_currency, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			quantity = excluded.quantity,
			total_cost = excluded.total_cost,
			average_cost = excluded.average_cost,
			cost_currency = excluded.cost_currency,
			updated_at = excluded.updated_at
	`, pos.ID, pos.ID, pos.Quantity.String(), pos.TotalCost.String(), pos.AverageCost.String(), string(pos.QuoteCurrency), cAt, uAt); err != nil {
		_ = tx.Rollback()
		return err
	}

	if _, err := tx.Exec(`
		INSERT INTO latest_quotes(asset_id, price, currency, source, quote_time, fetched_at, freshness, weekly_trend_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(asset_id) DO UPDATE SET
			price = excluded.price,
			currency = excluded.currency,
			source = excluded.source,
			quote_time = excluded.quote_time,
			fetched_at = excluded.fetched_at,
			freshness = excluded.freshness,
			weekly_trend_json = excluded.weekly_trend_json
	`, pos.ID, pos.LatestPrice.String(), string(pos.QuoteCurrency), pos.Source, pos.QuoteTime, fAt, string(pos.Freshness), string(trendBytes)); err != nil {
		_ = tx.Rollback()
		return err
	}

	dayStr := now.Format("2006-01-02")
	snapID := pos.ID + ":" + dayStr
	if _, err := tx.Exec(`
		INSERT INTO asset_price_snapshots(
			id, asset_id, snapshot_date, name, symbol, category, quote_currency,
			quantity, average_cost, latest_price, market_value_cny, source, quote_time, freshness, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(asset_id, snapshot_date) DO UPDATE SET
			name = excluded.name,
			symbol = excluded.symbol,
			category = excluded.category,
			quote_currency = excluded.quote_currency,
			quantity = excluded.quantity,
			average_cost = excluded.average_cost,
			latest_price = excluded.latest_price,
			market_value_cny = excluded.market_value_cny,
			source = excluded.source,
			quote_time = excluded.quote_time,
			freshness = excluded.freshness,
			updated_at = excluded.updated_at
	`, snapID, pos.ID, dayStr, pos.Name, pos.Symbol, string(pos.Category), string(pos.QuoteCurrency),
		pos.Quantity.String(), pos.AverageCost.String(), pos.LatestPrice.String(), pos.MarketValueCNY().String(),
		pos.Source, pos.QuoteTime, string(pos.Freshness), uAt); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

// DeletePosition removes a position, its latest quote, and its asset row atomically.
func (r *Repository) DeletePosition(positionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM latest_quotes WHERE asset_id = ?`, positionID); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`DELETE FROM positions WHERE id = ?`, positionID); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`DELETE FROM assets WHERE id = ?`, positionID); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// --- Snapshots & History ---

func (r *Repository) SavePortfolioSnapshot(s domain.PortfolioSnapshot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s.UpdatedAt == "" {
		s.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := r.db.Exec(`
		INSERT INTO portfolio_snapshots(snapshot_date, total_value_cny, total_cost_cny, total_profit_cny, profit_rate, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(snapshot_date) DO UPDATE SET
			total_value_cny = excluded.total_value_cny,
			total_cost_cny = excluded.total_cost_cny,
			total_profit_cny = excluded.total_profit_cny,
			profit_rate = excluded.profit_rate,
			updated_at = excluded.updated_at
	`, s.Date, s.TotalValueCNY.String(), s.TotalCostCNY.String(), s.TotalProfitCNY.String(), s.ProfitRate.String(), s.UpdatedAt)
	return err
}

func (r *Repository) LoadPortfolioSnapshots() ([]domain.PortfolioSnapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	recons, _ := r.loadReconciliationsLocked()
	coreRecons := toCoreReconciliations(recons)

	rows, err := r.db.Query(`SELECT snapshot_date, total_value_cny, total_cost_cny, total_profit_cny, profit_rate, updated_at FROM portfolio_snapshots ORDER BY snapshot_date ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.PortfolioSnapshot
	for rows.Next() {
		var d, tv, tc, tp, pr, uAt string
		if err := rows.Scan(&d, &tv, &tc, &tp, &pr, &uAt); err != nil {
			return nil, err
		}
		tvd, _ := decimal.NewFromString(tv)
		tcd, _ := decimal.NewFromString(tc)
		tpd, _ := decimal.NewFromString(tp)
		prd, _ := decimal.NewFromString(pr)
		out = append(out, domain.PortfolioSnapshot{
			Date:           d,
			TotalValueCNY:  tvd,
			TotalCostCNY:   tcd,
			TotalProfitCNY: tpd,
			ProfitRate:     prd,
			UpdatedAt:      uAt,
			CostKnown:      core.ReconciliationCostKnown(coreRecons, "", nil, d),
		})
	}
	return out, rows.Err()
}

func (r *Repository) LoadAssetPriceSnapshots() ([]domain.AssetPriceSnapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.db.Query(`
		SELECT asset_id, snapshot_date, name, symbol, category, quote_currency,
		       quantity, average_cost, latest_price, market_value_cny,
		       source, quote_time, freshness, updated_at
		FROM asset_price_snapshots
		ORDER BY snapshot_date ASC, asset_id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.AssetPriceSnapshot
	for rows.Next() {
		var s domain.AssetPriceSnapshot
		if err := rows.Scan(
			&s.AssetID, &s.Date, &s.Name, &s.Symbol, &s.Category, &s.QuoteCurrency,
			&s.Quantity, &s.AverageCost, &s.LatestPrice, &s.MarketValueCNY,
			&s.Source, &s.QuoteTime, &s.Freshness, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// --- Trades, Closures, Opening Balances, Reconciliations ---

func (r *Repository) SaveTrade(tr domain.TradeRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if tr.ID == "" {
		tr.ID = strings.ToUpper(uuid.NewString())
	}
	if tr.PriceHistory == nil {
		tr.PriceHistory = []domain.AssetPriceSnapshot{}
	}
	raw, err := json.Marshal(tr)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(
		`INSERT INTO position_trades(id, trade_date, payload_json) VALUES (?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET trade_date = excluded.trade_date, payload_json = excluded.payload_json`,
		tr.ID, tr.TradeDate, string(raw),
	)
	return err
}

func (r *Repository) ReverseTrade(id string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var raw string
	if err := r.db.QueryRow(`SELECT payload_json FROM position_trades WHERE id = ?`, id).Scan(&raw); err != nil {
		return err
	}
	var tr domain.TradeRecord
	if err := json.Unmarshal([]byte(raw), &tr); err != nil {
		return err
	}
	ts := now.UTC().Format(time.RFC3339)
	tr.ReversedAt = &ts
	upd, err := json.Marshal(tr)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`UPDATE position_trades SET payload_json = ? WHERE id = ?`, string(upd), id)
	return err
}

func (r *Repository) LoadTrades() ([]domain.TradeRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.db.Query(`SELECT payload_json FROM position_trades ORDER BY trade_date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.TradeRecord
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var tr domain.TradeRecord
		if err := json.Unmarshal([]byte(raw), &tr); err == nil {
			out = append(out, tr)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TradeDate == out[j].TradeDate {
			return out[i].Sequence > out[j].Sequence
		}
		return out[i].TradeDate > out[j].TradeDate
	})
	return out, rows.Err()
}

func (r *Repository) SaveClosure(cl domain.ClosureRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if cl.ID == "" {
		cl.ID = strings.ToUpper(uuid.NewString())
	}
	if cl.OriginalSnapshots == nil {
		cl.OriginalSnapshots = []domain.AssetPriceSnapshot{}
	}
	if cl.HistoryAdjustments == nil {
		cl.HistoryAdjustments = []domain.ClosureHistoryAdjustment{}
	}
	raw, err := json.Marshal(cl)
	if err != nil {
		return err
	}
	feeDec, _ := decimal.NewFromString(cl.Fees)
	rateDec, err := decimal.NewFromString(cl.RateFromCNY)
	if err != nil || !rateDec.IsPositive() {
		rateDec = decimal.NewFromInt(1)
	}
	feesCNY := feeDec.Div(rateDec).String()
	_, err = r.db.Exec(
		`INSERT INTO position_closures(id, position_id, trade_date, fees_cny, reversed_at, payload_json)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET reversed_at = excluded.reversed_at, payload_json = excluded.payload_json`,
		cl.ID, cl.Holding.ID, cl.TradeDate, feesCNY, cl.ReversedAt, string(raw),
	)
	return err
}

func (r *Repository) LoadClosures() ([]domain.ClosureRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.db.Query(`SELECT payload_json FROM position_closures ORDER BY trade_date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ClosureRecord
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var cl domain.ClosureRecord
		if err := json.Unmarshal([]byte(raw), &cl); err == nil {
			out = append(out, cl)
		}
	}
	return out, rows.Err()
}

func (r *Repository) SaveOpeningBalance(ob domain.OpeningBalanceRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	raw, err := json.Marshal(ob)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(
		`INSERT INTO position_opening_balances(position_id, payload_json) VALUES (?, ?)
		 ON CONFLICT(position_id) DO UPDATE SET payload_json = excluded.payload_json`,
		ob.ID, string(raw),
	)
	return err
}

func (r *Repository) LoadOpeningBalances() ([]domain.OpeningBalanceRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.loadOpeningBalancesLocked()
}

func (r *Repository) loadOpeningBalancesLocked() ([]domain.OpeningBalanceRecord, error) {
	rows, err := r.db.Query(`SELECT payload_json FROM position_opening_balances`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.OpeningBalanceRecord
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var ob domain.OpeningBalanceRecord
		if err := json.Unmarshal([]byte(raw), &ob); err == nil {
			out = append(out, ob)
		}
	}
	return out, rows.Err()
}

func (r *Repository) SaveReconciliation(rec domain.ReconciliationRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if rec.ID == "" {
		rec.ID = strings.ToUpper(uuid.NewString())
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(
		`INSERT INTO position_reconciliations(id, asset_id, sequence, payload_json) VALUES (?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET payload_json = excluded.payload_json`,
		rec.ID, rec.Asset.ID, rec.Sequence, string(raw),
	)
	return err
}

func (r *Repository) ReverseReconciliation(id string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var raw string
	if err := r.db.QueryRow(`SELECT payload_json FROM position_reconciliations WHERE id = ?`, id).Scan(&raw); err != nil {
		return err
	}
	var rec domain.ReconciliationRecord
	if err := json.Unmarshal([]byte(raw), &rec); err != nil {
		return err
	}
	ts := now.UTC().Format(time.RFC3339)
	rec.ReversedAt = &ts
	upd, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`UPDATE position_reconciliations SET payload_json = ? WHERE id = ?`, string(upd), id)
	return err
}

func (r *Repository) LoadReconciliations() ([]domain.ReconciliationRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.loadReconciliationsLocked()
}

func (r *Repository) loadReconciliationsLocked() ([]domain.ReconciliationRecord, error) {
	rows, err := r.db.Query(`SELECT payload_json FROM position_reconciliations ORDER BY sequence ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReconciliationRecord
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var rec domain.ReconciliationRecord
		if err := json.Unmarshal([]byte(raw), &rec); err == nil {
			out = append(out, rec)
		}
	}
	return out, rows.Err()
}

func toCoreReconciliations(recs []domain.ReconciliationRecord) []core.RecordedReconciliation {
	out := make([]core.RecordedReconciliation, len(recs))
	for i, r := range recs {
		out[i] = core.RecordedReconciliation{
			Asset:                       core.TradeAccountRef{ID: r.Asset.ID},
			Quantity:                    r.Quantity,
			TotalCost:                   r.TotalCost,
			CostKnown:                   r.CostKnown,
			EffectiveAt:                 r.EffectiveAt,
			EffectiveDay:                r.EffectiveDay,
			ProfitAdjustmentCNY:         r.ProfitAdjustmentCNY,
			ReversedAt:                  r.ReversedAt,
			ReversalDay:                 r.ReversalDay,
			ReversalProfitAdjustmentCNY: r.ReversalProfitAdjustmentCNY,
			Sequence:                    r.Sequence,
		}
	}
	return out
}

// ComputeDailyProfitHistory calculates daily CNY P&L using the exact same price-change + trade + reconciliation adjustment methodology as v0.1.15 & MCP.
func (r *Repository) ComputeDailyProfitHistory() ([]domain.DailyProfitPoint, error) {
	snaps, err := r.LoadAssetPriceSnapshots()
	if err != nil {
		return nil, err
	}
	trades, err := r.LoadTrades()
	if err != nil {
		return nil, err
	}
	recons, err := r.LoadReconciliations()
	if err != nil {
		return nil, err
	}
	if len(snaps) == 0 {
		return nil, nil
	}

	// Build unit values map: assetID -> day -> unitValCNY, and qty map.
	unitValues := make(map[string]map[string]decimal.Decimal)
	qtyByDay := make(map[string]map[string]decimal.Decimal)
	daysSet := make(map[string]bool)
	maxDay := ""

	for _, s := range snaps {
		qty, err1 := decimal.NewFromString(s.Quantity)
		mv, err2 := decimal.NewFromString(s.MarketValueCNY)
		if err1 != nil || err2 != nil || !qty.IsPositive() {
			continue
		}
		if unitValues[s.AssetID] == nil {
			unitValues[s.AssetID] = make(map[string]decimal.Decimal)
			qtyByDay[s.AssetID] = make(map[string]decimal.Decimal)
		}
		unitValues[s.AssetID][s.Date] = mv.Div(qty)
		qtyByDay[s.AssetID][s.Date] = qty
		daysSet[s.Date] = true
		if s.Date > maxDay {
			maxDay = s.Date
		}
	}

	coreTrades := make([]core.RecordedTradeProfit, len(trades))
	for i, tr := range trades {
		var cashRef *core.TradeAccountRef
		if tr.Cash != nil {
			cashRef = &core.TradeAccountRef{ID: tr.Cash.ID}
		}
		var hist []core.ArchivedPriceSnapshot
		for _, ph := range tr.PriceHistory {
			hist = append(hist, core.ArchivedPriceSnapshot{
				AssetID:        ph.AssetID,
				Date:           ph.Date,
				Quantity:       ph.Quantity,
				MarketValueCNY: ph.MarketValueCNY,
			})
		}
		coreTrades[i] = core.RecordedTradeProfit{
			Asset:          core.TradeAccountRef{ID: tr.Asset.ID},
			Cash:           cashRef,
			Side:           string(tr.Side),
			TradeDate:      tr.TradeDate,
			Quantity:       tr.Quantity,
			ExecutionPrice: tr.ExecutionPrice,
			Fees:           tr.Fees,
			CashAmount:     tr.CashAmount,
			RateFromCNY:    tr.RateFromCNY,
			ReversedAt:     tr.ReversedAt,
			PriceHistory:   hist,
		}
	}

	tradeAdj := core.TradeProfitAdjustments(coreTrades, unitValues, maxDay)
	coreRecons := toCoreReconciliations(recons)
	reconAdj := core.ReconciliationAdjustments(coreRecons)
	incomplete := core.ReconciliationIncompleteDays(coreRecons)

	allDays := make([]string, 0, len(daysSet))
	for d := range daysSet {
		allDays = append(allDays, d)
	}
	sort.Strings(allDays)

	// Track last seen unit value per asset as we sweep forward by date.
	lastUnit := make(map[string]decimal.Decimal)
	points := make([]domain.DailyProfitPoint, 0, len(allDays))

	for idx, day := range allDays {
		dayProfit := decimal.Zero
		for assetID, byDay := range unitValues {
			curUnit, ok := byDay[day]
			if !ok {
				continue
			}
			if prevUnit, hadPrev := lastUnit[assetID]; hadPrev {
				qty := qtyByDay[assetID][day]
				dayProfit = dayProfit.Add(qty.Mul(curUnit.Sub(prevUnit)))
			}
			lastUnit[assetID] = curUnit
		}
		for _, adj := range tradeAdj[day] {
			dayProfit = dayProfit.Add(adj)
		}
		for _, adj := range reconAdj[day] {
			dayProfit = dayProfit.Add(adj)
		}
		// Skip first snapshot day if it has no prior baseline and no adjustments.
		if idx == 0 && dayProfit.IsZero() && len(tradeAdj[day]) == 0 && len(reconAdj[day]) == 0 {
			continue
		}
		points = append(points, domain.DailyProfitPoint{
			Date:       day,
			ProfitCNY:  dayProfit,
			Incomplete: incomplete[day],
		})
	}
	return points, nil
}

// --- AI Threads, Chat Messages, and Unified 2,000-Char Research Memory ---

type AIChatThread struct {
	ID        string
	Title     string
	CreatedAt string
	UpdatedAt string
}

type AIChatMessageRow struct {
	ID          string
	ThreadID    string
	CreatedAt   string
	PayloadJSON string
}

func (r *Repository) LoadAIThreads() ([]AIChatThread, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.db.Query(`SELECT id, title, created_at, updated_at FROM ai_chat_threads ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AIChatThread
	for rows.Next() {
		var th AIChatThread
		if err := rows.Scan(&th.ID, &th.Title, &th.CreatedAt, &th.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, th)
	}
	return out, rows.Err()
}

func (r *Repository) SaveAIThread(th AIChatThread) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	nowISO := time.Now().UTC().Format(time.RFC3339)
	if th.ID == "" {
		th.ID = strings.ToUpper(uuid.NewString())
	}
	if th.CreatedAt == "" {
		th.CreatedAt = nowISO
	}
	if th.UpdatedAt == "" {
		th.UpdatedAt = nowISO
	}
	_, err := r.db.Exec(
		`INSERT INTO ai_chat_threads(id, title, created_at, updated_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET title = excluded.title, updated_at = excluded.updated_at`,
		th.ID, th.Title, th.CreatedAt, th.UpdatedAt,
	)
	return err
}

func (r *Repository) DeleteAIThread(threadID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	_, _ = tx.Exec(`DELETE FROM ai_analysis_chat_messages WHERE thread_id = ?`, threadID)
	_, err = tx.Exec(`DELETE FROM ai_chat_threads WHERE id = ?`, threadID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *Repository) ClearAllAIThreads() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	_, _ = tx.Exec(`DELETE FROM ai_analysis_chat_messages`)
	_, err = tx.Exec(`DELETE FROM ai_chat_threads`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *Repository) LoadAIMessages(threadID string) ([]AIChatMessageRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.db.Query(
		`SELECT id, COALESCE(thread_id, ''), created_at, payload_json FROM ai_analysis_chat_messages WHERE thread_id = ? ORDER BY created_at ASC`,
		threadID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AIChatMessageRow
	for rows.Next() {
		var m AIChatMessageRow
		if err := rows.Scan(&m.ID, &m.ThreadID, &m.CreatedAt, &m.PayloadJSON); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *Repository) SaveAIMessage(msg AIChatMessageRow) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if msg.ID == "" {
		msg.ID = strings.ToUpper(uuid.NewString())
	}
	if msg.CreatedAt == "" {
		msg.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := r.db.Exec(
		`INSERT INTO ai_analysis_chat_messages(id, created_at, payload_json, thread_id) VALUES (?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET payload_json = excluded.payload_json`,
		msg.ID, msg.CreatedAt, msg.PayloadJSON, msg.ThreadID,
	)
	return err
}

// LoadUnifiedMemory returns the unified 2,000-character research memory prose and its updated timestamp.
// If upgrading from v0.1.15 where only legacy ai_memory_items rows exist, it seamlessly merges them into one prose document.
func (r *Repository) LoadUnifiedMemory() (string, string, error) {
	if text, ok, err := r.GetSetting(KeyAIUnifiedMemory); err != nil {
		return "", "", err
	} else if ok {
		updated, _, _ := r.GetSetting(KeyAIUnifiedMemoryUpdatedAt)
		return text, updated, nil
	}

	// Migrate legacy ai_memory_items into unified prose if present.
	r.mu.Lock()
	rows, err := r.db.Query(`SELECT content, updated_at FROM ai_memory_items ORDER BY updated_at ASC`)
	if err != nil {
		r.mu.Unlock()
		return "", "", err
	}
	var parts []string
	var lastUpdated string
	for rows.Next() {
		var content, updatedAt string
		if scanErr := rows.Scan(&content, &updatedAt); scanErr == nil {
			if trimmed := strings.TrimSpace(content); trimmed != "" {
				parts = append(parts, trimmed)
				lastUpdated = updatedAt
			}
		}
	}
	_ = rows.Close()
	r.mu.Unlock()

	if len(parts) == 0 {
		return "", "", nil
	}
	merged := strings.Join(parts, "\n\n")
	runes := []rune(merged)
	if len(runes) > 2000 {
		merged = string(runes[:2000])
	}
	_ = r.SaveUnifiedMemory(merged)
	return merged, lastUpdated, nil
}

// SaveUnifiedMemory persists the unified research memory prose (clamped to 2,000 runes).
func (r *Repository) SaveUnifiedMemory(text string) error {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) > 2000 {
		runes = runes[:2000]
	}
	nowISO := time.Now().UTC().Format(time.RFC3339)
	if err := r.SetSetting(KeyAIUnifiedMemory, string(runes)); err != nil {
		return err
	}
	return r.SetSetting(KeyAIUnifiedMemoryUpdatedAt, nowISO)
}

// ClearUnifiedMemory clears both the unified memory setting and any legacy ai_memory_items rows.
func (r *Repository) ClearUnifiedMemory() error {
	if err := r.DeleteSetting(KeyAIUnifiedMemory); err != nil {
		return err
	}
	_ = r.DeleteSetting(KeyAIUnifiedMemoryUpdatedAt)
	r.mu.Lock()
	defer r.mu.Unlock()
	_, err := r.db.Exec(`DELETE FROM ai_memory_items`)
	return err
}

// Context-aware helper for background price updater lease claim.
func (r *Repository) ClaimScheduledPriceUpdate(ctx context.Context, now time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var lastAttemptStr string
	err := r.db.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = ?`, core.AutoUpdateLastAttemptSettingKey).Scan(&lastAttemptStr)
	if err == nil && lastAttemptStr != "" {
		if prev, parseErr := time.Parse(time.RFC3339, lastAttemptStr); parseErr == nil {
			if now.Sub(prev) < time.Duration(core.AutoUpdateAttemptLeaseSeconds)*time.Second {
				return false, nil
			}
		}
	}
	nowISO := now.UTC().Format(time.RFC3339)
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO app_settings(key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		core.AutoUpdateLastAttemptSettingKey, nowISO, nowISO,
	)
	return err == nil, err
}
