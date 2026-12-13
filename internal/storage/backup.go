package storage

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/shopspring/decimal"
)

const (
	BackupFormatIdentifier  = "app.portfolix.data-export.archive"
	BackupSchemaVersion     = 7
	BackupMaxFileSize       = 64 * 1024 * 1024
	BackupMaxUncompressed   = 128 * 1024 * 1024
	BackupManifestFile      = "manifest.json"
	BackupHoldingsFile      = "holdings.json"
	BackupDailyReturnsFile  = "daily_returns.json"
	BackupAssetPricesFile   = "daily_asset_prices.json"
	BackupRiskProfileFile   = "risk_profile.json"
	BackupClosedFile        = "closed_holdings.json"
	BackupTradesFile        = "trades.json"
	BackupOpeningFile       = "opening_balances.json"
	BackupReconcileFile     = "reconciliations.json"
)

type BackupManifest struct {
	FormatIdentifier   string             `json:"formatIdentifier"`
	SchemaVersion      int                `json:"schemaVersion"`
	ExportedAt         string             `json:"exportedAt"`
	AppVersion         string             `json:"appVersion"`
	IntegrityAlgorithm string             `json:"integrityAlgorithm"`
	RecordCounts       BackupRecordCounts `json:"recordCounts"`
	Files              []BackupFileEntry  `json:"files"`
	ExcludedData       []string           `json:"excludedData"`
}

type BackupFileEntry struct {
	Name        string `json:"name"`
	RecordCount int    `json:"recordCount"`
	SHA256      string `json:"sha256"`
}

type BackupRecordCounts struct {
	Holdings            int  `json:"holdings"`
	PortfolioSnapshots  int  `json:"portfolioSnapshots"`
	AssetPriceSnapshots int  `json:"assetPriceSnapshots"`
	RiskProfiles        *int `json:"riskProfiles,omitempty"`
	ClosedHoldings      *int `json:"closedHoldings,omitempty"`
	Trades              *int `json:"trades,omitempty"`
	Reconciliations     *int `json:"reconciliations,omitempty"`
	OpeningBalances     *int `json:"openingBalances,omitempty"`
}

type BackupRiskProfile struct {
	Configured           bool    `json:"configured"`
	Level                string  `json:"level"`
	Version              int     `json:"version"`
	PositionLimit        string  `json:"positionLimit"`
	CryptoLimit          string  `json:"cryptoLimit"`
	ForeignCurrencyLimit string  `json:"foreignCurrencyLimit"`
	LiquidityMinimum     string  `json:"liquidityMinimum"`
	UpdatedAt            string  `json:"updatedAt"`
	RiskAssetLimit       *string `json:"riskAssetLimit,omitempty"`
	InvestmentGoal       *string `json:"investmentGoal,omitempty"`
	InvestmentHorizon    *string `json:"investmentHorizon,omitempty"`
	InvestmentExperience *string `json:"investmentExperience,omitempty"`
	DrawdownTolerance    *string `json:"drawdownTolerance,omitempty"`
	ReviewCadenceMonths  *int    `json:"reviewCadenceMonths,omitempty"`
}

type BackupPortfolioHistory struct {
	Date           string `json:"date"`
	TotalValueCNY  string `json:"totalValueCNY"`
	TotalCostCNY   string `json:"totalCostCNY"`
	TotalProfitCNY string `json:"totalProfitCNY"`
	ProfitRate     string `json:"profitRate"`
	UpdatedAt      string `json:"updatedAt"`
	CostKnown      *bool  `json:"costKnown,omitempty"`
}

type BackupPayload struct {
	SchemaVersion       int
	Holdings            []domain.HoldingSnapshot
	PortfolioSnapshots  []BackupPortfolioHistory
	AssetPriceSnapshots []domain.AssetPriceSnapshot
	RiskProfile         *BackupRiskProfile
	ClosedHoldings      []domain.ClosureRecord
	Trades              []domain.TradeRecord
	OpeningBalances     []domain.OpeningBalanceRecord
	Reconciliations     []domain.ReconciliationRecord
}

type BackupSummary struct {
	SchemaVersion           int
	HoldingCount            int
	PortfolioSnapshotCount  int
	AssetPriceSnapshotCount int
	RiskProfileIncluded     bool
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func marshalBackupJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ExportBackupZIP writes a schemaVersion 7 Portfolix backup ZIP archive compatible with v0.1.15 and v0.2.0.
func (r *Repository) ExportBackupZIP(destPath string, appVersion string, now time.Time) (BackupSummary, error) {
	positions, err := r.LoadPositions()
	if err != nil {
		return BackupSummary{}, err
	}
	snaps, err := r.LoadPortfolioSnapshots()
	if err != nil {
		return BackupSummary{}, err
	}
	assetSnaps, err := r.LoadAssetPriceSnapshots()
	if err != nil {
		return BackupSummary{}, err
	}
	riskProf, err := r.LoadRiskProfile(now)
	if err != nil {
		return BackupSummary{}, err
	}
	closures, err := r.LoadClosures()
	if err != nil {
		return BackupSummary{}, err
	}
	trades, err := r.LoadTrades()
	if err != nil {
		return BackupSummary{}, err
	}
	openings, err := r.LoadOpeningBalances()
	if err != nil {
		return BackupSummary{}, err
	}
	recons, err := r.LoadReconciliations()
	if err != nil {
		return BackupSummary{}, err
	}

	holdings := make([]domain.HoldingSnapshot, len(positions))
	for i, p := range positions {
		holdings[i] = domain.HoldingSnapshotFromPosition(p, now)
	}
	portHist := make([]BackupPortfolioHistory, len(snaps))
	for i, s := range snaps {
		ck := s.CostKnown
		portHist[i] = BackupPortfolioHistory{
			Date:           s.Date,
			TotalValueCNY:  s.TotalValueCNY.String(),
			TotalCostCNY:   s.TotalCostCNY.String(),
			TotalProfitCNY: s.TotalProfitCNY.String(),
			ProfitRate:     s.ProfitRate.String(),
			UpdatedAt:      s.UpdatedAt,
			CostKnown:      &ck,
		}
	}
	if assetSnaps == nil {
		assetSnaps = []domain.AssetPriceSnapshot{}
	}
	if closures == nil {
		closures = []domain.ClosureRecord{}
	}
	if trades == nil {
		trades = []domain.TradeRecord{}
	}
	if openings == nil {
		openings = []domain.OpeningBalanceRecord{}
	}
	if recons == nil {
		recons = []domain.ReconciliationRecord{}
	}

	raLim := strconv.FormatFloat(riskProf.RiskAssetLimit, 'f', -1, 64)
	ddLim := strconv.FormatFloat(riskProf.MaxDrawdownLimit, 'f', -1, 64)
	cad := riskProf.ReviewCadenceMonths
	goal, hor, exp := riskProf.InvestmentGoal, riskProf.InvestmentHorizon, riskProf.InvestmentExperience
	brp := BackupRiskProfile{
		Configured:           riskProf.Configured,
		Level:                string(riskProf.Tier),
		Version:              riskProf.Version,
		PositionLimit:        strconv.FormatFloat(riskProf.PositionLimit, 'f', -1, 64),
		CryptoLimit:          strconv.FormatFloat(riskProf.CryptoLimit, 'f', -1, 64),
		ForeignCurrencyLimit: strconv.FormatFloat(riskProf.ForeignCurrencyLimit, 'f', -1, 64),
		LiquidityMinimum:     strconv.FormatFloat(riskProf.LiquidityMinimum, 'f', -1, 64),
		UpdatedAt:            riskProf.UpdatedAt.UTC().Format(time.RFC3339),
		RiskAssetLimit:       &raLim,
		InvestmentGoal:       &goal,
		InvestmentHorizon:    &hor,
		InvestmentExperience: &exp,
		DrawdownTolerance:    &ddLim,
		ReviewCadenceMonths:  &cad,
	}

	type fileSpec struct {
		name  string
		count int
		data  any
	}
	specs := []fileSpec{
		{BackupHoldingsFile, len(holdings), holdings},
		{BackupDailyReturnsFile, len(portHist), portHist},
		{BackupAssetPricesFile, len(assetSnaps), assetSnaps},
		{BackupRiskProfileFile, 1, brp},
		{BackupClosedFile, len(closures), closures},
		{BackupTradesFile, len(trades), trades},
		{BackupOpeningFile, len(openings), openings},
		{BackupReconcileFile, len(recons), recons},
	}

	var entries []BackupFileEntry
	fileBytes := make(map[string][]byte, len(specs)+1)
	for _, sp := range specs {
		raw, err := marshalBackupJSON(sp.data)
		if err != nil {
			return BackupSummary{}, err
		}
		fileBytes[sp.name] = raw
		entries = append(entries, BackupFileEntry{
			Name:        sp.name,
			RecordCount: sp.count,
			SHA256:      sha256Hex(raw),
		})
	}

	one := 1
	cClos, cTr, cOp, cRec := len(closures), len(trades), len(openings), len(recons)
	manifest := BackupManifest{
		FormatIdentifier:   BackupFormatIdentifier,
		SchemaVersion:      BackupSchemaVersion,
		ExportedAt:         now.UTC().Format(time.RFC3339),
		AppVersion:         appVersion,
		IntegrityAlgorithm: "SHA-256",
		RecordCounts: BackupRecordCounts{
			Holdings:            len(holdings),
			PortfolioSnapshots:  len(portHist),
			AssetPriceSnapshots: len(assetSnaps),
			RiskProfiles:        &one,
			ClosedHoldings:      &cClos,
			Trades:              &cTr,
			OpeningBalances:     &cOp,
			Reconciliations:     &cRec,
		},
		Files:        entries,
		ExcludedData: []string{"provider_credentials", "ai_chat_history", "ai_analysis_runs", "ai_memory_items"},
	}
	manifestRaw, err := marshalBackupJSON(manifest)
	if err != nil {
		return BackupSummary{}, err
	}
	fileBytes[BackupManifestFile] = manifestRaw

	tmpPath := destPath + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return BackupSummary{}, err
	}
	zw := zip.NewWriter(f)
	order := []string{
		BackupManifestFile,
		BackupHoldingsFile,
		BackupDailyReturnsFile,
		BackupAssetPricesFile,
		BackupRiskProfileFile,
		BackupClosedFile,
		BackupTradesFile,
		BackupOpeningFile,
		BackupReconcileFile,
	}
	for _, name := range order {
		w, err := zw.Create(name)
		if err != nil {
			_ = zw.Close()
			_ = f.Close()
			_ = os.Remove(tmpPath)
			return BackupSummary{}, err
		}
		if _, err := w.Write(fileBytes[name]); err != nil {
			_ = zw.Close()
			_ = f.Close()
			_ = os.Remove(tmpPath)
			return BackupSummary{}, err
		}
	}
	if err := zw.Close(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return BackupSummary{}, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return BackupSummary{}, err
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return BackupSummary{}, err
	}

	return BackupSummary{
		SchemaVersion:           BackupSchemaVersion,
		HoldingCount:            len(holdings),
		PortfolioSnapshotCount:  len(portHist),
		AssetPriceSnapshotCount: len(assetSnaps),
		RiskProfileIncluded:     true,
	}, nil
}

// InspectBackupZIP validates a Portfolix backup ZIP (schemaVersion 2–7), verifies SHA-256 digests, and decodes its payload without mutating the database.
func InspectBackupZIP(zipPath string) (BackupPayload, BackupSummary, error) {
	info, err := os.Stat(zipPath)
	if err != nil {
		return BackupPayload{}, BackupSummary{}, err
	}
	if info.Size() > BackupMaxFileSize {
		return BackupPayload{}, BackupSummary{}, errors.New("数据包超过 64 MB 安全限制")
	}

	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return BackupPayload{}, BackupSummary{}, fmt.Errorf("压缩包无效: %w", err)
	}
	defer zr.Close()

	files := make(map[string][]byte, len(zr.File))
	var totalUncompressed int64
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return BackupPayload{}, BackupSummary{}, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, BackupMaxUncompressed+1))
		_ = rc.Close()
		if err != nil {
			return BackupPayload{}, BackupSummary{}, err
		}
		totalUncompressed += int64(len(data))
		if totalUncompressed > BackupMaxUncompressed {
			return BackupPayload{}, BackupSummary{}, errors.New("解压后内容超过 128 MB 安全限制")
		}
		files[f.Name] = data
	}

	manifestRaw, ok := files[BackupManifestFile]
	if !ok {
		return BackupPayload{}, BackupSummary{}, errors.New("缺少 manifest.json")
	}
	var manifest BackupManifest
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		return BackupPayload{}, BackupSummary{}, fmt.Errorf("manifest.json 无效: %w", err)
	}
	if manifest.FormatIdentifier != BackupFormatIdentifier {
		return BackupPayload{}, BackupSummary{}, errors.New("不是有效的 Portfolix 数据包")
	}
	if manifest.SchemaVersion < 2 || manifest.SchemaVersion > BackupSchemaVersion {
		return BackupPayload{}, BackupSummary{}, fmt.Errorf("暂不支持此数据包版本（%d）", manifest.SchemaVersion)
	}

	// Verify SHA-256 of every listed file.
	for _, entry := range manifest.Files {
		raw, exists := files[entry.Name]
		if !exists {
			return BackupPayload{}, BackupSummary{}, fmt.Errorf("缺少文件 %s", entry.Name)
		}
		if sha256Hex(raw) != entry.SHA256 {
			return BackupPayload{}, BackupSummary{}, fmt.Errorf("文件 %s SHA-256 完整性校验失败", entry.Name)
		}
	}

	payload := BackupPayload{SchemaVersion: manifest.SchemaVersion}
	if err := json.Unmarshal(files[BackupHoldingsFile], &payload.Holdings); err != nil {
		return BackupPayload{}, BackupSummary{}, fmt.Errorf("holdings.json 解析失败: %w", err)
	}
	if err := json.Unmarshal(files[BackupDailyReturnsFile], &payload.PortfolioSnapshots); err != nil {
		return BackupPayload{}, BackupSummary{}, fmt.Errorf("daily_returns.json 解析失败: %w", err)
	}
	if err := json.Unmarshal(files[BackupAssetPricesFile], &payload.AssetPriceSnapshots); err != nil {
		return BackupPayload{}, BackupSummary{}, fmt.Errorf("daily_asset_prices.json 解析失败: %w", err)
	}
	if manifest.SchemaVersion >= 3 {
		if raw, ok := files[BackupRiskProfileFile]; ok {
			var rp BackupRiskProfile
			if err := json.Unmarshal(raw, &rp); err != nil {
				return BackupPayload{}, BackupSummary{}, err
			}
			payload.RiskProfile = &rp
		}
	}
	if manifest.SchemaVersion >= 4 {
		if raw, ok := files[BackupClosedFile]; ok {
			if err := json.Unmarshal(raw, &payload.ClosedHoldings); err != nil {
				return BackupPayload{}, BackupSummary{}, err
			}
		}
	}
	if manifest.SchemaVersion >= 5 {
		if raw, ok := files[BackupTradesFile]; ok {
			if err := json.Unmarshal(raw, &payload.Trades); err != nil {
				return BackupPayload{}, BackupSummary{}, err
			}
		}
	}
	if manifest.SchemaVersion >= 6 {
		if raw, ok := files[BackupOpeningFile]; ok {
			if err := json.Unmarshal(raw, &payload.OpeningBalances); err != nil {
				return BackupPayload{}, BackupSummary{}, err
			}
		}
	}
	if manifest.SchemaVersion >= 7 {
		if raw, ok := files[BackupReconcileFile]; ok {
			if err := json.Unmarshal(raw, &payload.Reconciliations); err != nil {
				return BackupPayload{}, BackupSummary{}, err
			}
		}
	}

	summary := BackupSummary{
		SchemaVersion:           manifest.SchemaVersion,
		HoldingCount:            len(payload.Holdings),
		PortfolioSnapshotCount:  len(payload.PortfolioSnapshots),
		AssetPriceSnapshotCount: len(payload.AssetPriceSnapshots),
		RiskProfileIncluded:     payload.RiskProfile != nil,
	}
	return payload, summary, nil
}

// RestoreBackupPayload replaces ledger tables atomically from a validated BackupPayload while preserving credentials and AI history.
func (r *Repository) RestoreBackupPayload(payload BackupPayload, now time.Time) error {
	r.mu.Lock()
	tx, err := r.db.Begin()
	if err != nil {
		r.mu.Unlock()
		return err
	}

	clearTables := []string{
		"DELETE FROM latest_quotes",
		"DELETE FROM positions",
		"DELETE FROM assets",
		"DELETE FROM portfolio_snapshots",
		"DELETE FROM asset_price_snapshots",
		"DELETE FROM position_closures",
		"DELETE FROM position_trades",
		"DELETE FROM position_opening_balances",
		"DELETE FROM position_reconciliations",
	}
	for _, stmt := range clearTables {
		if _, err := tx.Exec(stmt); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
	}

	for _, h := range payload.Holdings {
		trendBytes, _ := json.Marshal(h.WeeklyTrend)
		if len(trendBytes) == 0 || string(trendBytes) == "null" {
			trendBytes = []byte("[]")
		}
		if _, err := tx.Exec(
			`INSERT INTO assets(id, symbol, name, category, quote_currency, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			h.ID, h.Symbol, h.Name, h.Category, h.QuoteCurrency, h.CreatedAt, h.UpdatedAt,
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO positions(id, asset_id, quantity, total_cost, average_cost, cost_currency, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			h.ID, h.ID, h.Quantity, h.TotalCost, h.AverageCost, h.QuoteCurrency, h.CreatedAt, h.UpdatedAt,
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO latest_quotes(asset_id, price, currency, source, quote_time, fetched_at, freshness, weekly_trend_json) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			h.ID, h.LatestPrice, h.QuoteCurrency, h.Source, h.QuoteTime, h.FetchedAt, h.Freshness, string(trendBytes),
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
	}

	for _, ps := range payload.PortfolioSnapshots {
		if _, err := tx.Exec(
			`INSERT OR REPLACE INTO portfolio_snapshots(snapshot_date, total_value_cny, total_cost_cny, total_profit_cny, profit_rate, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			ps.Date, ps.TotalValueCNY, ps.TotalCostCNY, ps.TotalProfitCNY, ps.ProfitRate, ps.UpdatedAt,
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
	}

	for _, as := range payload.AssetPriceSnapshots {
		snapID := as.AssetID + ":" + as.Date
		if _, err := tx.Exec(
			`INSERT OR REPLACE INTO asset_price_snapshots(id, asset_id, snapshot_date, name, symbol, category, quote_currency, quantity, average_cost, latest_price, market_value_cny, source, quote_time, freshness, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			snapID, as.AssetID, as.Date, as.Name, as.Symbol, as.Category, as.QuoteCurrency,
			as.Quantity, as.AverageCost, as.LatestPrice, as.MarketValueCNY, as.Source, as.QuoteTime, as.Freshness, as.UpdatedAt,
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
	}

	for _, cl := range payload.ClosedHoldings {
		raw, _ := json.Marshal(cl)
		feeDec, _ := decimal.NewFromString(cl.Fees)
		rateDec, err := decimal.NewFromString(cl.RateFromCNY)
		if err != nil || !rateDec.IsPositive() {
			rateDec = decimal.NewFromInt(1)
		}
		if _, err := tx.Exec(
			`INSERT INTO position_closures(id, position_id, trade_date, fees_cny, reversed_at, payload_json) VALUES (?, ?, ?, ?, ?, ?)`,
			cl.ID, cl.Holding.ID, cl.TradeDate, feeDec.Div(rateDec).String(), cl.ReversedAt, string(raw),
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
	}

	for _, tr := range payload.Trades {
		raw, _ := json.Marshal(tr)
		if _, err := tx.Exec(
			`INSERT INTO position_trades(id, trade_date, payload_json) VALUES (?, ?, ?)`,
			tr.ID, tr.TradeDate, string(raw),
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
	}

	for _, ob := range payload.OpeningBalances {
		raw, _ := json.Marshal(ob)
		if _, err := tx.Exec(
			`INSERT INTO position_opening_balances(position_id, payload_json) VALUES (?, ?)`,
			ob.ID, string(raw),
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
	}

	for _, rec := range payload.Reconciliations {
		raw, _ := json.Marshal(rec)
		if _, err := tx.Exec(
			`INSERT INTO position_reconciliations(id, asset_id, sequence, payload_json) VALUES (?, ?, ?, ?)`,
			rec.ID, rec.Asset.ID, rec.Sequence, string(raw),
		); err != nil {
			_ = tx.Rollback()
			r.mu.Unlock()
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		r.mu.Unlock()
		return err
	}
	r.mu.Unlock()

	// Disable demo mode on restore and restore risk profile if included.
	_ = r.SetSetting(domain.DemoEnabledSettingKey, "false")
	if payload.RiskProfile != nil {
		rp := domain.DefaultBalancedRiskProfile(now)
		rp.Configured = payload.RiskProfile.Configured
		rp.Tier = domain.RiskProfileTier(payload.RiskProfile.Level)
		rp.Version = payload.RiskProfile.Version
		if f, err := strconv.ParseFloat(payload.RiskProfile.PositionLimit, 64); err == nil {
			rp.PositionLimit = f
		}
		if f, err := strconv.ParseFloat(payload.RiskProfile.CryptoLimit, 64); err == nil {
			rp.CryptoLimit = f
		}
		if f, err := strconv.ParseFloat(payload.RiskProfile.ForeignCurrencyLimit, 64); err == nil {
			rp.ForeignCurrencyLimit = f
		}
		if f, err := strconv.ParseFloat(payload.RiskProfile.LiquidityMinimum, 64); err == nil {
			rp.LiquidityMinimum = f
		}
		if payload.RiskProfile.RiskAssetLimit != nil {
			if f, err := strconv.ParseFloat(*payload.RiskProfile.RiskAssetLimit, 64); err == nil {
				rp.RiskAssetLimit = f
			}
		}
		if payload.RiskProfile.DrawdownTolerance != nil {
			if f, err := strconv.ParseFloat(*payload.RiskProfile.DrawdownTolerance, 64); err == nil {
				rp.MaxDrawdownLimit = f
			}
		}
		if payload.RiskProfile.InvestmentGoal != nil {
			rp.InvestmentGoal = *payload.RiskProfile.InvestmentGoal
		}
		if payload.RiskProfile.InvestmentHorizon != nil {
			rp.InvestmentHorizon = *payload.RiskProfile.InvestmentHorizon
		}
		if payload.RiskProfile.InvestmentExperience != nil {
			rp.InvestmentExperience = *payload.RiskProfile.InvestmentExperience
		}
		if payload.RiskProfile.ReviewCadenceMonths != nil && *payload.RiskProfile.ReviewCadenceMonths > 0 {
			rp.ReviewCadenceMonths = *payload.RiskProfile.ReviewCadenceMonths
		}
		if t, err := time.Parse(time.RFC3339, payload.RiskProfile.UpdatedAt); err == nil {
			rp.UpdatedAt = t
		}
		_ = r.SaveRiskProfile(rp)
	}
	return nil
}
