package analytics

import (
	"math"
	"testing"
	"time"

	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/shopspring/decimal"
)

func TestDemoAnalyticsAndGuardrails(t *testing.T) {
	now := time.Date(2026, 12, 5, 14, 0, 0, 0, time.Local)
	ds := domain.BuildDemoDataset(domain.LangZH, now)
	if len(ds.Positions) != 8 || len(ds.SnapshotHistory) != 30 || len(ds.DailyProfitHistory) != 29 {
		t.Fatalf("unexpected demo counts: pos=%d snap=%d dp=%d", len(ds.Positions), len(ds.SnapshotHistory), len(ds.DailyProfitHistory))
	}

	sum := ComputePortfolioSummary(ds.Positions, nil, nil)
	if !sum.TotalValueCNY.IsPositive() || !sum.CashCNY.IsPositive() || sum.ClassCount != 4 {
		t.Fatalf("unexpected summary: %+v", sum)
	}

	perf := ComputePerformanceSeries(ds.SnapshotHistory, ds.DailyProfitHistory, RangeAll, now)
	if len(perf.ProfitSeriesCNY) != 30 || perf.MaxDrawdownPct >= 0 {
		t.Fatalf("expected 30 perf points and negative maxDD, got len=%d maxDD=%.2f", len(perf.ProfitSeriesCNY), perf.MaxDrawdownPct)
	}
	// NEW-2: Verify demo curve showcases both negative (浮亏) and positive (浮盈) zero-crossing segments.
	hasPosPnl, hasNegPnl := false, false
	for _, v := range perf.ProfitSeriesCNY {
		if v > 0 {
			hasPosPnl = true
		} else if v < 0 {
			hasNegPnl = true
		}
	}
	if !hasPosPnl || !hasNegPnl {
		t.Fatalf("expected Demo dataset to span both positive and negative P&L for zero-crossing Hero chart")
	}

	trend := Compute30DayTrend(ds.SnapshotHistory, now)
	if len(trend) != 30 || trend[29].LabelZH != "12月5日" || trend[28].LabelZH != "12月4日" {
		t.Fatalf("unexpected 30d trend: last=%+v prev=%+v", trend[29], trend[28])
	}

	months := ComputeCalendarMonths(ds.DailyProfitHistory, now)
	if len(months) < 2 {
		t.Fatalf("expected at least 2 calendar months across 30 days, got %d", len(months))
	}

	guards := domain.EvaluateAllGuardrails(ds.Positions, ds.RiskProfile, &perf.MaxDrawdownPct)
	if len(guards) != 6 {
		t.Fatalf("expected 6 guardrails, got %d", len(guards))
	}

	var tmItems []TreemapInput
	for _, p := range ds.Positions {
		w, _ := p.MarketValueCNY().Float64()
		tmItems = append(tmItems, TreemapInput{ID: p.ID, Name: p.Name, Class: p.Category.AssetClass(), Weight: w})
	}
	rects := SquarifyLayout(tmItems, 0, 0, 320, 140)
	if len(rects) != 8 {
		t.Fatalf("expected 8 treemap rects, got %d", len(rects))
	}
}

func TestSingleSnapshotFlatBaselineAndEqualTreemap(t *testing.T) {
	now := time.Date(2026, 12, 6, 16, 0, 0, 0, time.Local)
	single := []domain.PortfolioSnapshot{{
		Date:           "2026-12-06",
		TotalValueCNY:  decimal.NewFromInt(50000),
		TotalCostCNY:   decimal.NewFromInt(50000),
		TotalProfitCNY: decimal.Zero,
		CostKnown:      true,
	}}
	perf1M := ComputePerformanceSeries(single, nil, RangeAll, now)
	if !perf1M.IsBaseline {
		t.Fatalf("expected IsBaseline=true for single snapshot")
	}
	if len(perf1M.ProfitSeriesCNY) != 30 || len(perf1M.AxisTicks) != 4 {
		t.Fatalf("expected 30 baseline points and 4 axis ticks, got pts=%d ticks=%d", len(perf1M.ProfitSeriesCNY), len(perf1M.AxisTicks))
	}
	if perf1M.AxisTicks[0] != "11/06" || perf1M.AxisTicks[3] != "12/06" {
		t.Fatalf("unexpected 1M baseline ticks: %v", perf1M.AxisTicks)
	}
	for i, v := range perf1M.ProfitSeriesCNY {
		if v != 0 {
			t.Fatalf("expected flat 0 at index %d, got %v", i, v)
		}
	}

	perf3M := ComputePerformanceSeries(single, nil, Range3M, now)
	if perf3M.AxisTicks[0] != "09/06" || perf3M.AxisTicks[3] != "12/06" {
		t.Fatalf("unexpected 3M baseline ticks: %v", perf3M.AxisTicks)
	}

	// Equal-weight 0% today P&L holdings must get identical areas in SquarifyLayout.
	eq := []TreemapInput{
		{ID: "1", Name: "腾讯控股", Weight: 1.0, ValueCNY: decimal.NewFromInt(80000)},
		{ID: "2", Name: "Bilibili", Weight: 1.0, ValueCNY: decimal.NewFromInt(2000)},
	}
	rects := SquarifyLayout(eq, 0, 0, 320, 140)
	if len(rects) != 2 {
		t.Fatalf("expected 2 equal rects, got %d", len(rects))
	}
	area0 := float64(rects[0].W) * float64(rects[0].H)
	area1 := float64(rects[1].W) * float64(rects[1].H)
	if math.Abs(area0-area1) > 1.0 {
		t.Fatalf("expected equal areas for flat holdings, got area0=%.2f area1=%.2f", area0, area1)
	}
}
