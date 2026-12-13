package components

import (
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	odoDuration = 280 * time.Millisecond
	odoStagger  = 12 * time.Millisecond
	odoMaxSteps = 4 // max 5-digit rapid slot strip (indices 0..4)
)

type odoState struct {
	from   string
	target string
	start  time.Time
	active bool
}

var (
	odoMu    sync.Mutex
	odoStore = map[string]*odoState{}
)

// odoEase evaluates cubic-bezier(0.22, 1, 0.36, 1) matching Design Spec §7.
func odoEase(x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	t := x
	for i := 0; i < 6; i++ {
		u := 1 - t
		bx := 3*u*u*t*0.22 + 3*u*t*t*0.36 + t*t*t
		dbx := 3*u*u*0.22 + 6*u*t*(0.36-0.22) + 3*t*t*(1-0.36)
		if math.Abs(dbx) < 1e-6 {
			break
		}
		t -= (bx - x) / dbx
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
	}
	u := 1 - t
	return 3*u*u*t*1.0 + 3*u*t*t*1.0 + t*t*t
}

func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

// extractPlaceDigits splits a formatted financial string into:
// - intDigits: ASCII digits before the decimal point (aligned right-to-left by place value)
// - fracDigits: ASCII digits after the decimal point (aligned left-to-right)
// - numVal: signed numeric value for natural roll direction.
func extractPlaceDigits(s string) (intDigits []int, fracDigits []int, numVal float64) {
	var clean strings.Builder
	inFrac := false
	for _, r := range s {
		if r == '-' && clean.Len() == 0 {
			clean.WriteRune(r)
			continue
		}
		if r == '.' && !inFrac {
			inFrac = true
			clean.WriteRune(r)
			continue
		}
		if isASCIIDigit(r) {
			d := int(r - '0')
			if inFrac {
				fracDigits = append(fracDigits, d)
			} else {
				intDigits = append(intDigits, d)
			}
			clean.WriteRune(r)
		}
	}
	if v, err := strconv.ParseFloat(clean.String(), 64); err == nil {
		numVal = v
	}
	return intDigits, fracDigits, numVal
}

type odoSlotPlan struct {
	isDigit bool
	changed bool
	startD  int
	targetD int
	rollUp  bool
	steps   int
	order   int // stagger index among CHANGED digits only
}

// IsChanged reports whether this character slot rolls during the transition.
func (p odoSlotPlan) IsChanged() bool { return p.changed }

// BuildOdometerPlan computes the place-value-aligned diff-only roll plan for fromStr -> targetStr.
// Exported for unit testing (§10.8: unchanged digits stay strictly static).
func BuildOdometerPlan(fromStr, targetStr string) (plans []odoSlotPlan, changedCount int) {
	fromInt, fromFrac, fromNum := extractPlaceDigits(fromStr)
	toInt, _, toNum := extractPlaceDigits(targetStr)

	runes := []rune(targetStr)
	plans = make([]odoSlotPlan, len(runes))

	globalUp := toNum >= fromNum
	inFrac := false
	intPos := 0
	fracPos := 0

	for i, r := range runes {
		if r == '.' {
			inFrac = true
			continue
		}
		if !isASCIIDigit(r) {
			continue
		}
		targetD := int(r - '0')
		hasPrev := false
		startD := 0

		if !inFrac {
			// Integer digits align right-to-left by place value (ones, tens, hundreds...)
			placeFromRight := len(toInt) - 1 - intPos
			fromIdx := len(fromInt) - 1 - placeFromRight
			if fromIdx >= 0 && fromIdx < len(fromInt) {
				hasPrev = true
				startD = fromInt[fromIdx]
			}
			intPos++
		} else {
			// Fractional digits align left-to-right from decimal point (tenths, hundredths...)
			if fracPos < len(fromFrac) {
				hasPrev = true
				startD = fromFrac[fracPos]
			}
			fracPos++
		}

		if hasPrev && startD == targetD {
			plans[i] = odoSlotPlan{isDigit: true, changed: false, startD: startD, targetD: targetD}
			continue
		}

		rollUp := globalUp
		if hasPrev && fromNum == toNum {
			rollUp = targetD > startD
		}

		steps := odoMaxSteps
		if hasPrev {
			var dist int
			if rollUp {
				dist = (targetD - startD + 10) % 10
			} else {
				dist = (startD - targetD + 10) % 10
			}
			if dist > 0 && dist <= odoMaxSteps {
				steps = dist
			}
		} else {
			// New leading digit rolls in cleanly from 4 slots away
			if rollUp {
				startD = (targetD - odoMaxSteps + 10) % 10
			} else {
				startD = (targetD + odoMaxSteps) % 10
			}
		}

		plans[i] = odoSlotPlan{
			isDigit: true,
			changed: true,
			startD:  startD,
			targetD: targetD,
			rollUp:  rollUp,
			steps:   steps,
			order:   changedCount,
		}
		changedCount++
	}
	return plans, changedCount
}

// OdometerText renders a tabular-nums financial readout with a zero-jitter, place-value-aligned
// diff-only vertical digit slot-roller animation (280ms cubic-bezier(0.22, 1, 0.36, 1), 12ms stagger).
// Unchanged digits remain 100% static (e.g. ¥0.00 -> $0.00 rolls 0 digits; +$2,364.09 -> +$2,384.09 rolls only 6->8).
func OdometerText(c *ui.Context, key, text string, size float32, weight int, letterSpacing float32, col ui.Color, reduced bool) {
	now := c.Now()

	odoMu.Lock()
	st, ok := odoStore[key]
	if !ok {
		st = &odoState{from: text, target: text}
		odoStore[key] = st
	}
	if reduced {
		st.from = text
		st.target = text
		st.active = false
	} else if st.target != text {
		st.from = st.target
		st.target = text
		st.start = now
		st.active = true
	}

	active := st.active
	fromStr := st.from
	startAt := st.start
	odoMu.Unlock()

	if !active || reduced || fromStr == "" || text == "—" {
		tEl := ui.Text(c, text).FontSize(size).FontWeight(weight).FontFeatures("tnum").TextColor(col).SingleLine()
		if letterSpacing != 0 {
			tEl.LetterSpacing(letterSpacing)
		}
		return
	}

	plans, changedCount := BuildOdometerPlan(fromStr, text)
	totalDur := odoDuration + time.Duration(max(0, changedCount-1))*odoStagger
	elapsed := now.Sub(startAt)
	if changedCount == 0 || elapsed >= totalDur {
		odoMu.Lock()
		if s2, exists := odoStore[key]; exists && s2.target == text {
			s2.active = false
			s2.from = text
		}
		odoMu.Unlock()
		tEl := ui.Text(c, text).FontSize(size).FontWeight(weight).FontFeatures("tnum").TextColor(col).SingleLine()
		if letterSpacing != 0 {
			tEl.LetterSpacing(letterSpacing)
		}
		return
	}

	targetRunes := []rune(text)
	c.AnimationFrame()

	// Invisible ghost text guarantees zero horizontal or vertical layout jump when entering/exiting animation.
	box := ui.Box(c.Key("odo-" + key)).Clip()
	box.Children(func() {
		ghost := ui.Text(c, text).FontSize(size).FontWeight(weight).FontFeatures("tnum").TextColor(col).Opacity(0).SingleLine()
		if letterSpacing != 0 {
			ghost.LetterSpacing(letterSpacing)
		}
	})

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		widths := make([]float32, len(targetRunes))
		var glyphH float32
		for i, ch := range targetRunes {
			cw, chH := p.MeasureText(0, ui.Span{Text: string(ch), Size: size, Weight: weight, Features: "tnum"})
			widths[i] = cw
			if chH > glyphH {
				glyphH = chH
			}
		}
		baseY := r.Y + (r.H-glyphH)/2
		stepH := max(r.H, glyphH) * 1.18

		p.Clip(r, 0, func() {
			x := r.X
			for i, ch := range targetRunes {
				cw := widths[i]
				pl := plans[i]
				if !pl.isDigit || !pl.changed {
					// Static character or unchanged digit column: absolutely zero movement
					p.RichText(x, baseY, 0, ui.Span{Text: string(ch), Size: size, Weight: weight, Color: col, Features: "tnum"})
					x += cw + letterSpacing
					continue
				}

				colElapsed := elapsed - time.Duration(pl.order)*odoStagger
				if colElapsed <= 0 {
					p.RichText(x, baseY, 0, ui.Span{Text: string(rune('0' + pl.startD)), Size: size, Weight: weight, Color: col, Features: "tnum"})
				} else if colElapsed >= odoDuration {
					p.RichText(x, baseY, 0, ui.Span{Text: string(ch), Size: size, Weight: weight, Color: col, Features: "tnum"})
				} else {
					prog := odoEase(float64(colElapsed) / float64(odoDuration))
					slotPos := prog * float64(pl.steps)
					lo := int(math.Floor(slotPos))
					if lo >= pl.steps {
						lo = pl.steps - 1
					}
					frac := float32(slotPos - float64(lo))

					digitAt := func(step int) rune {
						if step <= 0 {
							return rune('0' + pl.startD)
						}
						if step >= pl.steps {
							return rune('0' + pl.targetD)
						}
						var d int
						if pl.rollUp {
							d = (pl.targetD - (pl.steps - step) + 10) % 10
						} else {
							d = (pl.targetD + (pl.steps - step)) % 10
						}
						return rune('0' + d)
					}

					chA := digitAt(lo)
					chB := digitAt(lo + 1)
					var yA, yB float32
					if pl.rollUp {
						yA = baseY - frac*stepH
						yB = baseY + (1-frac)*stepH
					} else {
						yA = baseY + frac*stepH
						yB = baseY - (1-frac)*stepH
					}
					p.RichText(x, yA, 0, ui.Span{Text: string(chA), Size: size, Weight: weight, Color: col, Features: "tnum"})
					p.RichText(x, yB, 0, ui.Span{Text: string(chB), Size: size, Weight: weight, Color: col, Features: "tnum"})
				}

				x += cw + letterSpacing
			}
		})
	})
}
