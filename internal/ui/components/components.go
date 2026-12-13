package components

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
)

// Shared cubic-bezier continuous motion matching Portfolix v0.2.0 §7.
var StandardEase = ui.CubicBezier(0.32, 0.72, 0, 1)

// MotionAnim returns a 200ms continuous animation, or instant when reduced motion is enabled.
func MotionAnim(reduced bool) ui.Animation {
	if reduced {
		return ui.Animation{Duration: 0, Ease: ui.Linear}
	}
	return ui.Animation{Duration: 200 * time.Millisecond, Ease: StandardEase}
}

// Crisp 14–16px SVG vector paths used across Portfolix v0.2.0.
var (
	IconSettings   = ui.MustParsePath("M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.6.85 1 1.51 1H21a2 2 0 0 1 0 4h-.09c-.66 0-1.25.4-1.51 1z")
	IconSearch     = ui.MustParsePath("M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z M21 21l-4.35-4.35")
	IconCheck      = ui.MustParsePath("M20 6L9 17l-5-5")
	IconChevD      = ui.MustParsePath("M6 9l6 6 6-6")
	IconChevL      = ui.MustParsePath("M15 18l-6-6 6-6")
	IconChevR      = ui.MustParsePath("M9 18l6-6-6-6")
	IconRefresh    = ui.MustParsePath("M21 12a9 9 0 1 1-2.64-6.36 M21 3v6h-6")
	IconLock       = ui.MustParsePath("M7 11V7a5 5 0 0 1 10 0v4 M5 11h14a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z")
	IconMic        = ui.MustParsePath("M12 1a3 3 0 0 0-3 3v8a3 3 0 0 0 6 0V4a3 3 0 0 0-3-3z M19 10v2a7 7 0 0 1-14 0v-2 M12 19v4 M8 23h8")
	IconEye        = ui.MustParsePath("M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z")
	IconEyeOff     = ui.MustParsePath("M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94 M1 1l22 22")
	IconWarn       = ui.MustParsePath("M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z M12 9v4 M12 17h.01")
	IconExtLink    = ui.MustParsePath("M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6 M15 3h6v6 M10 14L21 3")
	IconDisplay    = ui.MustParsePath("M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z M12 3v18")
	IconQuotes     = ui.MustParsePath("M22 7l-8.5 8.5-5-5L2 17 M16 7h6v6")
	IconAI         = ui.MustParsePath("M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9L12 3z")
	IconMCP        = ui.MustParsePath("M4 17l6-6-6-6 M12 19h8")
	IconData       = ui.MustParsePath("M4 5c0 1.66 3.58 3 8 3s8-1.34 8-3-3.58-3-8-3-8 1.34-8 3z M4 5v14c0 1.66 3.58 3 8 3s8-1.34 8-3V5 M4 12c0 1.66 3.58 3 8 3s8-1.34 8-3")
	IconAbout      = ui.MustParsePath("M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z M12 16v-4 M12 8.5h.01")
	IconRegenerate  = ui.MustParsePath("M3 12a9 9 0 1 0 3-6.7L3 8 M3 3v5h5")
	IconCalendar    = ui.MustParsePath("M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z M16 2v4 M8 2v4 M3 10h18")
	IconPlus        = ui.MustParsePath("M12 5v14 M5 12h14")
	IconArrowOut    = ui.MustParsePath("M7 17L17 7 M8 7h9v9")
	IconSliders     = ui.MustParsePath("M4 21v-7 M4 10V3 M12 21v-9 M12 8V3 M20 21v-5 M20 12V3 M1 14h6 M9 8h6 M17 16h6")
	IconCheckCircle = ui.MustParsePath("M22 11.08V12a10 10 0 1 1-5.93-9.14 M22 4L12 14.01l-3-3")
	IconCopy        = ui.MustParsePath("M9 9h10a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H9a2 2 0 0 1-2-2V11a2 2 0 0 1 2-2z M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1")
)

// portfolixGlyphSVG holds the official smooth cubic-Bezier 5-block slanted Portfolix brand mark
// matching the macOS App Icon artwork (w=218, h=231/231/149, skewY(-17.43°), r=28 in 1024×1024 viewBox).
// Rendered via Painter.Icon so MyGo rasterizes crisp Retina anti-aliased edges with zero jagged artifacts.
var portfolixGlyphSVG = buildPortfolixGlyphSVG()

func buildPortfolixGlyphSVG() *ui.SVG {
	type rectSpec struct{ x, y, w, h, r float64 }
	rects := []rectSpec{
		{267, 308, 218, 231, 28},
		{267, 596, 218, 231, 28},
		{267, 885, 218, 149, 28},
		{539, 311, 218, 231, 28},
		{539, 599, 218, 231, 28},
	}
	const slope = -0.31387 // tan(-17.43°)
	const k = 0.55228475   // cubic Bezier quarter-circle constant
	pt := func(x, y float64) (float64, float64) {
		return x, y + x*slope
	}
	var sb strings.Builder
	for i, rc := range rects {
		if i > 0 {
			sb.WriteByte(' ')
		}
		x0, y0, x1, y1, r := rc.x, rc.y, rc.x+rc.w, rc.y+rc.h, rc.r
		kr := r * k
		p0x, p0y := pt(x0+r, y0)
		p1x, p1y := pt(x1-r, y0)
		c1ax, c1ay := pt(x1-r+kr, y0)
		c1bx, c1by := pt(x1, y0+r-kr)
		p2x, p2y := pt(x1, y0+r)

		p3x, p3y := pt(x1, y1-r)
		c2ax, c2ay := pt(x1, y1-r+kr)
		c2bx, c2by := pt(x1-r+kr, y1)
		p4x, p4y := pt(x1-r, y1)

		p5x, p5y := pt(x0+r, y1)
		c3ax, c3ay := pt(x0+r-kr, y1)
		c3bx, c3by := pt(x0, y1-r+kr)
		p6x, p6y := pt(x0, y1-r)

		p7x, p7y := pt(x0, y0+r)
		c4ax, c4ay := pt(x0, y0+r-kr)
		c4bx, c4by := pt(x0+r-kr, y0)

		fmt.Fprintf(&sb,
			"M%.2f %.2f L%.2f %.2f C%.2f %.2f %.2f %.2f %.2f %.2f L%.2f %.2f C%.2f %.2f %.2f %.2f %.2f %.2f L%.2f %.2f C%.2f %.2f %.2f %.2f %.2f %.2f L%.2f %.2f C%.2f %.2f %.2f %.2f %.2f %.2f Z",
			p0x, p0y,
			p1x, p1y, c1ax, c1ay, c1bx, c1by, p2x, p2y,
			p3x, p3y, c2ax, c2ay, c2bx, c2by, p4x, p4y,
			p5x, p5y, c3ax, c3ay, c3bx, c3by, p6x, p6y,
			p7x, p7y, c4ax, c4ay, c4bx, c4by, p0x, p0y,
		)
	}
	doc := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024"><path d="%s" fill="#000000"/></svg>`, sb.String())
	return ui.MustParseSVG([]byte(doc))
}

// btnCursor returns CursorNotAllowed when disabled, otherwise CursorPointer.
func btnCursor(disabled bool) ui.Cursor {
	if disabled {
		return ui.CursorNotAllowed
	}
	return ui.CursorPointer
}

// VectorIcon draws a 24x24 viewBox SVG path scaled into a square DIP box.
// strokeWidth is expressed in 24x24 viewBox units and scales proportionally with size (matching HTML SVG).
func VectorIcon(c *ui.Context, path *ui.Path, size float32, strokeWidth float32, col ui.Color) ui.Element {
	return ui.Box(c).Size(size, size).Shrink(0).IgnoreInput(true).Draw(func(p *ui.Painter, r ui.Rect) {
		scale := size / 24.0
		p.Transform(ui.Scaling(scale, scale).Then(ui.Translation(r.X, r.Y)), 0, 0, func() {
			p.StrokePath(path, strokeWidth, col)
		})
	})
}

// VectorIconSpin draws a 24x24 vector icon spinning continuously (650ms linear) when spinning && !reduced.
func VectorIconSpin(c *ui.Context, key string, path *ui.Path, size float32, strokeWidth float32, col ui.Color, spinning, reduced bool) ui.Element {
	box := VectorIcon(c.Key(key), path, size, strokeWidth, col)
	if spinning && !reduced {
		box.Rotate(box.Loop("spin", 650*time.Millisecond, ui.Linear) * 360)
	}
	return box
}

// AppleMacOSIconCornerRatio is the continuous superellipse corner radius ratio
// (r / side) of Apple's macOS App Icon mask (verified to <0.3% L1 error against
// Apple Icon Composer's exported Portfolix.png under QuartzCore's continuous
// corner curve, contExtent = 1.528665, which MyGo renders natively on macOS).
const AppleMacOSIconCornerRatio float32 = 0.257

// PortfolixLogo renders the official Portfolix gradient badge + anti-aliased 5-block slanted geometric mark.
// Square icons use Apple's macOS continuous squircle ratio (0.257) and exact 0.82 glyph-to-tile scale
// matching Resources/Portfolix.icon/icon.json; circular avatars use 0.72 so slanted corners breathe cleanly.
func PortfolixLogo(c *ui.Context, size float32, circle bool, t theme.Tokens) ui.Element {
	rad := size * AppleMacOSIconCornerRatio
	glyphRatio := float32(0.82)
	if circle {
		rad = size / 2
		glyphRatio = 0.72
	}
	return ui.Box(c).Size(size, size).Radius(rad).Shrink(0).IgnoreInput(true).Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillGradient(r, ui.LinearGradient{From: t.LogoFrom, To: t.LogoTo, Angle: 145}, rad)
		glyphSize := size * glyphRatio
		ox := r.X + (size-glyphSize)/2
		oy := r.Y + (size-glyphSize)/2
		p.Icon(portfolixGlyphSVG, ui.Rect{X: ox, Y: oy, W: glyphSize, H: glyphSize}, t.LogoGlyph)
	})
}

// DotBanner paints a subtle 8px dot-matrix header/banner background when texture is enabled.
func DotBanner(p *ui.Painter, r ui.Rect, t theme.Tokens) {
	if !t.Texture {
		return
	}
	col := t.DotColor
	for y := r.Y + 4; y < r.Y+r.H-2; y += 8 {
		for x := r.X + 4; x < r.X+r.W-2; x += 8 {
			p.Fill(ui.Rect{X: x, Y: y, W: 1.5, H: 1.5}, col, 0.75)
		}
	}
}

// PrimaryPillButton is the 34px full-pill primary CTA button.
func PrimaryPillButton(c *ui.Context, key, label string, t theme.Tokens, disabled bool) ui.Element {
	bg := t.Accent
	btn := ui.ButtonBase(c.Key(key)).Height(34).Padding(0, 18).Radius(999).Background(bg).
		AlignItems(ui.Center).Justify(ui.Center).Disabled(disabled).Cursor(btnCursor(disabled))
	btn.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(600).TextColor(t.AccentInk).SingleLine()
	})
	return btn
}

// DangerPillButton is a 34px destructive primary CTA button (e.g., Disable & Clear Memory).
func DangerPillButton(c *ui.Context, key, label string, t theme.Tokens) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Height(34).Padding(0, 16).Radius(999).Background(t.Bad).
		AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
	btn.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(600).TextColor(ui.Hex("#FFFFFF")).SingleLine()
	})
	return btn
}

// OutlineAccentButton is the 34px emphasized secondary button (e.g., AI Diagnosis).
func OutlineAccentButton(c *ui.Context, key, label string, t theme.Tokens) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Height(34).Padding(0, 18).Radius(999).
		BorderWidth(1.5).BorderColor(t.Ink).Background(ui.Transparent).
		AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
	if btn.Hovered() {
		btn.Background(t.Hover)
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(500).TextColor(t.Ink).SingleLine()
	})
	return btn
}

// SecondaryPillButton is the standard 34px bordered full-pill button.
func SecondaryPillButton(c *ui.Context, key, label string, t theme.Tokens, disabled bool) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Height(34).Padding(0, 14).Radius(999).
		Background(t.Card).BorderWidth(1).BorderColor(t.Hair).
		AlignItems(ui.Center).Justify(ui.Center).Disabled(disabled).Cursor(btnCursor(disabled))
	if !disabled && btn.Hovered() {
		btn.BorderColor(t.Ink2)
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(12.5).FontWeight(450).TextColor(t.Ink).SingleLine()
	})
	return btn
}

// CompactSecondaryButton is a 30px bordered full-pill button for Settings rows and sheet actions.
func CompactSecondaryButton(c *ui.Context, key, label string, t theme.Tokens, disabled bool) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Height(30).Padding(0, 14).Radius(999).
		Background(t.Card).BorderWidth(1).BorderColor(t.Hair).
		AlignItems(ui.Center).Justify(ui.Center).Disabled(disabled).Cursor(btnCursor(disabled))
	if !disabled && btn.Hovered() {
		btn.BorderColor(t.Ink2)
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(450).TextColor(t.Ink).SingleLine()
	})
	return btn
}

// ToolPillButton is a compact 28px or 30px toolbar/chip full-pill button.
func ToolPillButton(c *ui.Context, key, label string, height float32, active bool, t theme.Tokens) ui.Element {
	return ToolPillButtonState(c, key, label, height, active, false, t)
}

// ToolPillButtonState renders a compact 28px/30px pill button supporting explicit disabled state (e.g. locked asset categories).
func ToolPillButtonState(c *ui.Context, key, label string, height float32, active, disabled bool, t theme.Tokens) ui.Element {
	bg, fg := t.Surface2, t.Ink2
	if active {
		bg, fg = t.AccentSoft, t.AccentText
	} else if disabled {
		fg = t.Inactive
	}
	btn := ui.ButtonBase(c.Key(key)).Height(height).Padding(0, 12).Radius(999).Background(bg).
		AlignItems(ui.Center).Justify(ui.Center).Disabled(disabled).Cursor(btnCursor(disabled))
	if !disabled && !active && btn.Hovered() {
		btn.Background(t.MenuHover)
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(fg).SingleLine()
	})
	return btn
}

// StatusBadge renders a 24px full-pill semantic status chip (good / warn / bad / mute).
// §10.9 S-2: Pure colored-wash pill without redundant decorative dot.
func StatusBadge(c *ui.Context, label, tone string, t theme.Tokens) {
	fg, bg := t.Mute, t.Surface2
	switch tone {
	case "good":
		fg, bg = t.Good, t.GoodWash
	case "warn":
		fg, bg = t.Warn, t.WarnWash
	case "bad":
		fg, bg = t.Bad, t.BadWash
	}
	ui.Row(c).Height(24).Padding(0, 10).Radius(999).Background(bg).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(11.5).FontWeight(500).TextColor(fg).SingleLine()
	})
}

// ToggleSwitch renders the v0.2.0 40×22 full-pill switch.
func ToggleSwitch(c *ui.Context, key string, value *bool, t theme.Tokens, reduced bool) bool {
	return ToggleSwitchLabeled(c, key, "", value, t, reduced)
}

// ToggleSwitchLabeled renders the v0.2.0 40×22 full-pill switch with an optional accessibility label.
// Explicitly uses Justify(ui.Start) so OFF sits flush left (x=0 inside 2px pad) and ON sits flush right (x=18 inside 40×22 track).
func ToggleSwitchLabeled(c *ui.Context, key, label string, value *bool, t theme.Tokens, reduced bool) bool {
	on := *value
	bg := t.Surface2
	borderCol := t.Hair
	knobCol := t.Mute
	knobX := float32(0)
	if on {
		bg = t.Accent
		borderCol = ui.Transparent
		knobCol = t.AccentInk
		knobX = 18
	}
	sw := ui.ButtonBase(c.Key(key)).Size(40, 22).Radius(999).Padding(2).
		Background(bg).BorderWidth(1).BorderColor(borderCol).
		AlignItems(ui.Center).Justify(ui.Start).Role(ui.RoleSwitch).Checked(on).Cursor(ui.CursorPointer)
	if label != "" {
		sw.Label(label)
	}
	sw.Children(func() {
		knob := ui.Box(c).Size(16, 16).Radius(8).Background(knobCol).IgnoreInput(true)
		if reduced {
			knob.Translate(knobX, 0)
		} else {
			knob.Translate(knob.AnimateTo("kx", knobX, MotionAnim(false)), 0)
		}
	})
	if sw.Clicked() {
		*value = !*value
		return true
	}
	return false
}

// SegmentedPillTrack renders a compact full-pill segmented control with a continuous sliding pill indicator.
func SegmentedPillTrack(c *ui.Context, key string, options []string, selected *int, height float32, accentSelected bool, t theme.Tokens) bool {
	return SegmentedPillTrackMotion(c, key, options, selected, height, accentSelected, t, false)
}

// SegmentedPillTrackMotion renders a full-pill segmented control with 200ms cubic-bezier sliding indicator painted behind labels.
func SegmentedPillTrackMotion(c *ui.Context, key string, options []string, selected *int, height float32, accentSelected bool, t theme.Tokens, reduced bool) bool {
	changed := false
	btns := make([]ui.Element, len(options))
	track := ui.Row(c.Key(key)).Padding(3).Radius(999).Background(t.Surface2).Gap(2).AlignItems(ui.Center)
	track.Children(func() {
		for i, lbl := range options {
			active := i == *selected
			fg := t.Mute
			if active {
				if accentSelected {
					fg = t.AccentInk
				} else {
					fg = t.Ink
				}
			}
			b := ui.ButtonBase(c.Key(fmt.Sprintf("%s-%d", key, i))).Height(height).Padding(0, 12).Radius(999).
				Background(ui.Transparent).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
			if !active && b.Hovered() {
				fg = t.Ink2
			}
			// P1-B: Lock constant FontWeight(500) so track width never jitters by 1px on selection change.
			b.Children(func() {
				ui.Text(c, lbl).FontSize(12).FontWeight(500).TextColor(fg).SingleLine()
			})
			btns[i] = b
			if b.Clicked() && i != *selected {
				*selected = i
				changed = true
			}
		}
	})

	sel := *selected
	if sel >= 0 && sel < len(btns) {
		tb := track.Bounds()
		bb := btns[sel].Bounds()
		pillCol := t.Card
		if accentSelected {
			pillCol = t.Accent
		}
		if bb.W > 0 && tb.W > 0 {
			relX := bb.X - tb.X
			var ax, aw float32
			if reduced {
				ax, aw = relX, bb.W
			} else {
				ax = track.AnimateTo("sx", relX, MotionAnim(false))
				aw = track.AnimateTo("sw", bb.W, MotionAnim(false))
			}
			track.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, t.Surface2, r.H/2)
				p.Fill(ui.Rect{X: r.X + ax, Y: r.Y + 3, W: aw, H: height}, pillCol, height/2)
			})
		} else {
			btns[sel].Background(pillCol)
			c.AnimationFrame()
		}
	}
	return changed
}

// SegmentedPillTrackMotionDisabled renders a sliding pill segmented control that can be locked (non-interactive) when disabled is true.
func SegmentedPillTrackMotionDisabled(c *ui.Context, key string, options []string, selected *int, height float32, accentSelected, disabled bool, t theme.Tokens, reduced bool) bool {
	if !disabled {
		return SegmentedPillTrackMotion(c, key, options, selected, height, accentSelected, t, reduced)
	}
	track := ui.Row(c.Key(key)).Padding(3).Radius(999).Background(t.Surface2).Gap(2).AlignItems(ui.Center)
	track.Children(func() {
		for i, lbl := range options {
			active := i == *selected
			bg := ui.Transparent
			fg := t.Inactive
			if active {
				bg = t.Card
				fg = t.Ink2
				if accentSelected {
					bg = t.AccentSoft
					fg = t.AccentText
				}
			}
			b := ui.ButtonBase(c.Key(fmt.Sprintf("%s-%d", key, i))).Height(height).Padding(0, 12).Radius(999).
				Background(bg).AlignItems(ui.Center).Justify(ui.Center).Disabled(true).Cursor(ui.CursorNotAllowed)
			b.Children(func() {
				ui.Text(c, lbl).FontSize(12).FontWeight(500).TextColor(fg).SingleLine()
			})
		}
	})
	return false
}

// UnderlineTextTabs renders borderless underlined text tabs with a sliding 2px theme-accent indicator (t.AccentText).
func UnderlineTextTabs(c *ui.Context, key string, options []string, selected *int, fontSize float32, gap float32, t theme.Tokens) bool {
	return UnderlineTextTabsMotion(c, key, options, selected, fontSize, gap, t, false)
}

// UnderlineTextTabsMotion renders borderless underlined text tabs with 200ms sliding t.AccentText underline.
// Constant button padding (5px bottom on every tab, 0px on track) ensures 0px vertical layout shift between frame 1 and frame 2.
func UnderlineTextTabsMotion(c *ui.Context, key string, options []string, selected *int, fontSize float32, gap float32, t theme.Tokens, reduced bool) bool {
	changed := false
	btns := make([]ui.Element, len(options))
	track := ui.Row(c.Key(key)).Gap(gap).AlignItems(ui.Center)
	track.Children(func() {
		for i, lbl := range options {
			active := i == *selected
			fg := t.Mute
			if active {
				fg = t.Ink
			}
			b := ui.ButtonBase(c.Key(fmt.Sprintf("%s-%d", key, i))).Padding(0, 0, 5, 0).Background(ui.Transparent).Cursor(ui.CursorPointer)
			if !active && b.Hovered() {
				fg = t.Ink2
			}
			b.Children(func() {
				ui.Text(c, lbl).FontSize(fontSize).FontWeight(500).TextColor(fg).SingleLine()
			})
			btns[i] = b
			if b.Clicked() && i != *selected {
				*selected = i
				changed = true
			}
		}
	})
	sel := *selected
	if sel >= 0 && sel < len(btns) {
		tb := track.Bounds()
		bb := btns[sel].Bounds()
		if bb.W > 0 && tb.W > 0 {
			relX := bb.X - tb.X
			var ax, aw float32
			if reduced {
				ax, aw = relX, bb.W
			} else {
				ax = track.AnimateTo("ux", relX, MotionAnim(false))
				aw = track.AnimateTo("uw", bb.W, MotionAnim(false))
			}
			track.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + ax, Y: r.Y + r.H - 2, W: aw, H: 2}, t.AccentText, 1)
			})
		} else {
			// Frame 1 (before Bounds() populate): paint identical 2px underline with zero layout mutation
			// and schedule immediate settle frame so sliding indicator never waits for mouse movement.
			btns[sel].Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, t.AccentText, 1)
			})
			c.AnimationFrame()
		}
	}
	return changed
}

// ThresholdSlider renders the horizontal pill slider used on Risk Profile guardrail rows.
func ThresholdSlider(c *ui.Context, key string, value *float64, lo, hi float64, t theme.Tokens) bool {
	sl := ui.SliderBase(c.Key(key), value, lo, hi).Step(1).Height(22).Grow(1).Padding(0, 7)
	if sl.Dragging() || sl.Pressed() {
		sl.Cursor(ui.CursorGrabbing)
	} else {
		sl.Cursor(ui.CursorGrab)
	}
	sl.Draw(func(p *ui.Painter, r ui.Rect) {
		trackX := r.X + 7
		trackW := max(8, r.W-14)
		midY := r.Y + r.H/2
		frac := float32(0)
		if hi > lo {
			frac = float32(math.Min(1, math.Max(0, (*value-lo)/(hi-lo))))
		}
		// Base track
		p.Fill(ui.Rect{X: trackX, Y: midY - 2, W: trackW, H: 4}, t.Hair, 2)
		// Active accent fill
		if frac > 0 {
			p.Fill(ui.Rect{X: trackX, Y: midY - 2, W: max(4, frac*trackW), H: 4}, t.Accent, 2)
		}
		// Crisp circular thumb
		thumbX := trackX + frac*trackW
		p.Fill(ui.Rect{X: thumbX - 6.5, Y: midY - 6.5, W: 13, H: 13}, t.Accent, 6.5)
		p.Fill(ui.Rect{X: thumbX - 3.5, Y: midY - 3.5, W: 7, H: 7}, t.AccentInk, 3.5)
	})
	return sl.Changed()
}

// DropdownSelect renders the unified full-pill custom-chevron dropdown (30–36px height, right chevron padding 11px).
// Uses PopoverBase (no double border), high-contrast MenuHover, constant FontWeight(500), 180° chevron rotation, and only reports changed when selection actually changes.
func DropdownSelect(c *ui.Context, key string, options []string, selected *int, open *bool, width, height float32, t theme.Tokens) bool {
	return dropdownSelectStyled(c, key, options, selected, open, width, height, false, t)
}

// CompactPillDropdown renders the compact 28px Surface2 pill dropdown used in the AI Insights composer bar,
// sharing the exact same custom menu surface, MenuHover highlight, AccentSoft + AccentText + ✓ active state, and 180° rotating chevron.
func CompactPillDropdown(c *ui.Context, key string, options []string, selected *int, open *bool, t theme.Tokens) bool {
	return dropdownSelectStyled(c, key, options, selected, open, 0, 28, true, t)
}

func dropdownSelectStyled(c *ui.Context, key string, options []string, selected *int, open *bool, width, height float32, compactPill bool, t theme.Tokens) bool {
	changed := false
	cur := ""
	if *selected >= 0 && *selected < len(options) {
		cur = options[*selected]
	}
	bg := t.Card
	borderW := float32(1)
	borderCol := t.Hair
	labelCol := t.Ink
	fontSize := float32(12.5)
	if compactPill {
		bg = t.Surface2
		borderW = 0
		borderCol = ui.Transparent
		labelCol = t.Ink2
		fontSize = 12
	}
	trigger := ui.ButtonBase(c.Key(key)).Height(height).Padding(0, 11, 0, 14).Radius(999).
		Background(bg).BorderWidth(borderW).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Cursor(ui.CursorPointer)
	if width > 0 {
		trigger.Width(width)
	} else if !compactPill {
		trigger.FillWidth()
	}
	chevCol := t.Mute
	if *open || trigger.Hovered() {
		if compactPill {
			trigger.Background(t.MenuHover)
			labelCol = t.Ink
		} else {
			borderCol = t.Ink2
		}
		if *open {
			chevCol = t.Ink
		}
	}
	trigger.BorderColor(borderCol)
	targetDeg := float32(0)
	if *open {
		targetDeg = 180
	}
	deg := trigger.AnimateTo("chev", targetDeg, ui.Animation{Duration: 180 * time.Millisecond, Ease: StandardEase})
	trigger.Children(func() {
		// Optical vertical nudge (-1px) compensates for macOS PingFang SC / SF Pro top ascent headroom
		// so CJK ("联网研究") and lowercase Latin ("deepseek-reasoner") sit dead-center inside the 28px pill alongside the chevron.
		lblEl := ui.Text(c, cur).FontSize(fontSize).FontWeight(500).TextColor(labelCol).SingleLine().Translate(0, -1)
		if !compactPill {
			lblEl.Grow(1)
		}
		VectorIcon(c, IconChevD, 12.5, 1.8, chevCol).Rotate(deg)
	})
	if trigger.Clicked() {
		*open = !*open
	}
	popMinW := width
	if popMinW <= 0 {
		popMinW = 148
	}
	shadowAlpha := float32(0.18)
	if t.Dark {
		shadowAlpha = 0.40
	}
	ui.PopoverBase(c.Key(key+"-pop"), trigger, open, func(panel ui.Element) {
		panel.MinWidth(popMinW).Padding(5).Radius(12).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).
			Shadow(0, 14, 34, -8, ui.RGBA(0, 0, 0, shadowAlpha))
		// M-3: Smooth enter fade + subtle scale (0.96 -> 1.0)
		pProg := panel.AnimateTo("pop-in", 1, ui.Animation{Duration: 150 * time.Millisecond, Ease: StandardEase})
		panel.Opacity(0.15 + 0.85*pProg).Scale(0.96+0.04*pProg, 0.96+0.04*pProg)
		panel.Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				for i, opt := range options {
					on := i == *selected
					// Keep constant 1px border width + 9px horizontal padding (= 10px total inset) across all states
					// so hovering a selected option never shifts text by 1px.
					row := ui.ButtonBase(c.Key(fmt.Sprintf("%s-opt-%d", key, i))).Height(32).Padding(0, 9).Radius(8).
						AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).FillWidth().Cursor(ui.CursorPointer)
					rBg := ui.Transparent
					rFg := t.Ink2
					rBorderCol := ui.Transparent
					if on {
						rBg = t.AccentSoft
						rFg = t.AccentText
						if row.Hovered() {
							rBorderCol = t.Hair
						}
					} else if row.Hovered() {
						rBg = t.MenuHover
						rFg = t.Ink
					}
					row.Background(rBg).BorderWidth(1).BorderColor(rBorderCol)
					row.Children(func() {
						ui.Text(c, opt).FontSize(12.5).FontWeight(500).TextColor(rFg).SingleLine()
						if on {
							VectorIcon(c, IconCheck, 13, 2.0, t.AccentText)
						}
					})
					if row.Clicked() {
						if i != *selected {
							*selected = i
							changed = true
						}
						*open = false
					}
				}
			})
		})
	})
	return changed
}

// ThemedTooltip attaches a Portfolix v0.2.0 palette-adapted floating tooltip card to anchor,
// matching #global-help-tooltip in the Design Spec across all 4 themes × Light/Dark.
// Automatically flips downward when anchor sits near the top edge (Y < 100) to avoid titlebar clipping (H-5).
func ThemedTooltip(c *ui.Context, anchor ui.Element, text string, maxW float32, t theme.Tokens) {
	if text == "" {
		return
	}
	if maxW <= 0 {
		maxW = 248
	}
	shadowAlpha := float32(0.18)
	if t.Dark {
		shadowAlpha = 0.42
	}
	flipDown := anchor.Bounds().Y > 0 && anchor.Bounds().Y < 100
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.MaxWidth(maxW).Padding(9, 11).Radius(10).
			Background(t.Card).BorderWidth(1).BorderColor(t.Hair).
			Shadow(0, 10, 24, -4, ui.RGBA(0, 0, 0, shadowAlpha))
		if flipDown {
			tip.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(8, 0, 0, 0)
		} else {
			tip.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 8, 0)
		}
		tip.Children(func() {
			ui.Text(c, text).FontSize(11.5).LineHeight(1.55).FontWeight(400).TextColor(t.Ink2)
		})
	})
}

// HelpIcon renders a subtle 15×15 '?' circle with CursorHelp that shows a unified, theme-adapted floating tooltip on hover.
func HelpIcon(c *ui.Context, tip string, t theme.Tokens) {
	icon := ui.Box(c).Size(15, 15).Shrink(0).Radius(8).Background(t.Surface2).BorderWidth(1).
		AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorHelp)
	borderCol := t.Hair
	fg := t.Mute
	if icon.Hovered() {
		borderCol = t.AccentText
		fg = t.Ink
	}
	icon.BorderColor(borderCol).Children(func() {
		ui.Text(c, "?").FontSize(10).FontWeight(600).TextColor(fg)
	})
	ThemedTooltip(c, icon, tip, 248, t)
}

// SheetErrorBanner renders the single pinned error bar immediately below a Sheet header and above its scroll area (§10.9 S-3).
// When 1 field is invalid it displays that reason directly; when N > 1 fields are invalid it shows "有 N 项输入有误 · <focused/first reason>".
func SheetErrorBanner(c *ui.Context, fieldErrors map[string]string, order []string, activeKey string, isEN bool, t theme.Tokens) {
	if len(fieldErrors) == 0 {
		return
	}
	var invalidKeys []string
	seen := map[string]bool{}
	for _, k := range order {
		if msg := fieldErrors[k]; msg != "" {
			invalidKeys = append(invalidKeys, k)
			seen[k] = true
		}
	}
	for k, msg := range fieldErrors {
		if msg != "" && !seen[k] {
			invalidKeys = append(invalidKeys, k)
		}
	}
	if len(invalidKeys) == 0 {
		return
	}
	activeMsg := fieldErrors[invalidKeys[0]]
	if activeKey != "" {
		if m := fieldErrors[activeKey]; m != "" {
			activeMsg = m
		}
	}
	bannerText := activeMsg
	if len(invalidKeys) > 1 {
		if isEN {
			bannerText = fmt.Sprintf("%d fields have errors · %s", len(invalidKeys), activeMsg)
		} else {
			bannerText = fmt.Sprintf("有 %d 项输入有误 · %s", len(invalidKeys), activeMsg)
		}
	}
	ui.Row(c.Key("sheet-err-banner")).FillWidth().Shrink(0).Padding(9, 24).
		Background(t.BadWash).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).
		AlignItems(ui.Center).Gap(7).Children(func() {
		VectorIcon(c, IconWarn, 14, 1.9, t.Bad)
		ui.Text(c, bannerText).FontSize(12).FontWeight(500).TextColor(t.Bad).Grow(1).SingleLine()
	})
}

// FormField renders a labeled 36px rounded-[10px] text input field with optional trailing hint.
func FormField(c *ui.Context, key, label string, value *string, placeholder, hint string, t theme.Tokens) bool {
	return FormFieldWithError(c, key, label, value, placeholder, hint, "", nil, t)
}

// FormFieldWithError renders a labeled 36px input field supporting §10.9 S-3 restrained error chrome:
// red border + 2px soft red ring + trailing 16×16 red circle '!' icon inside the input (zero text stacked below).
// P3-1: Clips the text input cleanly to the left of any trailing error badge or suffix so text/placeholder never overlaps '!'.
func FormFieldWithError(c *ui.Context, key, label string, value *string, placeholder, hint, errMsg string, onFocus func(), t theme.Tokens) bool {
	changed, _ := FormFieldWithAction(c, key, label, value, placeholder, hint, "", errMsg, onFocus, t)
	return changed
}

// FormFieldWithAction renders a 36px input field with an optional inline clickable pill action button (e.g. "全部卖出" / "全部转出").
func FormFieldWithAction(c *ui.Context, key, label string, value *string, placeholder, hint, actionLabel, errMsg string, onFocus func(), t theme.Tokens) (changed bool, actionClicked bool) {
	hasErr := errMsg != ""
	ui.Column(c).Gap(6).FillWidth().Children(func() {
		if label != "" {
			ui.Text(c, label).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
		}
		borderCol := t.Hair
		if hasErr {
			borderCol = t.Bad
		}
		padR := float32(12)
		if actionLabel != "" {
			padR = 6
		}
		row := ui.Row(c).Height(36).Padding(0, padR, 0, 12).Radius(10).Background(t.Card).
			BorderWidth(1).BorderColor(borderCol).
			AlignItems(ui.Center).Gap(6).FillWidth().Cursor(ui.CursorText)
		if hasErr {
			row.Shadow(0, 0, 0, 2, t.BadWash)
		}
		row.Children(func() {
			// P3-1: Dedicated clipped flex container with extra right clearance in error state so placeholder/text never crowds or touches '!'.
			inpPadR := float32(2)
			if hasErr {
				inpPadR = 10
			}
			ui.Box(c).Grow(1).MinWidth(0).FillHeight().Clip().Padding(0, inpPadR, 0, 0).Children(func() {
				inp := ui.TextInputBase(c.Key(key), value).Fill().AlignItems(ui.Center).Placeholder(placeholder).FontSize(13).FontFeatures("tnum").TextColor(t.Ink).Label(label).Cursor(ui.CursorText)
				if inp.Focused() && onFocus != nil {
					onFocus()
				}
				if inp.Changed() {
					changed = true
				}
			})
			if hasErr {
				badge := ui.Box(c.Key(key+"-err-badge")).Size(16, 16).Shrink(0).Radius(8).Background(t.Bad).
					AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorHelp)
				badge.Children(func() {
					ui.Text(c, "!").FontSize(10.5).FontWeight(700).TextColor(ui.Hex("#FFFFFF")).SingleLine()
				})
				ThemedTooltip(c, badge, errMsg, 220, t)
			}
			if hint != "" {
				ui.Text(c, hint).FontSize(11.5).TextColor(t.Mute).Shrink(0).SingleLine()
			}
			if actionLabel != "" {
				ab := ui.ButtonBase(c.Key(key+"-act")).Height(24).Padding(0, 8).Radius(999).Shrink(0).
					Background(t.AccentSoft).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
				ab.Children(func() {
					ui.Text(c, actionLabel).FontSize(11).FontWeight(600).TextColor(t.AccentText).SingleLine()
				})
				if ab.Clicked() {
					actionClicked = true
				}
			}
		})
	})
	return changed, actionClicked
}

// ReadOnlyField renders a labeled 36px non-editable field matching FormField geometry (used for locked asset/currency/balance rows).
func ReadOnlyField(c *ui.Context, label, value, suffix string, t theme.Tokens) {
	ui.Column(c).Gap(6).FillWidth().Children(func() {
		if label != "" {
			ui.Text(c, label).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
		}
		ui.Row(c).Height(36).Padding(0, 12).Radius(10).Background(t.Surface2).
			BorderWidth(1).BorderColor(t.Hair2).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).FillWidth().Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).Clip().Children(func() {
				ui.Text(c, value).FontSize(13).FontWeight(500).FontFeatures("tnum").TextColor(t.Ink2).SingleLine()
			})
			if suffix != "" {
				ui.Text(c, suffix).FontSize(11.5).Font("monospace").TextColor(t.Mute).Shrink(0).SingleLine()
			}
		})
	})
}

// APIKeyField renders a 36px rounded-[10px] secret input with an eye visibility toggle.
func APIKeyField(c *ui.Context, key, label string, value *string, revealed *bool, placeholder string, t theme.Tokens) bool {
	changed := false
	ui.Column(c).Gap(6).FillWidth().Children(func() {
		if label != "" {
			ui.Text(c, label).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
		}
		ui.Row(c).Height(36).Padding(0, 8, 0, 12).Radius(10).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).
			AlignItems(ui.Center).Gap(8).FillWidth().Cursor(ui.CursorText).Children(func() {
			accessLabel := label
			if accessLabel == "" {
				accessLabel = placeholder
			}
			inp := ui.TextInputBase(c.Key(key), value).Grow(1).FillHeight().AlignItems(ui.Center).Placeholder(placeholder).Font("monospace").FontSize(12.5).TextColor(t.Ink).Label(accessLabel).Cursor(ui.CursorText)
			if !*revealed {
				inp.Password()
			}
			if inp.Changed() {
				changed = true
			}
			eyePath := IconEye
			if *revealed {
				eyePath = IconEyeOff
			}
			eyeLabel := "显示或隐藏 API Key"
			if label == "" && accessLabel != "" {
				eyeLabel = "显示或隐藏 " + accessLabel
			}
			eyeBtn := ui.ButtonBase(c.Key(key+"-eye")).Size(28, 28).Radius(999).Background(ui.Transparent).
				AlignItems(ui.Center).Justify(ui.Center).Label(eyeLabel).Cursor(ui.CursorPointer)
			if eyeBtn.Hovered() {
				eyeBtn.Background(t.Hover)
			}
			eyeBtn.Children(func() {
				VectorIcon(c, eyePath, 14, 1.7, t.Mute)
			})
			if eyeBtn.Clicked() {
				*revealed = !*revealed
			}
		})
	})
	return changed
}

// VoiceMorphButton renders the unified morphing AI voice input button (1:1 with Design Spec .ai-voice-morph):
//   - Idle: 28×28 circular icon button (Surface2 bg, Ink2 mic icon; hover MenuHover + Ink).
//   - Recording: expands in-place into a single 28px AccentSoft capsule (1px tinted border) containing
//     the 5-bar voice-reactive animated waveform + tabular-nums MM:SS timer + 7×7 rounded-[2px] stop square.
func VoiceMorphButton(c *ui.Context, key string, recording bool, elapsedSec int, level float32, isEN bool, t theme.Tokens, reduced bool) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Height(28).Radius(999).BorderWidth(1).
		AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)

	if !recording {
		bg := t.Surface2
		fg := t.Ink2
		if btn.Hovered() {
			bg = t.MenuHover
			fg = t.Ink
		}
		lbl := "语音输入"
		tip := "点击开始语音输入"
		if isEN {
			lbl = "Voice Input"
			tip = "Click to start voice input"
		}
		btn.Width(28).Background(bg).BorderColor(ui.Transparent).Label(lbl)
		ThemedTooltip(c, btn, tip, 180, t)
		btn.Children(func() {
			VectorIcon(c, IconMic, 13, 2.0, fg)
		})
		return btn
	}

	if !reduced {
		c.AnimationFrame()
	}
	phase := float64(c.Now().UnixMilli()%900) / 900.0
	borderAlpha := float32(0.28)
	if btn.Hovered() {
		borderAlpha = 0.48
	}
	borderCol := ui.RGBA(t.AccentText.R, t.AccentText.G, t.AccentText.B, borderAlpha)
	lbl := "结束语音输入"
	tip := "点击结束语音输入"
	if isEN {
		lbl = "Stop Voice Input"
		tip = "Click to stop voice input"
	}
	btn.Padding(0, 10).Gap(6).Background(t.AccentSoft).BorderColor(borderCol).Label(lbl)
	ThemedTooltip(c, btn, tip, 200, t)
	btn.Children(func() {
		// 5-bar waveform: 2px bars with 2px gaps (= 18px wide × 12px tall), reacting smoothly to real mic level when speaking
		ui.Box(c).Size(18, 12).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
			delays := [5]float64{0.0, 140.0 / 900.0, 280.0 / 900.0, 90.0 / 900.0, 210.0 / 900.0}
			baseH := [5]float32{8, 12, 6, 11, 7}
			lvl := max(float32(0), min(float32(1), level))
			for i := 0; i < 5; i++ {
				scale := float32(0.75)
				alpha := float32(0.85)
				if !reduced {
					ph := math.Mod(phase+delays[i], 1.0)
					wave := float32(0.5 - 0.5*math.Cos(ph*2*math.Pi)) // 0..1..0 smooth pulse
					if lvl > 0.02 {
						amp := min(float32(1), 0.25+lvl*0.85*(0.55+0.45*wave))
						scale = 0.24 + 0.76*amp
						alpha = 0.65 + 0.35*amp
					} else {
						scale = 0.28 + 0.42*wave
						alpha = 0.60 + 0.30*wave
					}
				}
				h := max(2.2, baseH[i]*scale)
				x := r.X + float32(i)*4.0
				y := r.Y + (r.H-h)/2
				barCol := ui.RGBA(t.AccentText.R, t.AccentText.G, t.AccentText.B, alpha)
				p.Fill(ui.Rect{X: x, Y: y, W: 2.0, H: h}, barCol, 1.0)
			}
		})
		ui.Textf(c, "%02d:%02d", elapsedSec/60, elapsedSec%60).
			FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(t.AccentText).SingleLine()
		// 7×7 rounded-[2px] stop square (.ai-voice-stop-sq)
		ui.Box(c).Size(7, 7).Radius(2).Background(t.AccentText).Shrink(0)
	})
	return btn
}
