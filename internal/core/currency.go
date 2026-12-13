package core

import (
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
)

var (
	rateHKD  = decimal.RequireFromString("1.153431425")
	rateUSD  = decimal.RequireFromString("0.147215543")
	rateUSDT = decimal.RequireFromString("0.147289188")
	rateCNY  = decimal.NewFromInt(1)

	usPrefixDigitsRe = regexp.MustCompile(`^\d+\.`)
)

// RateFromCNY returns the fixed currency conversion factor from CNY shared across the app, MCP, and background updater.
func RateFromCNY(currencyCode string) decimal.Decimal {
	switch strings.ToUpper(strings.TrimSpace(currencyCode)) {
	case "HKD":
		return rateHKD
	case "USD":
		return rateUSD
	case "USDT":
		return rateUSDT
	default:
		return rateCNY
	}
}

// NormalizeUSSymbol normalizes US equity symbols while preserving share-class suffixes such as BRK.B.
func NormalizeUSSymbol(value string) string {
	symbol := strings.ToUpper(strings.TrimSpace(value))
	symbol = usPrefixDigitsRe.ReplaceAllString(symbol, "")
	if strings.HasPrefix(symbol, "US.") && len(symbol) > 3 {
		symbol = symbol[3:]
	}
	if strings.HasSuffix(symbol, ".US") && len(symbol) > 3 {
		symbol = symbol[:len(symbol)-3]
	}
	return symbol
}
