package core

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/shopspring/decimal"
	"golang.org/x/text/width"
)

var asciiNumberRe = regexp.MustCompile(`^(?:[0-9]+|[0-9]{1,3}(?:,[0-9]{3})+)(?:\.[0-9]+)?$`)

var spokenDigits = map[rune]string{
	'零': "0", '〇': "0", '一': "1", '二': "2", '两': "2",
	'三': "3", '四': "4", '五': "5", '六': "6", '七': "7", '八': "8", '九': "9",
}

var spokenUnits = map[rune]int64{
	'十': 10, '百': 100, '千': 1_000, '万': 10_000, '亿': 100_000_000,
}

// NormalizeSpokenNumber normalizes unambiguous spoken Chinese or ASCII numeric strings into canonical decimal strings.
// Returns ("", false) when the speech input is ambiguous or invalid.
func NormalizeSpokenNumber(input string) (string, bool) {
	text := width.Narrow.String(strings.TrimSpace(input))
	text = strings.TrimRight(text, "。｡！？!?")
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > 80 {
		return "", false
	}

	allNumericASCII := true
	for _, r := range text {
		if !strings.ContainsRune("0123456789.,", r) {
			allNumericASCII = false
			break
		}
	}
	if allNumericASCII && asciiNumberRe.MatchString(text) {
		return checkNormalizedDecimal(strings.ReplaceAll(text, ",", ""))
	}

	parts := strings.Split(text, "点")
	if len(parts) > 2 || parts[0] == "" {
		return "", false
	}

	intRunes := []rune(parts[0])
	allDirectDigits := true
	for _, r := range intRunes {
		if _, ok := spokenDigits[r]; !ok {
			allDirectDigits = false
			break
		}
	}

	var intStr string
	if allDirectDigits {
		var sb strings.Builder
		for _, r := range intRunes {
			sb.WriteString(spokenDigits[r])
		}
		intStr = sb.String()
	} else {
		var total, section int64
		var digit *int64
		lastSmall := int64(10_000)
		lastLarge := int64(math.MaxInt64)
		hadZero := false

		for _, ch := range intRunes {
			if dStr, ok := spokenDigits[ch]; ok {
				num, _ := strconv.ParseInt(dStr, 10, 64)
				if num == 0 {
					if digit != nil {
						return "", false
					}
					hadZero = true
					continue
				}
				if digit != nil {
					return "", false
				}
				v := num
				digit = &v
			} else if unit, ok := spokenUnits[ch]; ok {
				if unit < 10_000 {
					if unit >= lastSmall {
						return "", false
					}
					if digit == nil && !(unit == 10 && section == 0) {
						return "", false
					}
					mul := int64(1)
					if digit != nil {
						mul = *digit
					}
					section += mul * unit
					lastSmall = unit
				} else {
					if unit >= lastLarge {
						return "", false
					}
					d := int64(0)
					if digit != nil {
						d = *digit
					}
					if section+d <= 0 {
						return "", false
					}
					total += (section + d) * unit
					section = 0
					lastLarge = unit
					lastSmall = 10_000
				}
				digit = nil
				hadZero = false
			} else {
				return "", false
			}
		}

		if digit != nil && lastSmall != 10 && !hadZero && lastSmall != 10_000 {
			return "", false
		}
		if digit != nil && lastLarge != math.MaxInt64 && lastSmall == 10_000 && !hadZero {
			return "", false
		}
		d := int64(0)
		if digit != nil {
			d = *digit
		}
		intStr = strconv.FormatInt(total+section+d, 10)
	}

	if len(parts) == 2 {
		if parts[1] == "" {
			return "", false
		}
		var sb strings.Builder
		sb.WriteString(intStr)
		sb.WriteByte('.')
		for _, r := range parts[1] {
			dStr, ok := spokenDigits[r]
			if !ok {
				return "", false
			}
			sb.WriteString(dStr)
		}
		return checkNormalizedDecimal(sb.String())
	}

	return checkNormalizedDecimal(intStr)
}

func checkNormalizedDecimal(value string) (string, bool) {
	digitCount := 0
	for _, r := range value {
		if r != '.' {
			digitCount++
		}
	}
	if digitCount > 28 {
		return "", false
	}
	d, err := decimal.NewFromString(value)
	if err != nil || d.IsNegative() {
		return "", false
	}
	return value, true
}
