package storage

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/shopspring/decimal"
)

func TestSQLiteSchemaAndBackupRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "portfolix.sqlite3")
	repo, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer repo.Close()

	// Verify all 22 tables exist.
	tables := []string{
		"position_reconciliations", "position_opening_balances", "position_trades", "position_closures",
		"assets", "positions", "latest_quotes", "position_revisions", "portfolio_snapshots",
		"asset_price_snapshots", "app_settings", "ai_analysis_runs", "ai_analysis_artifacts",
		"ai_analysis_reports", "ai_agent_run_traces", "ai_agent_evidence_ledgers", "ai_agent_loop_states",
		"ai_analysis_sources", "ai_guardrail_results", "ai_analysis_chat_messages", "ai_chat_threads",
		"ai_memory_items",
	}
	for _, tbl := range tables {
		var name string
		if err := repo.DB().QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, tbl).Scan(&name); err != nil {
			t.Fatalf("missing table %s: %v", tbl, err)
		}
	}

	now := time.Date(2026, 12, 5, 14, 0, 0, 0, time.Local)
	pos := domain.Position{
		ID:            "A0000001-0001-4000-8000-000000000001",
		Name:          "Apple",
		Symbol:        "AAPL",
		Category:      domain.CategoryUSStock,
		QuoteCurrency: domain.CurrencyUSD,
		Quantity:      decimal.NewFromInt(85),
		TotalCost:     decimal.RequireFromString("17410.00"),
		AverageCost:   decimal.RequireFromString("204.8235"),
		LatestPrice:   decimal.RequireFromString("234.60"),
		Source:        "东方财富",
		QuoteTime:     "2026-12-05 13:50",
		FetchedAt:     now,
		Freshness:     domain.FreshnessUpdated,
		WeeklyTrend:   []float64{228, 230, 231, 233, 234.6},
		CreatedAt:     now,
		UpdatedAt:     now,
		CostKnown:     true,
	}
	if err := repo.UpsertPosition(pos, now); err != nil {
		t.Fatalf("UpsertPosition: %v", err)
	}

	// Save API key (excluded from backup) & unified memory.
	creds := NewCredentialStore(repo, false)
	if err := creds.Save(CredLLM, "sk-test-secret-key"); err != nil {
		t.Fatalf("Save cred: %v", err)
	}
	if err := repo.SaveUnifiedMemory("偏向中长期稳健复利。"); err != nil {
		t.Fatalf("SaveUnifiedMemory: %v", err)
	}

	// Save risk profile and export ZIP.
	rp := domain.DefaultBalancedRiskProfile(now)
	rp.PositionLimit = 32
	if err := repo.SaveRiskProfile(rp); err != nil {
		t.Fatalf("SaveRiskProfile: %v", err)
	}

	zipPath := filepath.Join(dir, "backup.zip")
	expSum, err := repo.ExportBackupZIP(zipPath, "0.2.0", now)
	if err != nil {
		t.Fatalf("ExportBackupZIP: %v", err)
	}
	if expSum.HoldingCount != 1 || expSum.SchemaVersion != 7 {
		t.Fatalf("unexpected export summary: %+v", expSum)
	}

	// Inspect & restore into a brand new database.
	payload, impSum, err := InspectBackupZIP(zipPath)
	if err != nil {
		t.Fatalf("InspectBackupZIP: %v", err)
	}
	if impSum.HoldingCount != 1 || !impSum.RiskProfileIncluded {
		t.Fatalf("unexpected inspect summary: %+v", impSum)
	}

	repo2, err := Open(filepath.Join(dir, "restored.sqlite3"))
	if err != nil {
		t.Fatalf("Open restored: %v", err)
	}
	defer repo2.Close()

	if err := repo2.RestoreBackupPayload(payload, now); err != nil {
		t.Fatalf("RestoreBackupPayload: %v", err)
	}
	loaded, err := repo2.LoadPositions()
	if err != nil || len(loaded) != 1 || loaded[0].Symbol != "AAPL" {
		t.Fatalf("restored positions mismatch: err=%v loaded=%+v", err, loaded)
	}
	loadedRP, err := repo2.LoadRiskProfile(now)
	if err != nil || loadedRP.PositionLimit != 32 {
		t.Fatalf("restored risk profile mismatch: err=%v rp=%+v", err, loadedRP)
	}
	// Verify API key was NOT leaked into backup.
	creds2 := NewCredentialStore(repo2, false)
	if leaked, _ := creds2.Read(CredLLM); leaked != "" {
		t.Fatalf("API key should never be exported into backup, got %q", leaked)
	}
}
