package domain

import (
	"math"
	"time"
)

// RiskProfileTier preserves v0.1.15 SQLite raw values while mapping display labels.
type RiskProfileTier string

const (
	RiskTierConservative RiskProfileTier = "保守稳健"
	RiskTierBalanced     RiskProfileTier = "稳健平衡"
	RiskTierGrowth       RiskProfileTier = "积极成长"
)

var AllRiskTiers = []RiskProfileTier{RiskTierConservative, RiskTierBalanced, RiskTierGrowth}

func (r RiskProfileTier) ShortTitle(lang AppLanguage) string {
	if lang == LangEN {
		switch r {
		case RiskTierConservative:
			return "Conservative"
		case RiskTierGrowth:
			return "Growth"
		default:
			return "Balanced"
		}
	}
	switch r {
	case RiskTierConservative:
		return "保守型"
	case RiskTierGrowth:
		return "进取型"
	default:
		return "平衡型"
	}
}

// FullTitle maps the stored SQLite tier enum to §6 standard display names (保守型 / 平衡型 / 进取型) while preserving backward compatibility.
func (r RiskProfileTier) FullTitle(lang AppLanguage) string {
	return r.ShortTitle(lang)
}

type RiskGuardrailPreset struct {
	MaxDrawdownLimit     float64
	PositionLimit        float64
	RiskAssetLimit       float64
	CryptoLimit          float64
	ForeignCurrencyLimit float64
	LiquidityMinimum     float64
}

func (r RiskProfileTier) RecommendedGuardrails() RiskGuardrailPreset {
	switch r {
	case RiskTierConservative:
		return RiskGuardrailPreset{
			MaxDrawdownLimit:     10,
			PositionLimit:        20,
			RiskAssetLimit:       35,
			CryptoLimit:          5,
			ForeignCurrencyLimit: 30,
			LiquidityMinimum:     20,
		}
	case RiskTierGrowth:
		return RiskGuardrailPreset{
			MaxDrawdownLimit:     30,
			PositionLimit:        40,
			RiskAssetLimit:       90,
			CryptoLimit:          25,
			ForeignCurrencyLimit: 70,
			LiquidityMinimum:     5,
		}
	default:
		return RiskGuardrailPreset{
			MaxDrawdownLimit:     20,
			PositionLimit:        30,
			RiskAssetLimit:       65,
			CryptoLimit:          15,
			ForeignCurrencyLimit: 50,
			LiquidityMinimum:     10,
		}
	}
}

var (
	RiskGoals       = []string{"稳健保本", "平衡增值", "长期复利", "现金流优先"}
	RiskHorizons    = []string{"< 1 年", "1-3 年", "3-5 年", "> 5 年"}
	RiskExperiences = []string{"初次接触", "1-3 年", "3-5 年", "> 5 年"}
	RiskCadences    = []int{3, 6, 12}
)

// RiskProfile holds the user's persisted risk profile and 6 quantitative guardrails.
type RiskProfile struct {
	Configured           bool
	Version              int
	Tier                 RiskProfileTier
	InvestmentGoal       string
	InvestmentHorizon    string
	InvestmentExperience string
	ReviewCadenceMonths  int
	MaxDrawdownLimit     float64
	PositionLimit        float64
	RiskAssetLimit       float64
	CryptoLimit          float64
	ForeignCurrencyLimit float64
	LiquidityMinimum     float64
	UpdatedAt            time.Time
}

func DefaultBalancedRiskProfile(now time.Time) RiskProfile {
	return RiskProfile{
		Configured:           true,
		Version:              1,
		Tier:                 RiskTierBalanced,
		InvestmentGoal:       "平衡增值",
		InvestmentHorizon:    "3-5 年",
		InvestmentExperience: "3-5 年",
		ReviewCadenceMonths:  6,
		MaxDrawdownLimit:     15,
		PositionLimit:        35,
		RiskAssetLimit:       65,
		CryptoLimit:          15,
		ForeignCurrencyLimit: 45,
		LiquidityMinimum:     10,
		UpdatedAt:            now,
	}
}

func (p RiskProfile) NextReviewDate() time.Time {
	months := p.ReviewCadenceMonths
	if months <= 0 {
		months = 6
	}
	base := p.UpdatedAt
	if base.IsZero() {
		base = time.Now()
	}
	return base.AddDate(0, months, 0)
}

type GuardrailSeverity string

const (
	SeverityNoData      GuardrailSeverity = "noData"
	SeverityNormal      GuardrailSeverity = "normal"
	SeverityApproaching GuardrailSeverity = "approaching"
	SeverityBreached    GuardrailSeverity = "breached"
)

// EvaluateGuardrail matches Swift RiskGuardrailSeverity.evaluate exactly.
func EvaluateGuardrail(actual *float64, limit float64, isMinimum bool) GuardrailSeverity {
	if actual == nil || math.IsNaN(*actual) || math.IsInf(*actual, 0) || math.IsNaN(limit) {
		return SeverityNoData
	}
	v := *actual
	if isMinimum {
		if v < limit {
			return SeverityBreached
		}
		if limit > 0 && v <= limit*1.20 {
			return SeverityApproaching
		}
		return SeverityNormal
	}
	if v > limit {
		return SeverityBreached
	}
	if limit > 0 && v >= limit*0.80 {
		return SeverityApproaching
	}
	return SeverityNormal
}

// GuardrailStatus represents one evaluated quantitative guardrail row.
type GuardrailStatus struct {
	ID        string
	NameZH    string
	NameEN    string
	SubZH     string
	SubEN     string
	Actual    *float64
	Limit     float64
	Min       float64
	Max       float64
	IsMinimum bool // true for liquidityMinimum (≥), false for upper limits (≤)
	Severity  GuardrailSeverity
}

// EvaluateAllGuardrails computes all 6 quantitative guardrails for the current portfolio.
func EvaluateAllGuardrails(positions []Position, profile RiskProfile, maxDrawdownPct *float64) []GuardrailStatus {
	var totalCNY float64
	for _, p := range positions {
		v, _ := p.MarketValueCNY().Float64()
		totalCNY += v
	}

	var singleActual, highVolActual, cryptoActual, fxActual, cashActual *float64
	topNonCashName := "不含现金"
	topNonCashNameEN := "Excl. cash"

	if totalCNY > 0 {
		var maxNonCash, highVolSum, cryptoSum, fxSum, cashSum float64
		for _, p := range positions {
			v, _ := p.MarketValueCNY().Float64()
			if p.Category != CategoryCash && v > maxNonCash {
				maxNonCash = v
				topNonCashName = p.Name + "（不含现金）"
				topNonCashNameEN = p.Name + " (excl. cash)"
			}
			if p.Category.IsHighVolatility() {
				highVolSum += v
			}
			if p.Category == CategoryCrypto {
				cryptoSum += v
			}
			if p.QuoteCurrency != CurrencyCNY {
				fxSum += v
			}
			if p.Category == CategoryCash {
				cashSum += v
			}
		}
		s := (maxNonCash / totalCNY) * 100
		hv := (highVolSum / totalCNY) * 100
		cr := (cryptoSum / totalCNY) * 100
		fx := (fxSum / totalCNY) * 100
		ca := (cashSum / totalCNY) * 100
		singleActual, highVolActual, cryptoActual, fxActual, cashActual = &s, &hv, &cr, &fx, &ca
	}

	var ddActual *float64
	if maxDrawdownPct != nil {
		v := math.Abs(*maxDrawdownPct)
		ddActual = &v
	}

	return []GuardrailStatus{
		{
			ID: "single", NameZH: "单一资产集中度", NameEN: "Single-Asset Concentration",
			SubZH: topNonCashName, SubEN: topNonCashNameEN,
			Actual: singleActual, Limit: profile.PositionLimit, Min: 10, Max: 60, IsMinimum: false,
			Severity: EvaluateGuardrail(singleActual, profile.PositionLimit, false),
		},
		{
			ID: "highvol", NameZH: "股票与加密总上限", NameEN: "Equities & Crypto Cap",
			SubZH: "股票 + 加密资产", SubEN: "Stocks + Crypto",
			Actual: highVolActual, Limit: profile.RiskAssetLimit, Min: 20, Max: 95, IsMinimum: false,
			Severity: EvaluateGuardrail(highVolActual, profile.RiskAssetLimit, false),
		},
		{
			ID: "crypto", NameZH: "加密资产上限", NameEN: "Crypto Cap",
			SubZH: "加密资产占比", SubEN: "Crypto allocation",
			Actual: cryptoActual, Limit: profile.CryptoLimit, Min: 0, Max: 40, IsMinimum: false,
			Severity: EvaluateGuardrail(cryptoActual, profile.CryptoLimit, false),
		},
		{
			ID: "fx", NameZH: "外币资产占比", NameEN: "Foreign Currency Exposure",
			SubZH: "非 CNY 本位币资产", SubEN: "Non-CNY holdings",
			Actual: fxActual, Limit: profile.ForeignCurrencyLimit, Min: 10, Max: 80, IsMinimum: false,
			Severity: EvaluateGuardrail(fxActual, profile.ForeignCurrencyLimit, false),
		},
		{
			ID: "cash", NameZH: "最低现金占比", NameEN: "Minimum Cash Reserve",
			SubZH: "现金类储备下限", SubEN: "Cash reserve floor",
			Actual: cashActual, Limit: profile.LiquidityMinimum, Min: 0, Max: 40, IsMinimum: true,
			Severity: EvaluateGuardrail(cashActual, profile.LiquidityMinimum, true),
		},
		{
			ID: "drawdown", NameZH: "阶段性最大回撤", NameEN: "Max Historical Drawdown",
			SubZH: "历史峰值真实回落", SubEN: "Peak-to-trough drawdown",
			Actual: ddActual, Limit: profile.MaxDrawdownLimit, Min: 5, Max: 40, IsMinimum: false,
			Severity: EvaluateGuardrail(ddActual, profile.MaxDrawdownLimit, false),
		},
	}
}

// PortfolioRiskHealth aggregates the overall tab status dot color ("bad", "warn", "good", "mute").
func PortfolioRiskHealth(guardrails []GuardrailStatus, profile RiskProfile, dirty bool, emptyLedger bool, now time.Time) string {
	if emptyLedger {
		return "mute"
	}
	hasWarn := dirty || (!profile.UpdatedAt.IsZero() && now.After(profile.NextReviewDate()))
	for _, g := range guardrails {
		if g.Severity == SeverityBreached {
			return "bad"
		}
		if g.Severity == SeverityApproaching {
			hasWarn = true
		}
	}
	if hasWarn {
		return "warn"
	}
	return "good"
}
