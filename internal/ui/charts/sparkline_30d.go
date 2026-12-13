package charts

import (
	"math"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
)

// Sparkline30DState tracks hover index across frames for the 30-day bar sparkline.
type Sparkline30DState struct {
	HoverIndex int // -1 when not hovering
}

// Sparkline30D renders strictly 30 vertical rounded bars anchored to real calendar dates.
// Returns the currently hovered bar index (0..29) or -1.
func Sparkline30D(c *ui.Context, st *Sparkline30DState, pts []analytics.Trend30DayPoint, empty bool, t theme.Tokens) int {
	if st == nil {
		st = &Sparkline30DState{HoverIndex: -1}
	}
	box := ui.Box(c).FillWidth().Height(24).Cursor(ui.CursorDefault)
	prevHover := st.HoverIndex
	if !empty && len(pts) == 30 && box.Hovered() {
		if px, _, ok := box.PointerPosition(); ok {
			b := box.Bounds()
			if b.W > 0 {
				idx := int(math.Floor(float64(px / b.W * 30)))
				if idx < 0 {
					idx = 0
				} else if idx > 29 {
					idx = 29
				}
				st.HoverIndex = idx
			}
		}
	} else {
		st.HoverIndex = -1
	}
	if st.HoverIndex != prevHover {
		c.AnimationFrame()
	}

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		const count = 30
		gap := float32(2.0)
		barW := max(2, (r.W-gap*float32(count-1))/float32(count))

		// Color the latest (rightmost) bar according to the actual 30-day direction (last vs first recorded day),
		// never unconditionally green/red when the portfolio has declined.
		lastBarCol := ui.RGBA(t.Ink2.R, t.Ink2.G, t.Ink2.B, 0.85)
		if !empty {
			firstIdx, lastIdx := -1, -1
			for i := 0; i < len(pts) && i < count; i++ {
				if pts[i].HasData {
					if firstIdx == -1 {
						firstIdx = i
					}
					lastIdx = i
				}
			}
			if firstIdx >= 0 && lastIdx > firstIdx {
				if pts[lastIdx].ValueCNY.GreaterThan(pts[firstIdx].ValueCNY) {
					lastBarCol = ui.RGBA(t.Up.R, t.Up.G, t.Up.B, 0.95)
				} else if pts[lastIdx].ValueCNY.LessThan(pts[firstIdx].ValueCNY) {
					lastBarCol = ui.RGBA(t.Down.R, t.Down.G, t.Down.B, 0.95)
				}
			}
		}

		for i := 0; i < count; i++ {
			bx := r.X + float32(i)*(barW+gap)
			if empty || i >= len(pts) || !pts[i].HasData {
				h := float32(3)
				p.Fill(ui.Rect{X: bx, Y: r.Y + r.H - h, W: barW, H: h}, t.Hair, 1.5)
				continue
			}
			h := max(3, (pts[i].HeightPct/100.0)*r.H)
			alpha := float32(0.30 + 0.45*(float32(i)/float32(count-1)))
			col := ui.RGBA(t.Ink2.R, t.Ink2.G, t.Ink2.B, alpha)
			if i == count-1 {
				col = lastBarCol
			}
			if st.HoverIndex == i {
				col = t.Accent
			}
			p.Fill(ui.Rect{X: bx, Y: r.Y + r.H - h, W: barW, H: h}, col, 1.5)
		}
	})
	return st.HoverIndex
}
