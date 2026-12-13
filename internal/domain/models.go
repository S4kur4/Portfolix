package domain

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/shopspring/decimal"
)

// AppLanguage represents the UI & AI display language.
type AppLanguage string

const (
	LangZH AppLanguage = "中文"
	LangEN AppLanguage = "English"
)

// AppearanceMode represents light / dark / system appearance preference.
type AppearanceMode string

const (
	AppearanceSystem AppearanceMode = "跟随系统"
	AppearanceLight  AppearanceMode = "浅色"
	AppearanceDark   AppearanceMode = "深色"
)

// DisplayCurrency represents one of the 4 supported portfolio currencies.
type DisplayCurrency string

const (
	CurrencyCNY  DisplayCurrency = "CNY"
	CurrencyHKD  DisplayCurrency = "HKD"
	CurrencyUSD  DisplayCurrency = "USD"
	CurrencyUSDT DisplayCurrency = "USDT"
)

var AllCurrencies = []DisplayCurrency{CurrencyCNY, CurrencyHKD, CurrencyUSD, CurrencyUSDT}

func (c DisplayCurrency) Symbol() string {
	switch c {
	case CurrencyHKD:
		return "HK$"
	case CurrencyUSD:
		return "$"
	case CurrencyUSDT:
		return "₮"
	default:
		return "¥"
	}
}

func (c DisplayCurrency) RateFromCNY() decimal.Decimal {
	return core.RateFromCNY(string(c))
}

// AssetCategory preserves v0.1.15 SQLite raw values (notably "数字货币" for Crypto) while mapping display labels per v0.2.0 spec.
type AssetCategory string

const (
	CategoryCNStock AssetCategory = "A 股"
	CategoryBStock  AssetCategory = "B 股"
	CategoryHKStock AssetCategory = "港股"
	CategoryUSStock AssetCategory = "美股"
	CategoryFund    AssetCategory = "公募基金"
	CategoryCrypto  AssetCategory = "数字货币" // Raw SQLite value; displayed as "加密资产" / "Crypto"
	CategoryCash    AssetCategory = "现金"
)

var AllCategories = []AssetCategory{
	CategoryUSStock,
	CategoryCNStock,
	CategoryBStock,
	CategoryHKStock,
	CategoryFund,
	CategoryCrypto,
	CategoryCash,
}

func (c AssetCategory) Title(lang AppLanguage) string {
	if lang == LangEN {
		switch c {
		case CategoryCNStock:
			return "A-Share"
		case CategoryBStock:
			return "B-Share"
		case CategoryHKStock:
			return "HK Stock"
		case CategoryUSStock:
			return "US Stock"
		case CategoryFund:
			return "Mutual Fund"
		case CategoryCrypto:
			return "Crypto"
		case CategoryCash:
			return "Cash"
		default:
			return string(c)
		}
	}
	if c == CategoryCrypto {
		return "加密资产"
	}
	return string(c)
}

func (c AssetCategory) AssetClass() theme.AssetClass {
	switch c {
	case CategoryCNStock, CategoryBStock, CategoryHKStock, CategoryUSStock:
		return theme.ClassStock
	case CategoryFund:
		return theme.ClassFund
	case CategoryCrypto:
		return theme.ClassCrypto
	case CategoryCash:
		return theme.ClassCash
	default:
		return theme.ClassOther
	}
}

func (c AssetCategory) IsHighVolatility() bool {
	switch c {
	case CategoryCNStock, CategoryBStock, CategoryHKStock, CategoryUSStock, CategoryCrypto:
		return true
	default:
		return false
	}
}

func (c AssetCategory) DefaultCurrency() DisplayCurrency {
	switch c {
	case CategoryHKStock:
		return CurrencyHKD
	case CategoryUSStock:
		return CurrencyUSD
	case CategoryCrypto:
		return CurrencyUSDT
	default:
		return CurrencyCNY
	}
}

// Freshness preserves v0.1.15 SQLite raw values ("已更新", "已过期", "手工价格").
type Freshness string

const (
	FreshnessUpdated Freshness = "已更新"
	FreshnessStale   Freshness = "已过期"
	FreshnessManual  Freshness = "手工价格" // Displayed as "手动估值" / "Manual"
)

func (f Freshness) Title(lang AppLanguage) string {
	if lang == LangEN {
		switch f {
		case FreshnessUpdated:
			return "Live"
		case FreshnessStale:
			return "Stale"
		case FreshnessManual:
			return "Manual"
		default:
			return string(f)
		}
	}
	switch f {
	case FreshnessUpdated:
		return "自动行情"
	case FreshnessStale:
		return "行情待更新"
	case FreshnessManual:
		return "手动估值"
	default:
		return string(f)
	}
}

// Position is the active holding entity in Portfolix.
type Position struct {
	ID                   string
	Name                 string
	Symbol               string
	Category             AssetCategory
	QuoteCurrency        DisplayCurrency
	Quantity             decimal.Decimal
	TotalCost            decimal.Decimal
	AverageCost          decimal.Decimal
	LatestPrice          decimal.Decimal
	Source               string
	QuoteTime            string
	FetchedAt            time.Time
	Freshness            Freshness
	WeeklyTrend          []float64
	CreatedAt            time.Time
	UpdatedAt            time.Time
	CostKnown            bool
	NeedsOpeningReview   bool
	YesterdayUnitValCNY  *decimal.Decimal // Optional prior-day baseline for Today's P&L
	TodayAdjustmentCNY   decimal.Decimal  // Same-day trade/reconciliation adjustment
}

// MarketValueQuote returns quantity * latestPrice in the asset's quote currency.
func (p Position) MarketValueQuote() decimal.Decimal {
	return p.Quantity.Mul(p.LatestPrice)
}

// InvestmentTheme classifies a position into a human-friendly investment domain for the Investment Cloud distribution view.
func (p Position) InvestmentTheme(lang AppLanguage) string {
	sym := strings.ToUpper(p.Symbol)
	name := strings.ToLower(p.Name)
	en := lang == LangEN
	switch {
	case p.Category == CategoryCash:
		if en {
			return "Cash Reserve"
		}
		return "现金储备"
	case p.Category == CategoryCrypto:
		if en {
			return "Crypto Assets"
		}
		return "加密资产"
	case strings.Contains(name, "短债") || strings.Contains(name, "bond") || strings.Contains(name, "债"):
		if en {
			return "Short-Term Bonds"
		}
		return "短债固收"
	case strings.Contains(name, "300") || strings.Contains(name, "etf") || p.Category == CategoryFund:
		if en {
			return "Broad Equity ETF"
		}
		return "A 股宽基"
	case p.Category == CategoryUSStock:
		if sym == "AAPL" || sym == "NVDA" || sym == "MSFT" || sym == "GOOG" || sym == "META" || sym == "AMZN" || sym == "TSLA" {
			if en {
				return "US Tech"
			}
			return "美股科技"
		}
		if en {
			return "US Equities"
		}
		return "美股权益"
	case p.Category == CategoryHKStock:
		if strings.Contains(sym, "00700") || strings.Contains(name, "腾讯") || strings.Contains(name, "tencent") || strings.Contains(name, "阿里") || strings.Contains(name, "美团") {
			if en {
				return "HK Internet"
			}
			return "港股互联网"
		}
		if en {
			return "HK Equities"
		}
		return "港股权益"
	case p.Category == CategoryCNStock || p.Category == CategoryBStock:
		if strings.Contains(name, "银行") || strings.Contains(name, "bank") || strings.Contains(name, "保险") {
			if en {
				return "CN Financials"
			}
			return "A 股金融"
		}
		if en {
			return "CN Equities"
		}
		return "A 股权益"
	default:
		return p.Category.Title(lang)
	}
}

// MarketValueCNY returns the holding's current market value converted to CNY.
func (p Position) MarketValueCNY() decimal.Decimal {
	rate := p.QuoteCurrency.RateFromCNY()
	if rate.IsZero() {
		return decimal.Zero
	}
	return p.MarketValueQuote().Div(rate)
}

// TotalCostCNY returns the holding's cost basis converted to CNY.
func (p Position) TotalCostCNY() decimal.Decimal {
	rate := p.QuoteCurrency.RateFromCNY()
	if rate.IsZero() {
		return decimal.Zero
	}
	return p.TotalCost.Div(rate)
}

// ProfitCNY returns unrealized P&L in CNY.
func (p Position) ProfitCNY() decimal.Decimal {
	if !p.CostKnown || p.Category == CategoryCash {
		return decimal.Zero
	}
	return p.MarketValueCNY().Sub(p.TotalCostCNY())
}

// ProfitRate returns unrealized return percentage (e.g. 9.40 for +9.40%).
func (p Position) ProfitRate() decimal.Decimal {
	if !p.CostKnown || p.Category == CategoryCash {
		return decimal.Zero
	}
	costCNY := p.TotalCostCNY()
	if !costCNY.IsPositive() {
		return decimal.Zero
	}
	return p.ProfitCNY().Div(costCNY).Mul(decimal.NewFromInt(100))
}

// TodayProfitCNY computes the holding's daily CNY P&L using prior-day unit value baseline + same-day trade/reconciliation adjustments.
func (p Position) TodayProfitCNY() decimal.Decimal {
	if p.Category == CategoryCash {
		return p.TodayAdjustmentCNY
	}
	if p.YesterdayUnitValCNY == nil {
		return p.TodayAdjustmentCNY
	}
	rate := p.QuoteCurrency.RateFromCNY()
	if rate.IsZero() {
		return p.TodayAdjustmentCNY
	}
	curUnitCNY := p.LatestPrice.Div(rate)
	return p.Quantity.Mul(curUnitCNY.Sub(*p.YesterdayUnitValCNY)).Add(p.TodayAdjustmentCNY)
}

// TodayProfitRate returns today's percentage change.
func (p Position) TodayProfitRate() decimal.Decimal {
	if p.Category == CategoryCash || p.YesterdayUnitValCNY == nil || !p.YesterdayUnitValCNY.IsPositive() {
		return decimal.Zero
	}
	prevVal := p.Quantity.Mul(*p.YesterdayUnitValCNY)
	if !prevVal.IsPositive() {
		return decimal.Zero
	}
	return p.TodayProfitCNY().Div(prevVal).Mul(decimal.NewFromInt(100))
}

// PortfolioSnapshot represents a persisted daily portfolio valuation snapshot.
type PortfolioSnapshot struct {
	Date           string // YYYY-MM-DD
	TotalValueCNY  decimal.Decimal
	TotalCostCNY   decimal.Decimal
	TotalProfitCNY decimal.Decimal
	ProfitRate     decimal.Decimal
	UpdatedAt      string
	CostKnown      bool
}

// DailyProfitPoint represents a single day's realized/mark-to-market daily CNY P&L.
type DailyProfitPoint struct {
	Date       string // YYYY-MM-DD
	ProfitCNY  decimal.Decimal
	Incomplete bool
}

// AssetPriceSnapshot represents a persisted daily per-asset snapshot row.
type AssetPriceSnapshot struct {
	AssetID        string `json:"assetID"`
	Date           string `json:"date"`
	Name           string `json:"name"`
	Symbol         string `json:"symbol"`
	Category       string `json:"category"`
	QuoteCurrency  string `json:"quoteCurrency"`
	Quantity       string `json:"quantity"`
	AverageCost    string `json:"averageCost"`
	LatestPrice    string `json:"latestPrice"`
	MarketValueCNY string `json:"marketValueCNY"`
	Source         string `json:"source"`
	QuoteTime      string `json:"quoteTime"`
	Freshness      string `json:"freshness"`
	UpdatedAt      string `json:"updatedAt"`
	CostKnown      *bool  `json:"costKnown,omitempty"`
}

// HoldingSnapshot mirrors PortfolixDataPackage.Holding JSON schema exactly (used in ZIP backups and persisted trade/closure/reconciliation payloads).
type HoldingSnapshot struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Symbol         string    `json:"symbol"`
	Category       string    `json:"category"`
	QuoteCurrency  string    `json:"quoteCurrency"`
	Quantity       string    `json:"quantity"`
	TotalCost      string    `json:"totalCost"`
	AverageCost    string    `json:"averageCost"`
	LatestPrice    string    `json:"latestPrice"`
	MarketValueCNY string    `json:"marketValueCNY"`
	ProfitRate     string    `json:"profitRate"`
	Source         string    `json:"source"`
	QuoteTime      string    `json:"quoteTime"`
	FetchedAt      string    `json:"fetchedAt"`
	Freshness      string    `json:"freshness"`
	WeeklyTrend    []float64 `json:"weeklyTrend"`
	CreatedAt      string    `json:"createdAt"`
	UpdatedAt      string    `json:"updatedAt"`
	CostKnown      *bool     `json:"costKnown,omitempty"`
}

func HoldingSnapshotFromPosition(p Position, now time.Time) HoldingSnapshot {
	ts := now.UTC().Format(time.RFC3339)
	created := p.CreatedAt.UTC().Format(time.RFC3339)
	if p.CreatedAt.IsZero() {
		created = ts
	}
	updated := p.UpdatedAt.UTC().Format(time.RFC3339)
	if p.UpdatedAt.IsZero() {
		updated = ts
	}
	fetched := p.FetchedAt.UTC().Format(time.RFC3339)
	if p.FetchedAt.IsZero() {
		fetched = ts
	}
	ck := p.CostKnown
	trend := p.WeeklyTrend
	if trend == nil {
		trend = []float64{}
	}
	return HoldingSnapshot{
		ID:             p.ID,
		Name:           p.Name,
		Symbol:         p.Symbol,
		Category:       string(p.Category),
		QuoteCurrency:  string(p.QuoteCurrency),
		Quantity:       p.Quantity.String(),
		TotalCost:      p.TotalCost.String(),
		AverageCost:    p.AverageCost.String(),
		LatestPrice:    p.LatestPrice.String(),
		MarketValueCNY: p.MarketValueCNY().String(),
		ProfitRate:     p.ProfitRate().String(),
		Source:         p.Source,
		QuoteTime:      p.QuoteTime,
		FetchedAt:      fetched,
		Freshness:      string(p.Freshness),
		WeeklyTrend:    trend,
		CreatedAt:      created,
		UpdatedAt:      updated,
		CostKnown:      &ck,
	}
}

// TradeSide mirrors PositionTradeSide ("add", "buy", "sell", "withdraw").
type TradeSide string

const (
	TradeSideAdd      TradeSide = "add"
	TradeSideBuy      TradeSide = "buy"
	TradeSideSell     TradeSide = "sell"
	TradeSideWithdraw TradeSide = "withdraw"
)

// TradeRecord mirrors PositionTradeRecord JSON schema 1:1.
type TradeRecord struct {
	ID             string               `json:"id"`
	Sequence       int                  `json:"sequence"`
	Side           TradeSide            `json:"side"`
	Asset          HoldingSnapshot      `json:"asset"`
	Cash           *HoldingSnapshot     `json:"cash,omitempty"`
	TradeDate      string               `json:"tradeDate"`
	Quantity       string               `json:"quantity"`
	ExecutionPrice string               `json:"executionPrice"`
	Fees           string               `json:"fees"`
	CashAmount     string               `json:"cashAmount"`
	AllocatedCost  string               `json:"allocatedCost"`
	RateFromCNY    string               `json:"rateFromCNY"`
	RecordedAt     string               `json:"recordedAt"`
	ReversedAt     *string              `json:"reversedAt,omitempty"`
	PriceHistory   []AssetPriceSnapshot `json:"priceHistory"`
	EffectiveAt    *string              `json:"effectiveAt,omitempty"`
}

func (r TradeRecord) IsReversed() bool { return r.ReversedAt != nil && *r.ReversedAt != "" }

func (r TradeRecord) RealizedProfitCNY() *decimal.Decimal {
	if r.Side != TradeSideSell {
		return nil
	}
	if r.Asset.CostKnown != nil && !*r.Asset.CostKnown {
		return nil
	}
	amt, err1 := decimal.NewFromString(r.CashAmount)
	cost, err2 := decimal.NewFromString(r.AllocatedCost)
	rate, err3 := decimal.NewFromString(r.RateFromCNY)
	if err1 != nil || err2 != nil || err3 != nil || !rate.IsPositive() {
		return nil
	}
	v := amt.Sub(cost).Div(rate)
	return &v
}

// ClosureHistoryAdjustment mirrors PositionClosureHistoryAdjustment JSON schema 1:1.
type ClosureHistoryAdjustment struct {
	Date                      string `json:"date"`
	ValueDeltaCNY             string `json:"valueDeltaCNY"`
	CostDeltaCNY              string `json:"costDeltaCNY"`
	CashUnitValueCNY          string `json:"cashUnitValueCNY"`
	CreatedCashSnapshot       bool   `json:"createdCashSnapshot"`
	AdjustedPortfolioSnapshot bool   `json:"adjustedPortfolioSnapshot"`
}

// ClosureRecord mirrors PositionClosureRecord JSON schema 1:1.
type ClosureRecord struct {
	ID                  string                     `json:"id"`
	Holding             HoldingSnapshot            `json:"holding"`
	TradeDate           string                     `json:"tradeDate"`
	ExecutionPrice      string                     `json:"executionPrice"`
	Fees                string                     `json:"fees"`
	NetProceeds         string                     `json:"netProceeds"`
	RateFromCNY         string                     `json:"rateFromCNY"`
	CashPositionID      *string                    `json:"cashPositionID,omitempty"`
	CashName            string                     `json:"cashName"`
	CreatedCashPosition bool                       `json:"createdCashPosition"`
	DailyProfitCNY      *string                    `json:"dailyProfitCNY,omitempty"`
	OriginalSnapshots   []AssetPriceSnapshot       `json:"originalSnapshots"`
	HistoryAdjustments  []ClosureHistoryAdjustment `json:"historyAdjustments"`
	RecordedAt          string                     `json:"recordedAt"`
	ReversedAt          *string                    `json:"reversedAt,omitempty"`
}

func (r ClosureRecord) IsReversed() bool { return r.ReversedAt != nil && *r.ReversedAt != "" }

func (r ClosureRecord) RealizedProfitCNY() decimal.Decimal {
	net, _ := decimal.NewFromString(r.NetProceeds)
	cost, _ := decimal.NewFromString(r.Holding.TotalCost)
	rate, err := decimal.NewFromString(r.RateFromCNY)
	if err != nil || !rate.IsPositive() {
		rate = decimal.NewFromInt(1)
	}
	return net.Sub(cost).Div(rate)
}

// OpeningBalanceRecord mirrors PositionOpeningBalanceRecord JSON schema 1:1.
type OpeningBalanceRecord struct {
	ID             string          `json:"id"`
	Holding        HoldingSnapshot `json:"holding"`
	Quantity       *string         `json:"quantity,omitempty"`
	TotalCost      *string         `json:"totalCost,omitempty"`
	RequiresReview bool            `json:"requiresReview"`
	RecordedAt     string          `json:"recordedAt"`
	ReversedAt     *string         `json:"reversedAt,omitempty"`
}

func (r OpeningBalanceRecord) IsReversed() bool { return r.ReversedAt != nil && *r.ReversedAt != "" }

// ReconciliationRecord mirrors PositionReconciliationRecord JSON schema 1:1.
type ReconciliationRecord struct {
	ID                          string          `json:"id"`
	Sequence                    int             `json:"sequence"`
	Asset                       HoldingSnapshot `json:"asset"`
	Quantity                    string          `json:"quantity"`
	TotalCost                   string          `json:"totalCost"`
	CostKnown                   bool            `json:"costKnown"`
	EffectiveAt                 string          `json:"effectiveAt"`
	EffectiveDay                string          `json:"effectiveDay"`
	QuoteUnitCNY                string          `json:"quoteUnitCNY"`
	BaselineUnitCNY             *string         `json:"baselineUnitCNY,omitempty"`
	ProfitAdjustmentCNY         *string         `json:"profitAdjustmentCNY,omitempty"`
	Reason                      string          `json:"reason"`
	Note                        string          `json:"note"`
	ReversedAt                  *string         `json:"reversedAt,omitempty"`
	ReversalDay                 *string         `json:"reversalDay,omitempty"`
	ReversalProfitAdjustmentCNY *string         `json:"reversalProfitAdjustmentCNY,omitempty"`
}

func (r ReconciliationRecord) IsReversed() bool { return r.ReversedAt != nil && *r.ReversedAt != "" }

// Decimal & formatting helpers.

var decimalInputRe = regexp.MustCompile(`^[+-]?[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$`)

// ParseDecimal parses user or stored decimal text safely, rejecting NaN, infinity, or >1e28 magnitude.
func ParseDecimal(text string) (decimal.Decimal, bool) {
	v := strings.TrimSpace(text)
	v = strings.ReplaceAll(v, ",", "")
	v = strings.ReplaceAll(v, "，", "")
	if v == "" || len(v) > 80 || !decimalInputRe.MatchString(v) {
		return decimal.Zero, false
	}
	d, err := decimal.NewFromString(v)
	if err != nil {
		return decimal.Zero, false
	}
	if f, _ := d.Float64(); math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > 1e28 {
		return decimal.Zero, false
	}
	return d, true
}

// RoundCurrency applies banker's rounding (8 decimals for USDT, 2 decimals for fiat).
func RoundCurrency(value decimal.Decimal, currency DisplayCurrency) decimal.Decimal {
	places := int32(2)
	if currency == CurrencyUSDT {
		places = 8
	}
	return value.RoundBank(places)
}

// FormatCNY formats a CNY amount converted into target DisplayCurrency.
func FormatCNY(cny decimal.Decimal, currency DisplayCurrency, signed bool, decimals int, compact bool) string {
	v := cny.Mul(currency.RateFromCNY())
	f, _ := v.Float64()
	eps := 0.5 * math.Pow(10, -float64(max(0, decimals)))
	if math.Abs(f) < eps {
		f = 0
	}
	abs := math.Abs(f)
	sign := ""
	if signed {
		if f > 0 {
			sign = "+"
		} else if f < 0 {
			sign = "-"
		}
	} else if f < 0 {
		sign = "-"
	}
	sym := currency.Symbol()
	if compact && abs >= 1000 {
		return fmt.Sprintf("%s%s%sK", sign, sym, formatWithCommas(abs/1000.0, 1))
	}
	return fmt.Sprintf("%s%s%s", sign, sym, formatWithCommas(abs, decimals))
}

// FormatQuote formats an amount already in the given quote currency.
func FormatQuote(val decimal.Decimal, currency DisplayCurrency, decimals int) string {
	f, _ := val.Float64()
	sign := ""
	if f < 0 {
		sign = "-"
	}
	return fmt.Sprintf("%s%s%s", sign, currency.Symbol(), formatWithCommas(math.Abs(f), decimals))
}

// FormatNumber formats a plain number with thousands separators and trimmed trailing zeros if decimals < 0.
func FormatNumber(val decimal.Decimal, decimals int) string {
	f, _ := val.Float64()
	sign := ""
	if f < 0 {
		sign = "-"
	}
	abs := math.Abs(f)
	if decimals < 0 {
		if abs == math.Trunc(abs) {
			return sign + formatWithCommas(abs, 0)
		}
		s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.6f", abs), "0"), ".")
		parts := strings.Split(s, ".")
		intVal, _ := decimal.NewFromString(parts[0])
		if len(parts) == 2 {
			return sign + addCommasInt(intVal.String()) + "." + parts[1]
		}
		return sign + addCommasInt(intVal.String())
	}
	return sign + formatWithCommas(abs, decimals)
}

// FormatPercent formats a percentage value (e.g. +7.28% or -1.34%).
func FormatPercent(pct decimal.Decimal, signed bool, decimals int) string {
	f, _ := pct.Float64()
	eps := 0.5 * math.Pow(10, -float64(max(0, decimals)))
	if math.Abs(f) < eps {
		f = 0
	}
	sign := ""
	if signed {
		if f > 0 {
			sign = "+"
		} else if f < 0 {
			sign = "-"
		}
	} else if f < 0 {
		sign = "-"
	}
	return fmt.Sprintf("%s%.*f%%", sign, decimals, math.Abs(f))
}

func formatWithCommas(abs float64, decimals int) string {
	s := fmt.Sprintf("%.*f", decimals, abs)
	parts := strings.Split(s, ".")
	intPart := addCommasInt(parts[0])
	if len(parts) == 2 {
		return intPart + "." + parts[1]
	}
	return intPart
}

func addCommasInt(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}
	var sb strings.Builder
	rem := n % 3
	if rem > 0 {
		sb.WriteString(s[:rem])
		if n > rem {
			sb.WriteByte(',')
		}
	}
	for i := rem; i < n; i += 3 {
		if i > rem {
			sb.WriteByte(',')
		}
		sb.WriteString(s[i : i+3])
	}
	return sb.String()
}
