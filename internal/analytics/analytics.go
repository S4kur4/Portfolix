package analytics

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/shopspring/decimal"
)

// ClassAllocation summarizes one of the 5 universal asset classes.
type ClassAllocation struct {
	Class     theme.AssetClass
	ValueCNY  decimal.Decimal
	SharePct  float64
	ItemCount int
}

// PortfolioSummary aggregates top-level metrics for Overview and Menu Bar.
type PortfolioSummary struct {
	TotalValueCNY       decimal.Decimal
	TotalCostCNY        decimal.Decimal
	CashCNY             decimal.Decimal
	UnrealizedProfitCNY decimal.Decimal
	UnrealizedRatePct   decimal.Decimal
	RealizedProfitCNY   decimal.Decimal
	TodayProfitCNY      decimal.Decimal
	TodayRatePct        decimal.Decimal
	CostKnown           bool
	HoldingCount        int
	ClassCount          int
	Allocations         []ClassAllocation
}

// ComputePortfolioSummary aggregates all current holdings and realized profits.
func ComputePortfolioSummary(
	positions []domain.Position,
	trades []domain.TradeRecord,
	closures []domain.ClosureRecord,
) PortfolioSummary {
	var sum PortfolioSummary
	sum.CostKnown = true
	sum.HoldingCount = len(positions)

	classTotals := make(map[theme.AssetClass]decimal.Decimal)
	classCounts := make(map[theme.AssetClass]int)

	for _, p := range positions {
		mv := p.MarketValueCNY()
		sum.TotalValueCNY = sum.TotalValueCNY.Add(mv)
		if p.Category == domain.CategoryCash {
			sum.CashCNY = sum.CashCNY.Add(mv)
		}
		if p.CostKnown {
			sum.TotalCostCNY = sum.TotalCostCNY.Add(p.TotalCostCNY())
		} else {
			sum.CostKnown = false
		}
		sum.TodayProfitCNY = sum.TodayProfitCNY.Add(p.TodayProfitCNY())

		cls := p.Category.AssetClass()
		classTotals[cls] = classTotals[cls].Add(mv)
		classCounts[cls]++
	}

	if sum.CostKnown {
		sum.UnrealizedProfitCNY = sum.TotalValueCNY.Sub(sum.TotalCostCNY)
		// Clamp sub-cent division dust so freshly added holdings never render "-¥0" / "-0.00%".
		if sum.UnrealizedProfitCNY.Abs().LessThan(decimal.NewFromFloat(0.005)) {
			sum.UnrealizedProfitCNY = decimal.Zero
			sum.UnrealizedRatePct = decimal.Zero
		} else if sum.TotalCostCNY.IsPositive() {
			sum.UnrealizedRatePct = sum.UnrealizedProfitCNY.Div(sum.TotalCostCNY).Mul(decimal.NewFromInt(100))
			if sum.UnrealizedRatePct.Abs().LessThan(decimal.NewFromFloat(0.005)) {
				sum.UnrealizedRatePct = decimal.Zero
			}
		}
	}

	prevTotal := sum.TotalValueCNY.Sub(sum.TodayProfitCNY)
	if prevTotal.IsPositive() {
		sum.TodayRatePct = sum.TodayProfitCNY.Div(prevTotal).Mul(decimal.NewFromInt(100))
	}

	for _, tr := range trades {
		if tr.IsReversed() {
			continue
		}
		if rp := tr.RealizedProfitCNY(); rp != nil {
			sum.RealizedProfitCNY = sum.RealizedProfitCNY.Add(*rp)
		}
	}
	for _, cl := range closures {
		if cl.IsReversed() {
			continue
		}
		sum.RealizedProfitCNY = sum.RealizedProfitCNY.Add(cl.RealizedProfitCNY())
	}

	totalF, _ := sum.TotalValueCNY.Float64()
	order := []theme.AssetClass{theme.ClassStock, theme.ClassFund, theme.ClassCash, theme.ClassCrypto, theme.ClassOther}
	for _, cls := range order {
		cnt := classCounts[cls]
		if cnt == 0 {
			continue
		}
		val := classTotals[cls]
		vf, _ := val.Float64()
		pct := 0.0
		if totalF > 0 {
			pct = (vf / totalF) * 100
		}
		sum.Allocations = append(sum.Allocations, ClassAllocation{
			Class:     cls,
			ValueCNY:  val,
			SharePct:  pct,
			ItemCount: cnt,
		})
	}
	sum.ClassCount = len(sum.Allocations)
	return sum
}

// PerformanceRange identifies the 4 Hero Chart time ranges.
type PerformanceRange string

const (
	Range1M  PerformanceRange = "1m"
	Range3M  PerformanceRange = "3m"
	Range1Y  PerformanceRange = "1y"
	RangeAll PerformanceRange = "all"
)

// PerformanceSeries holds computed series & statistics for the Hero Profit & Drawdown Chart.
type PerformanceSeries struct {
	Dates           []string
	AxisTicks       []string
	ProfitSeriesCNY []float32
	DrawdownCNY     []float32
	DrawdownPct     []float64
	MaxDrawdownPct  float64
	VolatilityPct   float64
	WinRatePct      float64
	WorstDayCNY     decimal.Decimal
	IsBaseline      bool // true when synthesized flat baseline from <2 real snapshot days
}

// ComputePerformanceSeries computes the range-filtered profit, drawdown, volatility, win rate, and worst day metrics.
func ComputePerformanceSeries(
	snapshots []domain.PortfolioSnapshot,
	dailyProfits []domain.DailyProfitPoint,
	rng PerformanceRange,
	now time.Time,
) PerformanceSeries {
	var out PerformanceSeries
	if len(snapshots) == 0 {
		return out
	}

	sorted := append([]domain.PortfolioSnapshot(nil), snapshots...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Date < sorted[j].Date })

	cutoff := ""
	switch rng {
	case Range1M:
		cutoff = now.AddDate(0, -1, 0).Format("2006-01-02")
	case Range3M:
		cutoff = now.AddDate(0, -3, 0).Format("2006-01-02")
	case Range1Y:
		cutoff = now.AddDate(-1, 0, 0).Format("2006-01-02")
	}

	var filtered []domain.PortfolioSnapshot
	for _, s := range sorted {
		if cutoff == "" || s.Date >= cutoff {
			filtered = append(filtered, s)
		}
	}
	if len(filtered) == 0 {
		filtered = sorted
	}

	if len(filtered) == 1 {
		// Single real snapshot day (e.g. newly added holdings on Day 1):
		// synthesize a flat baseline series spanning the active range (default 1M) so the
		// dot-matrix chart renders a clean horizontal line + date axis instead of a blank state.
		snap := filtered[0]
		profF, _ := snap.TotalProfitCNY.Float64()
		if math.Abs(profF) < 0.005 {
			profF = 0
		}
		endDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if parsed, err := time.Parse("2006-01-02", snap.Date); err == nil {
			endDate = parsed
		}
		startDate := endDate.AddDate(0, -1, 0)
		switch rng {
		case Range3M:
			startDate = endDate.AddDate(0, -3, 0)
		case Range1Y:
			startDate = endDate.AddDate(-1, 0, 0)
		}
		const points = 30
		span := endDate.Sub(startDate)
		out.IsBaseline = true
		for i := 0; i < points; i++ {
			d := startDate.Add(time.Duration(float64(span) * float64(i) / float64(points-1)))
			out.Dates = append(out.Dates, d.Format("01/02"))
			out.ProfitSeriesCNY = append(out.ProfitSeriesCNY, float32(profF))
			out.DrawdownCNY = append(out.DrawdownCNY, 0)
			out.DrawdownPct = append(out.DrawdownPct, 0)
		}
		tickCount := 4
		for i := 0; i < tickCount; i++ {
			idx := int(math.Round(float64(i) * float64(points-1) / float64(tickCount-1)))
			out.AxisTicks = append(out.AxisTicks, out.Dates[idx])
		}
		return out
	}

	peakVal := 0.0
	peakProfit := math.Inf(-1)
	for _, s := range filtered {
		valF, _ := s.TotalValueCNY.Float64()
		profF, _ := s.TotalProfitCNY.Float64()
		if valF > peakVal {
			peakVal = valF
		}
		if profF > peakProfit {
			peakProfit = profF
		}
		ddCNY := 0.0
		ddPct := 0.0
		if peakVal > 0 && valF < peakVal {
			ddCNY = valF - peakVal // negative
			ddPct = (ddCNY / peakVal) * 100
		}
		if ddPct < out.MaxDrawdownPct {
			out.MaxDrawdownPct = ddPct
		}
		label := s.Date
		if len(s.Date) == 10 {
			label = s.Date[5:7] + "/" + s.Date[8:10]
		}
		out.Dates = append(out.Dates, label)
		out.ProfitSeriesCNY = append(out.ProfitSeriesCNY, float32(profF))
		out.DrawdownCNY = append(out.DrawdownCNY, float32(ddCNY))
		out.DrawdownPct = append(out.DrawdownPct, ddPct)
	}

	// Build 4-5 evenly spaced axis ticks: MM/DD when span <= 365 days, deduplicated YY/MM when > 365 days.
	n := len(filtered)
	if n >= 2 {
		spanDays := 0
		if d0, err0 := time.Parse("2006-01-02", filtered[0].Date); err0 == nil {
			if d1, err1 := time.Parse("2006-01-02", filtered[n-1].Date); err1 == nil {
				spanDays = int(d1.Sub(d0).Hours() / 24)
			}
		}
		useYearMonth := spanDays > 365
		tickCount := 4
		if (rng == RangeAll || rng == Range1Y) && n >= 5 {
			tickCount = 5
		}
		if n < tickCount {
			tickCount = n
		}
		for i := 0; i < tickCount; i++ {
			idx := int(math.Round(float64(i) * float64(n-1) / float64(tickCount-1)))
			rawDate := filtered[idx].Date
			tk := rawDate
			if len(rawDate) == 10 {
				if useYearMonth {
					tk = rawDate[2:4] + "/" + rawDate[5:7]
				} else {
					tk = rawDate[5:7] + "/" + rawDate[8:10]
				}
			}
			// Guard against identical adjacent labels on sparse multi-year data
			if len(out.AxisTicks) > 0 && out.AxisTicks[len(out.AxisTicks)-1] == tk && len(rawDate) == 10 {
				tk = rawDate[5:7] + "/" + rawDate[8:10]
			}
			out.AxisTicks = append(out.AxisTicks, tk)
		}
	}

	// Compute win rate, worst day, and annualized daily volatility from dailyProfits inside range.
	var rets []float64
	winDays, activeDays := 0, 0
	valByDate := make(map[string]float64, len(sorted))
	for _, s := range sorted {
		f, _ := s.TotalValueCNY.Float64()
		valByDate[s.Date] = f
	}
	for _, dp := range dailyProfits {
		if cutoff != "" && dp.Date < cutoff {
			continue
		}
		if dp.ProfitCNY.LessThan(out.WorstDayCNY) {
			out.WorstDayCNY = dp.ProfitCNY
		}
		if !dp.ProfitCNY.IsZero() {
			activeDays++
			if dp.ProfitCNY.IsPositive() {
				winDays++
			}
		}
		if v := valByDate[dp.Date]; v > 0 {
			pf, _ := dp.ProfitCNY.Float64()
			rets = append(rets, pf/v)
		}
	}
	if activeDays > 0 {
		out.WinRatePct = (float64(winDays) / float64(activeDays)) * 100
	}
	if len(rets) >= 2 {
		mean := 0.0
		for _, r := range rets {
			mean += r
		}
		mean /= float64(len(rets))
		varSq := 0.0
		for _, r := range rets {
			d := r - mean
			varSq += d * d
		}
		std := math.Sqrt(varSq / float64(len(rets)-1))
		out.VolatilityPct = std * math.Sqrt(252) * 100
	}

	return out
}

// Trend30DayPoint represents one real calendar day bar in the Overview 30-day sparkline.
type Trend30DayPoint struct {
	Date      string // YYYY-MM-DD
	LabelZH   string // e.g. 12月4日
	LabelEN   string // e.g. Dec 4
	ValueCNY  decimal.Decimal
	HeightPct float32 // 18..100 visual bar height
	HasData   bool
}

// Compute30DayTrend builds exactly 30 bars anchored to real calendar dates ending at now.
func Compute30DayTrend(snapshots []domain.PortfolioSnapshot, now time.Time) []Trend30DayPoint {
	byDate := make(map[string]decimal.Decimal, len(snapshots))
	for _, s := range snapshots {
		byDate[s.Date] = s.TotalValueCNY
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	pts := make([]Trend30DayPoint, 30)
	minV, maxV := math.Inf(1), math.Inf(-1)
	for i := 0; i < 30; i++ {
		d := today.AddDate(0, 0, -(29 - i))
		iso := d.Format("2006-01-02")
		pt := Trend30DayPoint{
			Date:    iso,
			LabelZH: fmt.Sprintf("%d月%d日", int(d.Month()), d.Day()),
			LabelEN: d.Format("Jan 2"),
		}
		if v, ok := byDate[iso]; ok {
			pt.ValueCNY = v
			pt.HasData = true
			vf, _ := v.Float64()
			if vf < minV {
				minV = vf
			}
			if vf > maxV {
				maxV = vf
			}
		}
		pts[i] = pt
	}
	span := maxV - minV
	for i := range pts {
		if !pts[i].HasData {
			pts[i].HeightPct = 14
			continue
		}
		vf, _ := pts[i].ValueCNY.Float64()
		if span <= 0 {
			pts[i].HeightPct = 62
		} else {
			pts[i].HeightPct = float32(24 + ((vf-minV)/span)*72)
		}
	}
	return pts
}

// CalendarMonthData represents one month in the Overview Profit Calendar widget.
type CalendarMonthData struct {
	Year         int
	Month        int
	LabelZH      string
	LabelEN      string
	DaysInMonth  int
	StartWeekday int // 0 = Sun ... 6 = Sat
	TodayDay     int // >0 if this is the current calendar month
	TotalCNY     decimal.Decimal
	RecordedDays int
	Values       []*decimal.Decimal // length = DaysInMonth; nil for future/unrecorded days
}

// ComputeCalendarMonths groups dailyProfits by month, ensuring at least the current month exists.
func ComputeCalendarMonths(dailyProfits []domain.DailyProfitPoint, now time.Time) []CalendarMonthData {
	byYM := make(map[string]map[int]decimal.Decimal)
	for _, dp := range dailyProfits {
		t, err := time.Parse("2006-01-02", dp.Date)
		if err != nil {
			continue
		}
		ym := t.Format("2006-01")
		if byYM[ym] == nil {
			byYM[ym] = make(map[int]decimal.Decimal)
		}
		byYM[ym][t.Day()] = dp.ProfitCNY
	}
	curYM := now.Format("2006-01")
	if byYM[curYM] == nil {
		byYM[curYM] = make(map[int]decimal.Decimal)
	}

	keys := make([]string, 0, len(byYM))
	for k := range byYM {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	months := make([]CalendarMonthData, 0, len(keys))
	for _, ym := range keys {
		first, err := time.Parse("2006-01", ym)
		if err != nil {
			continue
		}
		nextMonth := first.AddDate(0, 1, 0)
		daysInMonth := int(nextMonth.Sub(first).Hours() / 24)
		md := CalendarMonthData{
			Year:         first.Year(),
			Month:        int(first.Month()),
			LabelZH:      fmt.Sprintf("%d年%d月", first.Year(), int(first.Month())),
			LabelEN:      first.Format("Jan 2006"),
			DaysInMonth:  daysInMonth,
			StartWeekday: int(first.Weekday()),
			Values:       make([]*decimal.Decimal, daysInMonth),
		}
		if first.Year() == now.Year() && first.Month() == now.Month() {
			md.TodayDay = now.Day()
		}
		for day, prof := range byYM[ym] {
			if day >= 1 && day <= daysInMonth {
				v := prof
				md.Values[day-1] = &v
				md.TotalCNY = md.TotalCNY.Add(prof)
				md.RecordedDays++
			}
		}
		months = append(months, md)
	}
	return months
}

// TreemapInput represents one item to place in a squarified treemap.
type TreemapInput struct {
	ID        string
	Name      string
	Symbol    string
	FilterKey string // Holdings category filter key ("cn" | "b" | "hk" | "us" | "fund" | "crypto" | "cash")
	Class     theme.AssetClass
	Weight    float64
	SharePct  float64
	TodayPct  float64
	TodayCNY  decimal.Decimal
	ValueCNY  decimal.Decimal
}

// TreemapRect is a positioned rectangle produced by SquarifyLayout.
type TreemapRect struct {
	Item       TreemapInput
	X, Y, W, H float32
}

// SquarifyLayout implements the exact squarified treemap algorithm from v0.2.0 design spec.
func SquarifyLayout(items []TreemapInput, x, y, w, h float32) []TreemapRect {
	if len(items) == 0 || w <= 0 || h <= 0 {
		return nil
	}
	filtered := make([]TreemapInput, 0, len(items))
	total := 0.0
	for _, it := range items {
		if it.Weight > 0 {
			filtered = append(filtered, it)
			total += it.Weight
		}
	}
	if total <= 0 {
		return nil
	}
	sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].Weight > filtered[j].Weight })

	type node struct {
		item TreemapInput
		area float64
	}
	rem := make([]node, len(filtered))
	totalArea := float64(w) * float64(h)
	for i, it := range filtered {
		rem[i] = node{item: it, area: (it.Weight / total) * totalArea}
	}

	worst := func(row []node, side float64) float64 {
		if len(row) == 0 || side <= 0 {
			return math.Inf(1)
		}
		s := 0.0
		minA, maxA := math.Inf(1), 0.0
		for _, r := range row {
			s += r.area
			if r.area < minA {
				minA = r.area
			}
			if r.area > maxA {
				maxA = r.area
			}
		}
		s2 := s * s
		w2 := side * side
		if s2 <= 0 || minA <= 0 {
			return math.Inf(1)
		}
		return math.Max((w2*maxA)/s2, s2/(w2*minA))
	}

	cx, cy, cw, ch := float64(x), float64(y), float64(w), float64(h)
	out := make([]TreemapRect, 0, len(rem))

	for len(rem) > 0 {
		horizontal := cw >= ch
		side := ch
		if !horizontal {
			side = cw
		}
		if side <= 0 {
			break
		}
		row := []node{rem[0]}
		rem = rem[1:]
		for len(rem) > 0 {
			cand := append(append([]node(nil), row...), rem[0])
			if worst(cand, side) <= worst(row, side) {
				row = cand
				rem = rem[1:]
			} else {
				break
			}
		}
		rowSum := 0.0
		for _, r := range row {
			rowSum += r.area
		}
		thick := rowSum / side
		offset := 0.0
		for _, r := range row {
			length := 0.0
			if thick > 0 {
				length = r.area / thick
			}
			if horizontal {
				out = append(out, TreemapRect{
					Item: r.item,
					X:    float32(cx), Y: float32(cy + offset),
					W:    float32(thick), H: float32(length),
				})
			} else {
				out = append(out, TreemapRect{
					Item: r.item,
					X:    float32(cx + offset), Y: float32(cy),
					W:    float32(length), H: float32(thick),
				})
			}
			offset += length
		}
		if horizontal {
			cx += thick
			cw -= thick
		} else {
			cy += thick
			ch -= thick
		}
	}
	return out
}
