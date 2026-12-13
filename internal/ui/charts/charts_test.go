package charts

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
)

func TestAllFourChartsRenderAcrossThemes(t *testing.T) {
	now := time.Date(2026, 12, 5, 14, 0, 0, 0, time.Local)
	ds := domain.BuildDemoDataset(domain.LangZH, now)
	perf := analytics.ComputePerformanceSeries(ds.SnapshotHistory, ds.DailyProfitHistory, analytics.RangeAll, now)
	trend := analytics.Compute30DayTrend(ds.SnapshotHistory, now)
	months := analytics.ComputeCalendarMonths(ds.DailyProfitHistory, now)

	var tmItems []analytics.TreemapInput
	for _, p := range ds.Positions {
		w, _ := p.MarketValueCNY().Float64()
		tp, _ := p.TodayProfitRate().Float64()
		tmItems = append(tmItems, analytics.TreemapInput{
			ID: p.ID, Name: p.Name, Symbol: p.Symbol, Class: p.Category.AssetClass(),
			Weight: w, SharePct: 12.5, TodayPct: tp, TodayCNY: p.TodayProfitCNY(), ValueCNY: p.MarketValueCNY(),
		})
	}

	heroSt := NewHeroChartState()
	sparkSt := &Sparkline30DState{HoverIndex: -1}
	calSt := &ProfitCalendarState{}
	tmSt := &TreemapState{}
	calMode := "bar"
	cloudMode := "today"
	tok := theme.Resolve(theme.PaletteAmethyst, true, theme.PnLRedUp, true)

	view := func(c *ui.Context) {
		c.SetTheme(tok.ToUITheme())
		ui.Column(c).Fill().Gap(8).Padding(12).Children(func() {
			ui.Box(c).Height(200).FillWidth().Children(func() {
				HeroChart(c, heroSt, HeroChartData{
					Dates: perf.Dates, AxisTicks: perf.AxisTicks,
					ProfitSeries: perf.ProfitSeriesCNY, DrawdownSeries: perf.DrawdownCNY,
					MaxDDLabel: "最大回撤 -4.06%", EndValueLabel: "+¥70.0K",
				}, tok)
			})
			Sparkline30D(c, sparkSt, trend, false, tok)
			ui.Row(c).Height(150).FillWidth().Gap(12).AlignItems(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).FillHeight().Children(func() {
					ProfitCalendar(c, calSt, months[len(months)-1], calMode, false, tok)
				})
				ui.Box(c).Grow(1).FillHeight().Children(func() {
					InvestmentCloudTreemap(c, tmSt, tmItems, cloudMode, false, tok)
				})
			})
		})
	}

	tt := ui.NewTester(view, 900, 440)
	for _, pal := range theme.AllPalettes {
		for _, dark := range []bool{true, false} {
			tok = theme.Resolve(pal, dark, theme.PnLRedUp, true)
			calMode = "bar"
			cloudMode = "today"
			tt.Frame()
			calMode = "cal"
			cloudMode = "dist"
			tt.Frame()
		}
	}
}

func TestChartPointerHoverTrackingWithOffset(t *testing.T) {
	now := time.Date(2026, 12, 5, 14, 0, 0, 0, time.Local)
	ds := domain.BuildDemoDataset(domain.LangZH, now)
	perf := analytics.ComputePerformanceSeries(ds.SnapshotHistory, ds.DailyProfitHistory, analytics.RangeAll, now)
	trend := analytics.Compute30DayTrend(ds.SnapshotHistory, now)
	months := analytics.ComputeCalendarMonths(ds.DailyProfitHistory, now)
	curMonth := months[len(months)-2] // Full prior month (all 30 days populated)

	var tmItems []analytics.TreemapInput
	for _, p := range ds.Positions {
		w, _ := p.MarketValueCNY().Float64()
		tp, _ := p.TodayProfitRate().Float64()
		tmItems = append(tmItems, analytics.TreemapInput{
			ID: p.ID, Name: p.Name, Symbol: p.Symbol, Class: p.Category.AssetClass(),
			Weight: w, SharePct: 12.5, TodayPct: tp, TodayCNY: p.TodayProfitCNY(), ValueCNY: p.MarketValueCNY(),
		})
	}

	heroSt := NewHeroChartState()
	sparkSt := &Sparkline30DState{HoverIndex: -1}
	calSt := &ProfitCalendarState{}
	tmSt := &TreemapState{}
	calMode := "bar"
	tok := theme.Resolve(theme.PaletteAmethyst, true, theme.PnLRedUp, true)

	// Place every chart inside non-zero offsets (matching real Overview coordinates)
	// to verify PointerPosition element-local math does NOT double-subtract bounds.X/Y.
	view := func(c *ui.Context) {
		c.SetTheme(tok.ToUITheme())
		ui.Column(c).Fill().Padding(60, 40, 20, 320).Gap(16).Children(func() {
			ui.Box(c).Height(180).FillWidth().Children(func() {
				HeroChart(c, heroSt, HeroChartData{
					Dates: perf.Dates, AxisTicks: perf.AxisTicks,
					ProfitSeries: perf.ProfitSeriesCNY, DrawdownSeries: perf.DrawdownCNY,
					MaxDDLabel: "最大回撤 -4.06%", EndValueLabel: "+¥70.0K",
				}, tok)
			})
			ui.Box(c).Width(144).Children(func() {
				Sparkline30D(c, sparkSt, trend, false, tok)
			})
			ui.Row(c).Height(140).FillWidth().Gap(20).AlignItems(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).FillHeight().Children(func() {
					ProfitCalendar(c, calSt, curMonth, calMode, false, tok)
				})
				ui.Box(c).Grow(1).FillHeight().Children(func() {
					InvestmentCloudTreemap(c, tmSt, tmItems, "today", false, tok)
				})
			})
		})
	}

	tt := ui.NewTester(view, 900, 500)
	tt.Frame()

	// 1. HeroChart sits at x=[320..860], y=[60..240]
	tt.Move(340, 140)
	tt.Frame()
	leftIdx := heroSt.HoverIndex
	tt.Move(590, 140)
	tt.Frame()
	midIdx := heroSt.HoverIndex
	tt.Move(840, 140)
	tt.Frame()
	rightIdx := heroSt.HoverIndex
	if !(leftIdx >= 0 && leftIdx < midIdx && midIdx < rightIdx && rightIdx < len(perf.ProfitSeriesCNY)) {
		t.Fatalf("HeroChart hover did not track pointer: left=%d mid=%d right=%d (n=%d)", leftIdx, midIdx, rightIdx, len(perf.ProfitSeriesCNY))
	}

	// 2. Sparkline30D sits at x=[320..464], y=[256..280]
	tt.Move(328, 268)
	tt.Frame()
	sLeft := sparkSt.HoverIndex
	tt.Move(392, 268)
	tt.Frame()
	sMid := sparkSt.HoverIndex
	tt.Move(458, 268)
	tt.Frame()
	sRight := sparkSt.HoverIndex
	if !(sLeft >= 0 && sLeft < sMid && sMid < sRight && sRight <= 29) {
		t.Fatalf("Sparkline30D hover did not track pointer: left=%d mid=%d right=%d", sLeft, sMid, sRight)
	}

	// 3. ProfitCalendar bar mode sits at x=[320..580], y=[296..436] (Nov 6..30 populated)
	tt.Move(400, 360)
	tt.Frame()
	cLeft := calSt.HoverDay
	tt.Move(540, 360)
	tt.Frame()
	cRight := calSt.HoverDay
	if cLeft <= 0 || cRight <= cLeft {
		t.Fatalf("ProfitCalendar(bar) hover did not track pointer: left=%d right=%d", cLeft, cRight)
	}

	// 3b. ProfitCalendar cal mode
	calMode = "cal"
	tt.Frame()
	tt.Move(420, 355)
	tt.Frame()
	calTop := calSt.HoverDay
	tt.Move(500, 410)
	tt.Frame()
	calBot := calSt.HoverDay
	if calTop <= 0 || calBot <= calTop {
		t.Fatalf("ProfitCalendar(cal) hover did not track pointer: top=%d bot=%d", calTop, calBot)
	}

	// 4. Treemap sits at x=[600..860], y=[296..436]
	tt.Move(640, 340)
	tt.Frame()
	tmLeft := tmSt.HoverID
	tt.Move(830, 410)
	tt.Frame()
	tmRight := tmSt.HoverID
	if tmLeft == "" || tmRight == "" || tmLeft == tmRight {
		t.Fatalf("Treemap hover did not distinguish tiles: left=%q right=%q", tmLeft, tmRight)
	}
}

func TestSplitProfitSignRunsDualBandLossAndTreemapEllipsis(t *testing.T) {
	// NEW-2: Exact linear zero-crossing segmentation (+100 -> -100 crosses at x=0.5; -50 -> +150 crosses at x=2.25).
	vals := []float32{100, -100, -50, 150}
	xAt := func(i int) float32 { return float32(i) }
	runs := SplitProfitSignRuns(vals, xAt)
	if len(runs) != 3 {
		t.Fatalf("expected 3 sign runs (+, -, +), got %d", len(runs))
	}
	if !runs[0].IsPos || runs[1].IsPos || !runs[2].IsPos {
		t.Fatalf("unexpected run signs: %+v", runs)
	}
	cross1 := runs[0].Points[len(runs[0].Points)-1]
	if math.Abs(float64(cross1.X-0.5)) > 1e-4 || cross1.V != 0 {
		t.Fatalf("expected first zero crossing at (0.5, 0), got %+v", cross1)
	}
	cross2 := runs[1].Points[len(runs[1].Points)-1]
	if math.Abs(float64(cross2.X-2.25)) > 1e-4 || cross2.V != 0 {
		t.Fatalf("expected second zero crossing at (2.25, 0), got %+v", cross2)
	}

	// NEW-2: Dual-band HeroChart renders mixed profit/loss + independent drawdown + right Y-axis labels without overlap or panic.
	tok := theme.Resolve(theme.PaletteAmethyst, true, theme.PnLRedUp, true)
	heroSt := NewHeroChartState()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(12).Background(tok.Canvas).Children(func() {
			HeroChart(c, heroSt, HeroChartData{
				Dates:          []string{"11/06", "11/16", "11/26", "12/06"},
				AxisTicks:      []string{"11/06", "11/16", "11/26", "12/06"},
				ProfitSeries:   vals,
				DrawdownSeries: []float32{0, -180, -140, -20},
				MaxDDLabel:     "最大回撤 -5.20%",
				EndValueLabel:  "+¥150",
				FormatYAxis: func(cny float64) string {
					if cny == 0 {
						return "¥0"
					}
					return fmt.Sprintf("%+.0f", cny)
				},
				ReducedMotion: true,
			}, tok)
		})
	}, 620, 220)
	tt.Frame()
	// Hover near index 1 (x ≈ 1/3 of plot width) where P&L is -100
	tt.Move(200, 90)
	tt.Frame()
	if heroSt.HoverIndex < 1 || heroSt.HoverIndex > 2 {
		t.Fatalf("expected hover over negative region to resolve index 1 or 2, got %d", heroSt.HoverIndex)
	}

	// P3-2: Treemap narrow tile title ellipsis helper gracefully truncates with "…".
	measure := func(s string) float32 { return float32(len([]rune(s))) * 11.0 }
	if got := EllipsizeWithMeasure("招商银行", 100, measure); got != "招商银行" {
		t.Fatalf("expected wide tile to keep full name, got %q", got)
	}
	if got := EllipsizeWithMeasure("招商银行", 34, measure); got != "招商…" {
		t.Fatalf("expected narrow tile to ellipsize to 招商…, got %q", got)
	}
}

func TestHeroChartPureLossAnchorsZeroTopAndDualSpanMaxDD(t *testing.T) {
	// R6-B2 + R6-N2: Pure-loss series (all <= 0) must anchor upper band top directly at ¥0
	// (never fabricating a positive Y-axis tick), and render dual-span MaxDDPrefix + MaxDDValue cleanly.
	tok := theme.Resolve(theme.PaletteAmethyst, true, theme.PnLRedUp, true)
	heroSt := NewHeroChartState()
	var seenTicks []float64
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(12).Background(tok.Canvas).Children(func() {
			HeroChart(c, heroSt, HeroChartData{
				Dates:          []string{"11/06", "11/16", "11/26", "12/06"},
				AxisTicks:      []string{"11/06", "11/16", "11/26", "12/06"},
				ProfitSeries:   []float32{0, -45000, -117400, -82000},
				DrawdownSeries: []float32{0, -45000, -117400, -82000},
				MaxDDPrefix:    "最大回撤 ",
				MaxDDValue:     "-14.8%",
				EndValueLabel:  "-¥82.0K",
				FormatYAxis: func(cny float64) string {
					seenTicks = append(seenTicks, cny)
					if cny == 0 {
						return "¥0"
					}
					return fmt.Sprintf("%+.1fK", cny/1000)
				},
				ReducedMotion: true,
			}, tok)
		})
	}, 620, 220)
	tt.Frame()

	if len(seenTicks) == 0 {
		t.Fatalf("expected FormatYAxis to be invoked for right-side Y-axis ticks")
	}
	hasZero := false
	hasNeg := false
	for _, v := range seenTicks {
		if v > 0 {
			t.Fatalf("R6-B2 violation: pure-loss HeroChart fabricated positive Y-axis tick %.2f (all ticks: %v)", v, seenTicks)
		}
		if v == 0 {
			hasZero = true
		}
		if v < 0 {
			hasNeg = true
		}
	}
	if !hasZero || !hasNeg {
		t.Fatalf("expected both ¥0 anchor and negative valley tick in pure-loss mode, got %v", seenTicks)
	}
}
