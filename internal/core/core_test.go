package core

import (
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestCurrencyAndUSSymbol(t *testing.T) {
	if got := RateFromCNY("usd").String(); got != "0.147215543" {
		t.Fatalf("USD rate = %s", got)
	}
	if got := RateFromCNY("CNY").String(); got != "1" {
		t.Fatalf("CNY rate = %s", got)
	}
	cases := map[string]string{
		"105.AAPL": "AAPL",
		"US.BRK.B": "BRK.B",
		"nvda.us":  "NVDA",
	}
	for in, want := range cases {
		if got := NormalizeUSSymbol(in); got != want {
			t.Fatalf("NormalizeUSSymbol(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSpokenNumber(t *testing.T) {
	valid := map[string]string{
		"1,234.56。": "1234.56",
		"１２３．４５":    "123.45",
		"十五":        "15",
		"两万五千":      "25000",
		"一百零二":      "102",
		"三点一四":      "3.14",
		"一亿零五万":     "100050000",
	}
	for in, want := range valid {
		got, ok := NormalizeSpokenNumber(in)
		if !ok || got != want {
			t.Fatalf("NormalizeSpokenNumber(%q) = (%q, %v), want (%q, true)", in, got, ok, want)
		}
	}
	invalid := []string{"", "一百二", "两万三", "一点", "abc"}
	for _, in := range invalid {
		if got, ok := NormalizeSpokenNumber(in); ok {
			t.Fatalf("expected %q rejected, got %q", in, got)
		}
	}
}

func TestMCPConfigurations(t *testing.T) {
	exe := MCPExecutablePath("/Applications/Portfolix.app")
	if !strings.HasSuffix(exe, "/Contents/MacOS/PortfolixMCP") {
		t.Fatalf("unexpected exe path: %s", exe)
	}
	if cmd := MCPConnectionCommand(MCPClientCodex, exe); !strings.Contains(cmd, "codex mcp add portfolix") {
		t.Fatalf("unexpected codex command: %s", cmd)
	}
	if cmd := MCPConnectionCommand(MCPClientClaudeDesktop, exe); cmd != "" {
		t.Fatalf("expected empty command for claudeDesktop, got %s", cmd)
	}
	for _, cli := range AllMCPClients {
		cfg, err := MCPConfiguration(cli, exe)
		if err != nil || !strings.Contains(cfg, exe) {
			t.Fatalf("MCPConfiguration(%s) failed: err=%v cfg=%q", cli, err, cfg)
		}
	}
}

func TestScheduleAndTrend(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, loc)
	lastRun := now.Add(-30 * time.Minute)
	delay := NextPriceUpdateDelaySeconds("1 小时", 9*60, nil, &lastRun, nil, now, loc)
	if delay != 30*60 {
		t.Fatalf("delay = %d, want 1800", delay)
	}

	// Same-day merge replaces last element.
	sameDay := now.Add(-1 * time.Hour)
	merged := MergeDailyPriceTrend([]float64{10, 11}, 12, &sameDay, now, 7, loc)
	if len(merged) != 2 || merged[1] != 12 {
		t.Fatalf("same-day merge = %v", merged)
	}
	// Next-day merge appends.
	yesterday := now.AddDate(0, 0, -1)
	merged2 := MergeDailyPriceTrend([]float64{10, 11}, 12, &yesterday, now, 7, loc)
	if len(merged2) != 3 || merged2[2] != 12 {
		t.Fatalf("next-day merge = %v", merged2)
	}
}

func TestReconciliationCostKnown(t *testing.T) {
	revAt := "2026-12-03T10:00:00Z"
	revDay := "2026-12-03"
	recs := []RecordedReconciliation{
		{Asset: TradeAccountRef{ID: "a1"}, CostKnown: false, EffectiveAt: "2026-12-01T10:00:00Z", EffectiveDay: "2026-12-01", Sequence: 1, ReversedAt: &revAt, ReversalDay: &revDay},
	}
	if ReconciliationCostKnown(recs, "a1", nil, "2026-12-02") {
		t.Fatal("expected unknown on 2026-12-02")
	}
	if !ReconciliationCostKnown(recs, "a1", nil, "2026-12-03") {
		t.Fatal("expected restored known on 2026-12-03 after reversal")
	}

	// Verify trade profit adjustment math with exact decimals.
	tr := RecordedTradeProfit{
		Asset:          TradeAccountRef{ID: "a1"},
		Side:           "buy",
		TradeDate:      "2026-12-05",
		Quantity:       "10",
		ExecutionPrice: "100",
		Fees:           "5",
		CashAmount:     "1005",
		RateFromCNY:    "1",
	}
	uv := map[string]map[string]decimal.Decimal{
		"a1": {"2026-12-04": decimal.NewFromInt(102)},
	}
	adj := TradeProfitAdjustments([]RecordedTradeProfit{tr}, uv, "2026-12-05")
	// 10 * (102 - 100) - 5 = 15
	if got := adj["2026-12-05"]["a1"].String(); got != "15" {
		t.Fatalf("trade adj = %s, want 15", got)
	}
}
