package core

import (
	"math"
	"sort"

	"github.com/shopspring/decimal"
)

// TradeAccountRef is the minimal account reference embedded in persisted trade JSON.
type TradeAccountRef struct {
	ID string `json:"id"`
}

// ArchivedPriceSnapshot represents an archived asset daily price inside a trade payload.
type ArchivedPriceSnapshot struct {
	AssetID        string `json:"assetID"`
	Date           string `json:"date"`
	Quantity       string `json:"quantity"`
	MarketValueCNY string `json:"marketValueCNY"`
}

// RecordedTradeProfit is the minimal trade representation shared by the App and MCP for daily P&L adjustments.
type RecordedTradeProfit struct {
	Asset          TradeAccountRef         `json:"asset"`
	Cash           *TradeAccountRef        `json:"cash,omitempty"`
	Side           string                  `json:"side"`
	TradeDate      string                  `json:"tradeDate"`
	Quantity       string                  `json:"quantity"`
	ExecutionPrice string                  `json:"executionPrice"`
	Fees           string                  `json:"fees"`
	CashAmount     string                  `json:"cashAmount"`
	RateFromCNY    string                  `json:"rateFromCNY"`
	ReversedAt     *string                 `json:"reversedAt,omitempty"`
	PriceHistory   []ArchivedPriceSnapshot `json:"priceHistory,omitempty"`
}

// TradeProfitAdjustments computes per-day per-asset CNY P&L adjustments matching Swift's RecordedTradeProfit.adjustments.
func TradeProfitAdjustments(trades []RecordedTradeProfit, unitValues map[string]map[string]decimal.Decimal, throughEnd string) map[string]map[string]decimal.Decimal {
	result := make(map[string]map[string]decimal.Decimal)
	uv := make(map[string]map[string]decimal.Decimal, len(unitValues))
	for assetID, byDay := range unitValues {
		cp := make(map[string]decimal.Decimal, len(byDay))
		for d, v := range byDay {
			cp[d] = v
		}
		uv[assetID] = cp
	}

	// Restore archived prices for fully sold assets to anchor same-day trades.
	for _, tr := range trades {
		if tr.ReversedAt != nil {
			continue
		}
		for _, snap := range tr.PriceHistory {
			if snap.Date > throughEnd {
				continue
			}
			if _, exists := uv[snap.AssetID][snap.Date]; exists {
				continue
			}
			qty, err1 := decimal.NewFromString(snap.Quantity)
			val, err2 := decimal.NewFromString(snap.MarketValueCNY)
			if err1 != nil || err2 != nil || !qty.IsPositive() || val.IsNegative() {
				continue
			}
			if uv[snap.AssetID] == nil {
				uv[snap.AssetID] = make(map[string]decimal.Decimal)
			}
			uv[snap.AssetID][snap.Date] = val.Div(qty)
		}
	}

	sortedDays := make(map[string][]string, len(uv))
	for assetID, byDay := range uv {
		days := make([]string, 0, len(byDay))
		for d := range byDay {
			days = append(days, d)
		}
		sort.Strings(days)
		sortedDays[assetID] = days
	}

	lastDayBefore := func(assetID, day string) (string, bool) {
		days := sortedDays[assetID]
		idx := sort.SearchStrings(days, day)
		if idx == 0 {
			return "", false
		}
		return days[idx-1], true
	}

	addAdj := func(day, assetID string, delta decimal.Decimal) {
		if result[day] == nil {
			result[day] = make(map[string]decimal.Decimal)
		}
		result[day][assetID] = result[day][assetID].Add(delta)
	}

	for _, tr := range trades {
		if tr.ReversedAt != nil || tr.TradeDate > throughEnd {
			continue
		}
		if tr.Side != "add" && tr.Side != "buy" && tr.Side != "sell" && tr.Side != "withdraw" {
			continue
		}
		qty, err1 := decimal.NewFromString(tr.Quantity)
		price, err2 := decimal.NewFromString(tr.ExecutionPrice)
		fees, err3 := decimal.NewFromString(tr.Fees)
		amount, err4 := decimal.NewFromString(tr.CashAmount)
		rate, err5 := decimal.NewFromString(tr.RateFromCNY)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil {
			continue
		}
		if !qty.IsPositive() || price.IsNegative() || fees.IsNegative() || amount.IsNegative() || !rate.IsPositive() {
			continue
		}

		isBuy := tr.Side != "sell" && tr.Side != "withdraw"
		var baseline *decimal.Decimal
		if prevDay, ok := lastDayBefore(tr.Asset.ID, tr.TradeDate); ok {
			v := uv[tr.Asset.ID][prevDay]
			baseline = &v
		} else if closing, ok := uv[tr.Asset.ID][tr.TradeDate]; ok {
			v := closing
			baseline = &v
		}

		change := decimal.Zero
		if baseline != nil {
			signedQty := qty
			if !isBuy {
				signedQty = qty.Neg()
			}
			change = signedQty.Mul(baseline.Sub(price.Div(rate)))
		}
		if f, _ := change.Float64(); math.Abs(f) < 1e-18 {
			change = decimal.Zero
		}
		addAdj(tr.TradeDate, tr.Asset.ID, change.Sub(fees.Div(rate)))

		if tr.Cash != nil {
			if priorDay, ok := lastDayBefore(tr.Cash.ID, tr.TradeDate); ok {
				prior := uv[tr.Cash.ID][priorDay]
				signedAmt := amount
				if isBuy {
					signedAmt = amount.Neg()
				}
				invRate := decimal.NewFromInt(1).Div(rate)
				addAdj(tr.TradeDate, tr.Cash.ID, signedAmt.Mul(prior.Sub(invRate)))
			}
		}
	}

	return result
}

// RecordedReconciliation is the minimal read-only balance checkpoint shared by the App and MCP.
type RecordedReconciliation struct {
	Asset                       TradeAccountRef `json:"asset"`
	Quantity                    string          `json:"quantity"`
	TotalCost                   string          `json:"totalCost"`
	CostKnown                   bool            `json:"costKnown"`
	EffectiveAt                 string          `json:"effectiveAt"`
	EffectiveDay                string          `json:"effectiveDay"`
	ProfitAdjustmentCNY         *string         `json:"profitAdjustmentCNY,omitempty"`
	ReversedAt                  *string         `json:"reversedAt,omitempty"`
	ReversalDay                 *string         `json:"reversalDay,omitempty"`
	ReversalProfitAdjustmentCNY *string         `json:"reversalProfitAdjustmentCNY,omitempty"`
	Sequence                    int             `json:"sequence"`
}

// ReconciliationAdjustments aggregates daily CNY P&L adjustments from reconciliations and their reversals.
func ReconciliationAdjustments(records []RecordedReconciliation) map[string]map[string]decimal.Decimal {
	result := make(map[string]map[string]decimal.Decimal)
	add := func(day, assetID string, amt decimal.Decimal) {
		if result[day] == nil {
			result[day] = make(map[string]decimal.Decimal)
		}
		result[day][assetID] = result[day][assetID].Add(amt)
	}
	for _, r := range records {
		if r.ProfitAdjustmentCNY != nil {
			if amt, err := decimal.NewFromString(*r.ProfitAdjustmentCNY); err == nil {
				add(r.EffectiveDay, r.Asset.ID, amt)
			}
		}
		if r.ReversalDay != nil && r.ReversalProfitAdjustmentCNY != nil {
			if amt, err := decimal.NewFromString(*r.ReversalProfitAdjustmentCNY); err == nil {
				add(*r.ReversalDay, r.Asset.ID, amt)
			}
		}
	}
	return result
}

// ReconciliationCostKnown evaluates whether cost basis is known for an asset, a set of assets, or the full portfolio through a given YYYY-MM-DD day.
func ReconciliationCostKnown(records []RecordedReconciliation, assetID string, assetIDs map[string]bool, throughDay string) bool {
	if len(records) == 0 {
		return true
	}
	if throughDay == "" {
		throughDay = "9999-12-31"
	}

	var relevant []RecordedReconciliation
	switch {
	case assetID != "":
		for _, r := range records {
			if r.Asset.ID == assetID {
				relevant = append(relevant, r)
			}
		}
		if len(relevant) == 0 {
			return true
		}
	case len(assetIDs) > 0:
		for _, r := range records {
			if assetIDs[r.Asset.ID] {
				relevant = append(relevant, r)
			}
		}
		if len(relevant) == 0 {
			return true
		}
	default:
		relevant = records
	}

	type costEvent struct {
		timestamp string
		sequence  int
		assetID   string
		known     bool
	}
	events := make([]costEvent, 0, len(relevant)*2)
	for _, r := range relevant {
		if r.EffectiveDay <= throughDay {
			events = append(events, costEvent{r.EffectiveAt, r.Sequence, r.Asset.ID, r.CostKnown})
		}
		if r.ReversedAt != nil && r.ReversalDay != nil && *r.ReversalDay <= throughDay {
			bestSeq := math.MinInt
			beforeKnown := true
			for _, prior := range relevant {
				if prior.Asset.ID != r.Asset.ID || prior.Sequence >= r.Sequence {
					continue
				}
				if prior.ReversedAt != nil && *prior.ReversedAt <= r.EffectiveAt {
					continue
				}
				if prior.Sequence > bestSeq {
					bestSeq = prior.Sequence
					beforeKnown = prior.CostKnown
				}
			}
			events = append(events, costEvent{*r.ReversedAt, r.Sequence, r.Asset.ID, beforeKnown})
		}
	}
	if len(events) == 0 {
		return true
	}

	sort.Slice(events, func(i, j int) bool {
		if events[i].timestamp == events[j].timestamp {
			return events[i].sequence < events[j].sequence
		}
		return events[i].timestamp < events[j].timestamp
	})

	states := make(map[string]bool)
	for _, ev := range events {
		states[ev.assetID] = ev.known
	}
	if assetID != "" {
		if v, ok := states[assetID]; ok {
			return v
		}
		return true
	}
	for _, v := range states {
		if !v {
			return false
		}
	}
	return true
}

// ReconciliationIncompleteDays returns YYYY-MM-DD dates whose reconciliation adjustments lack a baseline.
func ReconciliationIncompleteDays(records []RecordedReconciliation) map[string]bool {
	days := make(map[string]bool)
	for _, r := range records {
		if r.ProfitAdjustmentCNY == nil {
			days[r.EffectiveDay] = true
		}
		if r.ReversalDay != nil && r.ReversalProfitAdjustmentCNY == nil {
			days[*r.ReversalDay] = true
		}
	}
	return days
}
