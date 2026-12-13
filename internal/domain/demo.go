package domain

import (
	"math"
	"time"

	"github.com/shopspring/decimal"
)

const (
	DemoStateSettingKey   = "demo_mode.state"
	DemoEnabledSettingKey = "demo_mode.enabled"
	StarterStateKey       = "starter_portfolio.state"
)

// DemoDataset holds the pure in-memory demo portfolio (never written to SQLite).
type DemoDataset struct {
	Positions          []Position
	SnapshotHistory    []PortfolioSnapshot
	DailyProfitHistory []DailyProfitPoint
	RiskProfile        RiskProfile
}

// Demo curve includes a realistic dip below cost basis (days 11-16, negative unrealized P&L)
// followed by a zero-crossing recovery to +7.28% so Demo Mode showcases dual-band loss->profit rendering (§10.12 NEW-2).
var demoBaseCurve = [30]float64{
	0.9460, 0.9515, 0.9482, 0.9560, 0.9635,
	0.9602, 0.9698, 0.9784, 0.9850, 0.9680,
	0.9420, 0.9160, 0.9020, 0.8960, 0.9080,
	0.9220, 0.9440, 0.9578, 0.9652, 0.9615,
	0.9704, 0.9776, 0.9742, 0.9828, 0.9896,
	0.9864, 0.9918, 0.9962, 0.9970, 1.0000,
}

func makeDemoCurve(beta, phase, wiggle, todayChange float64) [30]float64 {
	var out [30]float64
	for i := 0; i < 30; i++ {
		if i == 29 {
			out[i] = 1.0
			continue
		}
		if i == 28 {
			out[i] = 1.0 / (1.0 + todayChange)
			continue
		}
		marketDelta := demoBaseCurve[i] - 1.0
		wave := math.Sin(float64(i)*0.72+phase) * wiggle
		v := 1.0 + marketDelta*beta + wave
		if v < 0.75 {
			v = 0.75
		}
		out[i] = v
	}
	return out
}

func roundDemoPrice(raw float64, cat AssetCategory) decimal.Decimal {
	places := int32(2)
	if cat == CategoryFund {
		places = 4
	}
	return decimal.NewFromFloat(raw).Round(places)
}

// BuildDemoDataset generates the deterministic 8-holding, 30-day demo portfolio anchored to now.
func BuildDemoDataset(lang AppLanguage, now time.Time) DemoDataset {
	type spec struct {
		id         string
		zh, en     string
		symbol     string
		cat        AssetCategory
		cur        DisplayCurrency
		qty        decimal.Decimal
		avgCost    decimal.Decimal
		latest     decimal.Decimal
		source     string
		freshness  Freshness
		mults      [30]float64
	}

	ones := [30]float64{}
	for i := range ones {
		ones[i] = 1.0
	}

	specs := []spec{
		{
			id: "D0000001-0001-4000-8000-000000000001", zh: "沪深300 ETF", en: "CSI 300 ETF", symbol: "510300",
			cat: CategoryFund, cur: CurrencyCNY, qty: decimal.NewFromInt(55000), avgCost: decimal.RequireFromString("3.820"),
			latest: decimal.RequireFromString("4.125"), source: "自动行情", freshness: FreshnessUpdated,
			mults: makeDemoCurve(0.95, 0.4, 0.0055, 0.0068),
		},
		{
			id: "D0000001-0001-4000-8000-000000000002", zh: "中证短债基金", en: "Short-Term Bond Fund", symbol: "004672",
			cat: CategoryFund, cur: CurrencyCNY, qty: decimal.NewFromInt(165000), avgCost: decimal.RequireFromString("1.062"),
			latest: decimal.RequireFromString("1.095"), source: "手动估值", freshness: FreshnessManual,
			mults: makeDemoCurve(0.08, 1.1, 0.0005, 0.0006),
		},
		{
			id: "D0000001-0001-4000-8000-000000000003", zh: "Apple", en: "Apple", symbol: "AAPL",
			cat: CategoryUSStock, cur: CurrencyUSD, qty: decimal.NewFromInt(90), avgCost: decimal.RequireFromString("212.50"),
			latest: decimal.RequireFromString("236.80"), source: "自动行情", freshness: FreshnessUpdated,
			mults: makeDemoCurve(1.15, 1.9, 0.0075, 0.0142),
		},
		{
			id: "D0000001-0001-4000-8000-000000000004", zh: "人民币现金", en: "CNY Cash", symbol: "CNY",
			cat: CategoryCash, cur: CurrencyCNY, qty: decimal.NewFromInt(150000), avgCost: decimal.NewFromInt(1),
			latest: decimal.NewFromInt(1), source: "面值账户", freshness: FreshnessUpdated,
			mults: ones,
		},
		{
			id: "D0000001-0001-4000-8000-000000000005", zh: "NVIDIA", en: "NVIDIA", symbol: "NVDA",
			cat: CategoryUSStock, cur: CurrencyUSD, qty: decimal.NewFromInt(95), avgCost: decimal.RequireFromString("118.40"),
			latest: decimal.RequireFromString("138.60"), source: "自动行情", freshness: FreshnessUpdated,
			mults: makeDemoCurve(1.65, 2.8, 0.0125, -0.0118),
		},
		{
			id: "D0000001-0001-4000-8000-000000000006", zh: "腾讯控股", en: "Tencent", symbol: "00700.HK",
			cat: CategoryHKStock, cur: CurrencyHKD, qty: decimal.NewFromInt(200), avgCost: decimal.RequireFromString("386.00"),
			latest: decimal.RequireFromString("428.60"), source: "自动行情", freshness: FreshnessUpdated,
			mults: makeDemoCurve(1.30, 3.7, 0.0090, 0.0185),
		},
		{
			id: "D0000001-0001-4000-8000-000000000007", zh: "Bitcoin", en: "Bitcoin", symbol: "BTC/USDT",
			cat: CategoryCrypto, cur: CurrencyUSDT, qty: decimal.RequireFromString("0.11"), avgCost: decimal.NewFromInt(84500),
			latest: decimal.NewFromInt(91800), source: "自动行情", freshness: FreshnessUpdated,
			mults: makeDemoCurve(2.05, 4.9, 0.0165, -0.0165),
		},
		{
			id: "D0000001-0001-4000-8000-000000000008", zh: "招商银行", en: "China Merchants Bank", symbol: "600036",
			cat: CategoryCNStock, cur: CurrencyCNY, qty: decimal.NewFromInt(2500), avgCost: decimal.RequireFromString("35.80"),
			latest: decimal.RequireFromString("38.60"), source: "自动行情", freshness: FreshnessUpdated,
			mults: makeDemoCurve(0.85, 5.5, 0.0065, -0.0052),
		},
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	fetchedAt := now.Add(-3 * time.Minute)
	quoteTime := fetchedAt.Format("2006-01-02 15:04")

	totalCostCNY := decimal.Zero
	for _, s := range specs {
		totalCostCNY = totalCostCNY.Add(s.qty.Mul(s.avgCost).Div(s.cur.RateFromCNY()))
	}

	dailyPrices := make([][30]decimal.Decimal, len(specs))
	for si, s := range specs {
		latestF, _ := s.latest.Float64()
		for d := 0; d < 30; d++ {
			if s.cat == CategoryCash || d == 29 {
				dailyPrices[si][d] = s.latest
			} else {
				dailyPrices[si][d] = roundDemoPrice(latestF*s.mults[d], s.cat)
			}
		}
	}

	snapshots := make([]PortfolioSnapshot, 0, 30)
	dailyProfits := make([]DailyProfitPoint, 0, 29)
	var prevVal *decimal.Decimal

	for d := 0; d < 30; d++ {
		dayDate := today.AddDate(0, 0, d-29)
		dayStr := dayDate.Format("2006-01-02")
		dayVal := decimal.Zero
		for si, s := range specs {
			dayVal = dayVal.Add(s.qty.Mul(dailyPrices[si][d]).Div(s.cur.RateFromCNY()))
		}
		profitCNY := dayVal.Sub(totalCostCNY)
		profitRate := decimal.Zero
		if totalCostCNY.IsPositive() {
			profitRate = profitCNY.Div(totalCostCNY).Mul(decimal.NewFromInt(100))
		}
		snapshots = append(snapshots, PortfolioSnapshot{
			Date:           dayStr,
			TotalValueCNY:  dayVal,
			TotalCostCNY:   totalCostCNY,
			TotalProfitCNY: profitCNY,
			ProfitRate:     profitRate,
			UpdatedAt:      now.UTC().Format(time.RFC3339),
			CostKnown:      true,
		})
		if prevVal != nil {
			dailyProfits = append(dailyProfits, DailyProfitPoint{
				Date:      dayStr,
				ProfitCNY: dayVal.Sub(*prevVal),
			})
		}
		v := dayVal
		prevVal = &v
	}

	positions := make([]Position, 0, len(specs))
	for si, s := range specs {
		name := s.zh
		if lang == LangEN {
			name = s.en
		}
		weekly := make([]float64, 7)
		for k := 0; k < 7; k++ {
			f, _ := dailyPrices[si][23+k].Float64()
			weekly[k] = f
		}
		yestUnit := dailyPrices[si][28].Div(s.cur.RateFromCNY())
		positions = append(positions, Position{
			ID:                  s.id,
			Name:                name,
			Symbol:              s.symbol,
			Category:            s.cat,
			QuoteCurrency:       s.cur,
			Quantity:            s.qty,
			TotalCost:           s.qty.Mul(s.avgCost),
			AverageCost:         s.avgCost,
			LatestPrice:         s.latest,
			Source:              s.source,
			QuoteTime:           quoteTime,
			FetchedAt:           fetchedAt,
			Freshness:           s.freshness,
			WeeklyTrend:         weekly,
			CreatedAt:           today.AddDate(0, 0, -29),
			UpdatedAt:           fetchedAt,
			CostKnown:           true,
			NeedsOpeningReview:  si == 0,
			YesterdayUnitValCNY: &yestUnit,
		})
	}

	return DemoDataset{
		Positions:          positions,
		SnapshotHistory:    snapshots,
		DailyProfitHistory: dailyProfits,
		RiskProfile:        DefaultBalancedRiskProfile(now),
	}
}
