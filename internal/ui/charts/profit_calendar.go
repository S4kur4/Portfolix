package charts

import (
	"fmt"
	"math"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
)

// ProfitCalendarState tracks hover day (1..31, or 0 when none).
type ProfitCalendarState struct {
	HoverDay int
}

// ProfitCalendar renders either the monthly daily-P&L bar chart (mode=="bar") or the full 5/6-week calendar grid (mode=="cal")
// inside the fixed-height Row 3 container (zero layout shift when toggling modes).
func ProfitCalendar(c *ui.Context, st *ProfitCalendarState, month analytics.CalendarMonthData, mode string, empty bool, t theme.Tokens) int {
	if st == nil {
		st = &ProfitCalendarState{}
	}
	box := ui.Box(c).Fill().Cursor(ui.CursorDefault)

	if mode == "cal" {
		// Full 5/6-week Gregorian calendar grid.
		totalSlots := month.StartWeekday + month.DaysInMonth
		rows := int(math.Ceil(float64(totalSlots) / 7.0))
		if rows < 5 {
			rows = 5
		}
		prevDay := st.HoverDay
		if !empty && box.Hovered() {
			if px, py, ok := box.PointerPosition(); ok {
				b := box.Bounds()
				headerH := float32(15)
				if py > headerH && b.W > 0 && b.H > headerH {
					col := int(math.Floor(float64(px / b.W * 7)))
					row := int(math.Floor(float64((py - headerH) / (b.H - headerH) * float32(rows))))
					day := row*7 + col - month.StartWeekday + 1
					if col >= 0 && col < 7 && day >= 1 && day <= month.DaysInMonth && month.Values[day-1] != nil {
						st.HoverDay = day
					} else {
						st.HoverDay = 0
					}
				} else {
					st.HoverDay = 0
				}
			}
		} else {
			st.HoverDay = 0
		}
		if st.HoverDay != prevDay {
			c.AnimationFrame()
		}

		box.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W < 40 || r.H < 40 {
				return
			}
			weekdays := [7]string{"日", "一", "二", "三", "四", "五", "六"}
			colW := r.W / 7.0
			headerH := float32(15)
			for i, w := range weekdays {
				sp := ui.Span{Text: w, Size: 9.5, Weight: 500, Color: t.Mute}
				tw, _ := p.MeasureText(0, sp)
				p.RichText(r.X+float32(i)*colW+(colW-tw)/2, r.Y, 0, sp)
			}

			cellH := (r.H - headerH) / float32(rows)
			gap := float32(2.5)
			for d := 1; d <= month.DaysInMonth; d++ {
				slot := month.StartWeekday + d - 1
				row := slot / 7
				col := slot % 7
				cr := ui.Rect{
					X: r.X + float32(col)*colW + gap/2,
					Y: r.Y + headerH + float32(row)*cellH + gap/2,
					W: max(4, colW-gap),
					H: max(4, cellH-gap),
				}
				bg := t.Surface2
				txtCol := t.Mute
				var valPtr = month.Values[d-1]
				if !empty && valPtr != nil {
					if valPtr.IsPositive() {
						bg = t.UpWash
						txtCol = t.Up
					} else if valPtr.IsNegative() {
						bg = t.DownWash
						txtCol = t.Down
					}
				}
				if d == month.TodayDay {
					bg = t.Accent
					txtCol = t.AccentInk
					p.Fill(cr, bg, 4)
				} else if d == st.HoverDay {
					// H-3: Soft neutral lift on hover instead of harsh 1px white stroke
					p.Fill(cr, bg, 4)
					p.Fill(cr, t.MenuHover, 4)
				} else {
					p.Fill(cr, bg, 4)
				}
				sp := ui.Span{Text: fmt.Sprintf("%d", d), Size: 9.5, Weight: 500, Color: txtCol, Features: "tnum"}
				tw, th := p.MeasureText(0, sp)
				// R4-2: MeasureText includes full CJK fallback line-box & descender below ASCII digits;
				// lift by optical cap-height offset (~0.13*th) so 1-31 sit dead-center inside every cell.
				optY := cr.Y + (cr.H-th)/2 - th*0.13
				p.RichText(cr.X+(cr.W-tw)/2, optY, 0, sp)
			}
		})
		return st.HoverDay
	}

	// Bar chart mode: positive bars grow up from midline, negative bars grow down.
	n := max(1, month.DaysInMonth)
	prevDay := st.HoverDay
	if !empty && box.Hovered() {
		if px, _, ok := box.PointerPosition(); ok {
			b := box.Bounds()
			if b.W > 0 {
				day := int(math.Floor(float64(px/b.W*float32(n)))) + 1
				if day >= 1 && day <= month.DaysInMonth && month.Values[day-1] != nil {
					st.HoverDay = day
				} else {
					st.HoverDay = 0
				}
			}
		}
	} else {
		st.HoverDay = 0
	}
	if st.HoverDay != prevDay {
		c.AnimationFrame()
	}

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W < 40 || r.H < 30 {
			return
		}
		midY := r.Y + r.H*0.52
		p.Line(r.X, midY, r.X+r.W, midY, 1, t.Hair)

		maxAbs := 1.0
		if !empty {
			for _, vp := range month.Values {
				if vp != nil {
					if av := math.Abs(vp.InexactFloat64()); av > maxAbs {
						maxAbs = av
					}
				}
			}
		}
		gap := float32(2.0)
		barW := max(2, (r.W-gap*float32(n-1))/float32(n))
		maxUpH := max(6, midY-r.Y-6)
		maxDnH := max(6, r.Y+r.H-midY-6)

		for i := 0; i < month.DaysInMonth; i++ {
			bx := r.X + float32(i)*(barW+gap)
			if empty || month.Values[i] == nil || month.Values[i].IsZero() {
				p.Fill(ui.Rect{X: bx, Y: midY - 1, W: barW, H: 2}, t.Hair, 1)
				continue
			}
			v := month.Values[i].InexactFloat64()
			ratio := float32(math.Abs(v) / maxAbs)
			// H-3: Keep true directional Up/Down color on hover; gently dim non-hovered bars instead of dyeing hovered bar white.
			barAlpha := float32(1.0)
			if st.HoverDay > 0 && st.HoverDay != i+1 {
				barAlpha = 0.38
			}
			if v > 0 {
				bh := max(3, ratio*maxUpH)
				col := ui.RGBA(t.Up.R, t.Up.G, t.Up.B, barAlpha)
				p.Fill(ui.Rect{X: bx, Y: midY - bh, W: barW, H: bh}, col, 2)
			} else {
				bh := max(3, ratio*maxDnH)
				col := ui.RGBA(t.Down.R, t.Down.G, t.Down.B, barAlpha)
				p.Fill(ui.Rect{X: bx, Y: midY, W: barW, H: bh}, col, 2)
			}
		}
	})
	return st.HoverDay
}
