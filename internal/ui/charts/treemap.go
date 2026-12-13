package charts

import (
	"fmt"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
)

// TreemapState stores interactive hover state for the Investment Cloud Treemap.
type TreemapState struct {
	HoverID string
}

// InvestmentCloudTreemap renders the dual-mode Squarified Treemap ("today" P&L or "dist" investment domain distribution).
// Every tile carries a 2.5px left accent stripe and renders both name + metric even on compact right-side tiles.
func InvestmentCloudTreemap(
	c *ui.Context,
	st *TreemapState,
	items []analytics.TreemapInput,
	mode string, // "today" | "dist"
	empty bool,
	t theme.Tokens,
) (hovered *analytics.TreemapInput, clicked *analytics.TreemapInput) {
	var box ui.Element
	if empty || len(items) == 0 {
		box = ui.Box(c.Key("treemap-" + mode)).Fill().Background(ui.Transparent).Cursor(ui.CursorDefault)
	} else {
		box = ui.ButtonBase(c.Key("treemap-" + mode)).Fill().Background(ui.Transparent).Cursor(ui.CursorPointer)
	}

	if empty || len(items) == 0 {
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, t.Surface2, 8)
			sp := ui.Span{Text: "暂无云图分布数据", Size: 11.5, Weight: 500, Color: t.Mute}
			tw, th := p.MeasureText(0, sp)
			p.RichText(r.X+(r.W-tw)/2, r.Y+(r.H-th)/2, 0, sp)
		})
		return nil, nil
	}

	b := box.Bounds()
	var rects []analytics.TreemapRect
	if b.W > 10 && b.H > 10 {
		rects = analytics.SquarifyLayout(items, 0, 0, b.W, b.H)
	}

	prevHover := st.HoverID
	st.HoverID = ""
	isClicked := box.Clicked()
	if (box.Hovered() || isClicked) && len(rects) > 0 {
		if px, py, ok := box.PointerPosition(); ok {
			lx, ly := px, py
			for i := range rects {
				rc := rects[i]
				if lx >= rc.X && lx <= rc.X+rc.W && ly >= rc.Y && ly <= rc.Y+rc.H {
					st.HoverID = rc.Item.ID
					cp := rc.Item
					hovered = &cp
					if isClicked {
						clicked = &cp
					}
					break
				}
			}
		} else if isClicked && prevHover != "" {
			for i := range rects {
				if rects[i].Item.ID == prevHover {
					cp := rects[i].Item
					clicked = &cp
					break
				}
			}
		}
	}
	if st.HoverID != prevHover {
		c.AnimationFrame()
	}

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W < 20 || r.H < 20 {
			return
		}
		drawRects := analytics.SquarifyLayout(items, r.X, r.Y, r.W, r.H)
		gap := float32(3.5)
		for _, rc := range drawRects {
			tile := ui.Rect{
				X: rc.X + gap/2,
				Y: rc.Y + gap/2,
				W: max(4, rc.W-gap),
				H: max(4, rc.H-gap),
			}
			var bg, fg, subCol ui.Color
			if mode == "dist" {
				cc := t.Classes[rc.Item.Class]
				bg = cc.Wash
				fg = cc.OnWash
				subCol = cc.Main
			} else {
				if rc.Item.TodayPct > 0 {
					bg = t.UpWash
					fg = t.Ink
					subCol = t.Up
				} else if rc.Item.TodayPct < 0 {
					bg = t.DownWash
					fg = t.Ink
					subCol = t.Down
				} else {
					bg = t.Surface2
					fg = t.Ink
					subCol = t.Mute
				}
			}

			// H-1: Smoothly dim non-hovered tiles to 0.48 opacity when hovering one tile; NO harsh white border.
			dimmed := st.HoverID != "" && st.HoverID != rc.Item.ID
			// R4-3: Clip to 6px rounded rect and overlay inner bg shifted +2.5px so left accent stripe
			// curves naturally into the top/bottom rounded corners (matching CSS rounded-[6px] + border-left: 2.5px).
			p.Clip(tile, 6, func() {
				p.Fill(tile, subCol, 6)
				p.Fill(ui.Rect{X: tile.X + 2.5, Y: tile.Y, W: tile.W, H: tile.H}, bg, 5)
			})

			var subTxt string
			if mode == "dist" {
				subTxt = fmt.Sprintf("%.1f%%", rc.Item.SharePct)
			} else if rc.Item.TodayPct > 0 {
				subTxt = fmt.Sprintf("+%.2f%%", rc.Item.TodayPct)
			} else if rc.Item.TodayPct < 0 {
				subTxt = fmt.Sprintf("%.2f%%", rc.Item.TodayPct)
			} else {
				subTxt = "0.00%"
			}

			// Always render Asset/Domain Name + Value cleanly inside tile bounds (never drop name on right-side tiles)
			if tile.W >= 32 && tile.H >= 24 {
				nameSize := float32(11)
				subSize := float32(10.5)
				if tile.W < 64 {
					nameSize = 9.5
					subSize = 9.5
					if mode == "today" {
						if rc.Item.TodayPct > 0 {
							subTxt = fmt.Sprintf("+%.1f%%", rc.Item.TodayPct)
						} else if rc.Item.TodayPct < 0 {
							subTxt = fmt.Sprintf("%.1f%%", rc.Item.TodayPct)
						}
					}
				}
				// P3-2: Reserve 7px left + 6px right padding and gracefully truncate narrow tile titles with "…" instead of hard clipping.
				availW := tile.W - 13
				if availW > 4 {
					titleTxt := EllipsizeWithMeasure(rc.Item.Name, availW, func(s string) float32 {
						tw, _ := p.MeasureText(0, ui.Span{Text: s, Size: nameSize, Weight: 500})
						return tw
					})
					clipRect := ui.Rect{X: tile.X + 4, Y: tile.Y + 2, W: max(4, tile.W-10), H: max(4, tile.H-4)}
					p.Clip(clipRect, 3, func() {
						p.RichText(tile.X+7, tile.Y+5, 0, ui.Span{Text: titleTxt, Size: nameSize, Weight: 500, Color: fg})
						if tile.H >= 36 {
							p.RichText(tile.X+7, tile.Y+tile.H-subSize-7, 0, ui.Span{Text: subTxt, Size: subSize, Weight: 600, Color: subCol, Features: "tnum"})
						}
					})
				}
			}
			if dimmed {
				// Blend 52% toward canvas so non-hovered tile cleanly drops to ~0.48 visual opacity
				p.Fill(tile, ui.RGBA(t.Canvas.R, t.Canvas.G, t.Canvas.B, 0.52), 6)
			}
		}
	})

	return hovered, clicked
}

// EllipsizeWithMeasure trims text cleanly by runes and appends "…" when measured width exceeds maxW (P3-2).
func EllipsizeWithMeasure(text string, maxW float32, measure func(string) float32) string {
	if text == "" || maxW <= 0 || measure(text) <= maxW {
		return text
	}
	runes := []rune(text)
	for n := len(runes) - 1; n >= 1; n-- {
		cand := string(runes[:n]) + "…"
		if measure(cand) <= maxW {
			return cand
		}
	}
	return "…"
}
