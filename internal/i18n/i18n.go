package i18n

import (
	"fmt"

	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/shopspring/decimal"
)

// T returns the localized string matching the active language, adhering strictly to Portfolix v0.2.0 §6 terminology.
func T(lang domain.AppLanguage, zh, en string) string {
	if lang == domain.LangEN {
		return en
	}
	return zh
}

// AssetClassLabel returns the canonical display label for one of the 5 universal asset classes.
func AssetClassLabel(lang domain.AppLanguage, cls theme.AssetClass) string {
	if lang == domain.LangEN {
		switch cls {
		case theme.ClassStock:
			return "Stocks"
		case theme.ClassFund:
			return "Funds"
		case theme.ClassCrypto:
			return "Crypto"
		case theme.ClassCash:
			return "Cash"
		default:
			return "Other"
		}
	}
	switch cls {
	case theme.ClassStock:
		return "股票"
	case theme.ClassFund:
		return "基金"
	case theme.ClassCrypto:
		return "加密"
	case theme.ClassCash:
		return "现金"
	default:
		return "其他"
	}
}

// PaletteLabel returns the canonical 2-character Chinese or English theme name.
func PaletteLabel(lang domain.AppLanguage, id theme.PaletteID) string {
	m := theme.Meta(id)
	if lang == domain.LangEN {
		return m.ENName
	}
	return m.ZHName
}

// CategoryLabel returns the localized display name for an AssetCategory.
func CategoryLabel(lang domain.AppLanguage, cat domain.AssetCategory) string {
	return cat.Title(lang)
}

// AssetUnitMeta carries category-aware quantity unit & copywriting labels (§10.14 R6-N4).
// Stocks -> 股/股数, Mutual Funds -> 份/份额, Crypto -> 枚/数量, Cash -> 余额/金额.
type AssetUnitMeta struct {
	Unit            string // "股" | "份" | "枚" | ""
	Noun            string // "股数" | "份额" | "数量" | "余额"
	AddLabel        string // "持股股数" | "持有份额" | "持有数量" | "现金金额"
	IncLabel        string // "增持股数" | "增持份额" | "增持数量" | "存入金额"
	SellLabel       string // "卖出股数" | "卖出份额" | "卖出数量" | "转出金额"
	CurLabel        string // "当前股数" | "当前份额" | "当前数量" | "当前余额"
	ActLabel        string // "实际股数" | "实际份额" | "实际数量" | "实际余额"
	ObLabel         string // "期初股数" | "期初份额" | "期初数量" | "期初余额"
	UnitPriceSuffix string // "/ 股" | "/ 份" | "/ 枚" | ""
}

// GetAssetUnitMeta resolves the canonical category-aware unit & copywriting set (1:1 parity with Design Spec getAssetUnitMeta).
func GetAssetUnitMeta(lang domain.AppLanguage, cat domain.AssetCategory) AssetUnitMeta {
	if lang == domain.LangEN {
		switch cat {
		case domain.CategoryCash:
			return AssetUnitMeta{
				Unit: "", Noun: "Balance", AddLabel: "Cash Amount", IncLabel: "Deposit Amount",
				SellLabel: "Withdrawal Amount", CurLabel: "Current Balance", ActLabel: "Actual Balance", ObLabel: "Opening Balance",
			}
		case domain.CategoryCrypto:
			return AssetUnitMeta{
				Unit: "coins", Noun: "Quantity", AddLabel: "Quantity", IncLabel: "Add Quantity",
				SellLabel: "Sell Quantity", CurLabel: "Current Quantity", ActLabel: "Actual Quantity", ObLabel: "Opening Quantity",
				UnitPriceSuffix: "/ coin",
			}
		case domain.CategoryFund:
			return AssetUnitMeta{
				Unit: "units", Noun: "Units", AddLabel: "Units", IncLabel: "Add Units",
				SellLabel: "Sell Units", CurLabel: "Current Units", ActLabel: "Actual Units", ObLabel: "Opening Units",
				UnitPriceSuffix: "/ unit",
			}
		default:
			return AssetUnitMeta{
				Unit: "sh", Noun: "Shares", AddLabel: "Shares", IncLabel: "Add Shares",
				SellLabel: "Sell Shares", CurLabel: "Current Shares", ActLabel: "Actual Shares", ObLabel: "Opening Shares",
				UnitPriceSuffix: "/ sh",
			}
		}
	}
	switch cat {
	case domain.CategoryCash:
		return AssetUnitMeta{
			Unit: "", Noun: "余额", AddLabel: "现金金额", IncLabel: "存入金额",
			SellLabel: "转出金额", CurLabel: "当前余额", ActLabel: "实际余额", ObLabel: "期初余额",
		}
	case domain.CategoryCrypto:
		return AssetUnitMeta{
			Unit: "枚", Noun: "数量", AddLabel: "持有数量", IncLabel: "增持数量",
			SellLabel: "卖出数量", CurLabel: "当前数量", ActLabel: "实际数量", ObLabel: "期初数量",
			UnitPriceSuffix: "/ 枚",
		}
	case domain.CategoryFund:
		return AssetUnitMeta{
			Unit: "份", Noun: "份额", AddLabel: "持有份额", IncLabel: "增持份额",
			SellLabel: "卖出份额", CurLabel: "当前份额", ActLabel: "实际份额", ObLabel: "期初份额",
			UnitPriceSuffix: "/ 份",
		}
	default:
		return AssetUnitMeta{
			Unit: "股", Noun: "股数", AddLabel: "持股股数", IncLabel: "增持股数",
			SellLabel: "卖出股数", CurLabel: "当前股数", ActLabel: "实际股数", ObLabel: "期初股数",
			UnitPriceSuffix: "/ 股",
		}
	}
}

// FormatQuantityWithUnit formats a holding quantity with thousands separators and its category-aware unit (e.g. "90 股", "55,000 份", "0.11 枚", "¥150,000").
func FormatQuantityWithUnit(lang domain.AppLanguage, qty decimal.Decimal, cat domain.AssetCategory, cur domain.DisplayCurrency) string {
	if cat == domain.CategoryCash {
		return domain.FormatQuote(qty, cur, 2)
	}
	u := GetAssetUnitMeta(lang, cat)
	num := domain.FormatNumber(qty, -1)
	if u.Unit == "" {
		return num
	}
	return fmt.Sprintf("%s %s", num, u.Unit)
}
