package theme

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// PaletteID identifies one of the 4 curated WCAG AA themes in Portfolix v0.2.0.
type PaletteID string

const (
	PaletteAmethyst PaletteID = "amethyst" // 紫晶 (默认旗舰)
	PaletteA24      PaletteID = "a24"      // 纸墨
	PaletteMercury  PaletteID = "mercury"  // 冰蓝
	PaletteDune     PaletteID = "dune"     // 琥珀
)

// AllPalettes lists the 4 curated palettes in display order.
var AllPalettes = []PaletteID{
	PaletteAmethyst,
	PaletteA24,
	PaletteMercury,
	PaletteDune,
}

// PnLStyle controls whether positive gains are red (CN/HK convention) or green (US convention).
type PnLStyle string

const (
	PnLRedUp   PnLStyle = "redUp"
	PnLGreenUp PnLStyle = "greenUp"
)

// AssetClass identifies the 5 universal asset classes whose colors remain constant across themes.
type AssetClass string

const (
	ClassStock  AssetClass = "stock"
	ClassFund   AssetClass = "fund"
	ClassCrypto AssetClass = "crypto"
	ClassCash   AssetClass = "cash"
	ClassOther  AssetClass = "other"
)

// ClassColor holds the main, wash, and text-on-wash colors for an asset class.
type ClassColor struct {
	Main   ui.Color
	Wash   ui.Color
	OnWash ui.Color
}

// PaletteMeta describes display labels for a palette.
type PaletteMeta struct {
	ID      PaletteID
	ZHName  string
	ENName  string
	Tagline string
}

// Meta returns localized display metadata for a palette ID.
func Meta(id PaletteID) PaletteMeta {
	switch id {
	case PaletteA24:
		return PaletteMeta{ID: PaletteA24, ZHName: "纸墨", ENName: "A24", Tagline: "极简编辑 · 暖宣纸白与纯炭黑墨"}
	case PaletteMercury:
		return PaletteMeta{ID: PaletteMercury, ZHName: "冰蓝", ENName: "Mercury", Tagline: "现代科技金融 · 净冷瓷雾与钴靛蓝"}
	case PaletteDune:
		return PaletteMeta{ID: PaletteDune, ZHName: "琥珀", ENName: "Dune", Tagline: "温润活力 · 暖沙原纸与焦糖琥珀金"}
	default:
		return PaletteMeta{ID: PaletteAmethyst, ZHName: "紫晶", ENName: "Amethyst", Tagline: "默认旗舰 · 午夜黑曜与通透紫晶"}
	}
}

// Tokens holds every resolved semantic color token for Portfolix v0.2.0.
type Tokens struct {
	Palette PaletteID
	Dark    bool
	PnL     PnLStyle
	Texture bool

	Canvas   ui.Color
	Surface2 ui.Color
	Card     ui.Color

	Ink      ui.Color
	Ink2     ui.Color
	Mute     ui.Color
	Inactive ui.Color

	Hair      ui.Color
	Hair2     ui.Color
	Hover     ui.Color
	MenuHover ui.Color

	Accent     ui.Color
	AccentInk  ui.Color
	AccentText ui.Color
	AccentSoft ui.Color

	LogoFrom  ui.Color
	LogoTo    ui.Color
	LogoGlyph ui.Color

	DotRGB   [3]uint8
	DotColor ui.Color

	Good     ui.Color
	GoodWash ui.Color
	Warn     ui.Color
	WarnWash ui.Color
	Bad      ui.Color
	BadWash  ui.Color

	Up       ui.Color
	Down     ui.Color
	UpWash   ui.Color
	DownWash ui.Color

	Backdrop ui.Color

	Classes map[AssetClass]ClassColor
}

// Resolve builds the full set of WCAG AA verified tokens for the requested palette, appearance, P&L direction, and dot texture toggle.
func Resolve(palette PaletteID, dark bool, pnl PnLStyle, texture bool) Tokens {
	var t Tokens
	t.Palette = palette
	t.Dark = dark
	t.PnL = pnl
	t.Texture = texture

	switch palette {
	case PaletteA24:
		if !dark {
			t.Canvas = ui.Hex("#F3F1EB")
			t.Surface2 = ui.Hex("#E8E5DC")
			t.Card = ui.Hex("#FAF9F6")
			t.Ink = ui.Hex("#151513")
			t.Ink2 = ui.Hex("#3D3C38")
			t.Mute = ui.Hex("#61605A")
			t.Inactive = ui.Hex("#88867E")
			t.Hair = ui.RGBA(21, 21, 19, 0.11)
			t.Hair2 = ui.RGBA(21, 21, 19, 0.055)
			t.Hover = ui.RGBA(21, 21, 19, 0.04)
			t.Accent = ui.Hex("#181816")
			t.AccentInk = ui.Hex("#FAF9F6")
			t.AccentText = ui.Hex("#181816")
			t.AccentSoft = ui.RGBA(24, 24, 22, 0.08)
			t.LogoFrom = ui.Hex("#3A3A36")
			t.LogoTo = ui.Hex("#151513")
			t.LogoGlyph = ui.Hex("#FAF9F6")
			t.DotRGB = [3]uint8{61, 60, 56}
			t.Good = ui.Hex("#196B50")
			t.GoodWash = ui.Hex("#E6F0EB")
			t.Warn = ui.Hex("#8A5408")
			t.WarnWash = ui.Hex("#F3EBDD")
			t.Bad = ui.Hex("#AE2F3D")
			t.BadWash = ui.Hex("#F4E7E8")
		} else {
			t.Canvas = ui.Hex("#101010")
			t.Surface2 = ui.Hex("#191919")
			t.Card = ui.Hex("#222222")
			t.Ink = ui.Hex("#F6F6F4")
			t.Ink2 = ui.Hex("#C8C8C4")
			t.Mute = ui.Hex("#90908A")
			t.Inactive = ui.Hex("#666660")
			t.Hair = ui.RGBA(246, 246, 244, 0.11)
			t.Hair2 = ui.RGBA(246, 246, 244, 0.055)
			t.Hover = ui.RGBA(246, 246, 244, 0.05)
			t.Accent = ui.Hex("#F4F4F0")
			t.AccentInk = ui.Hex("#101010")
			t.AccentText = ui.Hex("#F4F4F0")
			t.AccentSoft = ui.RGBA(244, 244, 240, 0.11)
			t.LogoFrom = ui.Hex("#FFFFFF")
			t.LogoTo = ui.Hex("#D4D4D0")
			t.LogoGlyph = ui.Hex("#101010")
			t.DotRGB = [3]uint8{230, 230, 226}
			t.Good = ui.Hex("#4BC69A")
			t.GoodWash = ui.Hex("#162821")
			t.Warn = ui.Hex("#E8B052")
			t.WarnWash = ui.Hex("#292114")
			t.Bad = ui.Hex("#EE6C7A")
			t.BadWash = ui.Hex("#2B181B")
		}

	case PaletteMercury:
		if !dark {
			t.Canvas = ui.Hex("#F4F6FA")
			t.Surface2 = ui.Hex("#E8EDF6")
			t.Card = ui.Hex("#FFFFFF")
			t.Ink = ui.Hex("#0F172A")
			t.Ink2 = ui.Hex("#364158")
			t.Mute = ui.Hex("#58647D")
			t.Inactive = ui.Hex("#7E8AA4")
			t.Hair = ui.RGBA(15, 23, 42, 0.10)
			t.Hair2 = ui.RGBA(15, 23, 42, 0.055)
			t.Hover = ui.RGBA(15, 23, 42, 0.04)
			t.Accent = ui.Hex("#3652D9")
			t.AccentInk = ui.Hex("#FFFFFF")
			t.AccentText = ui.Hex("#3652D9")
			t.AccentSoft = ui.RGBA(54, 82, 217, 0.10)
			t.LogoFrom = ui.Hex("#8CA8FF")
			t.LogoTo = ui.Hex("#3652D9")
			t.LogoGlyph = ui.Hex("#0F172A")
			t.DotRGB = [3]uint8{54, 82, 217}
			t.Good = ui.Hex("#186D52")
			t.GoodWash = ui.Hex("#E6F2EE")
			t.Warn = ui.Hex("#8A5509")
			t.WarnWash = ui.Hex("#F6EEE1")
			t.Bad = ui.Hex("#B0303E")
			t.BadWash = ui.Hex("#F6E8EA")
		} else {
			t.Canvas = ui.Hex("#0A0D14")
			t.Surface2 = ui.Hex("#121724")
			t.Card = ui.Hex("#192031")
			t.Ink = ui.Hex("#F2F6FC")
			t.Ink2 = ui.Hex("#BFCBE0")
			t.Mute = ui.Hex("#8895B0")
			t.Inactive = ui.Hex("#5D6A87")
			t.Hair = ui.RGBA(242, 246, 252, 0.10)
			t.Hair2 = ui.RGBA(242, 246, 252, 0.055)
			t.Hover = ui.RGBA(242, 246, 252, 0.045)
			t.Accent = ui.Hex("#4664E0")
			t.AccentInk = ui.Hex("#FFFFFF")
			t.AccentText = ui.Hex("#8CA8FF")
			t.AccentSoft = ui.RGBA(140, 168, 255, 0.14)
			t.LogoFrom = ui.Hex("#A5BEFF")
			t.LogoTo = ui.Hex("#4664E0")
			t.LogoGlyph = ui.Hex("#0A0D14")
			t.DotRGB = [3]uint8{140, 168, 255}
			t.Good = ui.Hex("#48C89C")
			t.GoodWash = ui.Hex("#142923")
			t.Warn = ui.Hex("#E8B154")
			t.WarnWash = ui.Hex("#292115")
			t.Bad = ui.Hex("#ED6C7B")
			t.BadWash = ui.Hex("#2B181D")
		}

	case PaletteDune:
		if !dark {
			t.Canvas = ui.Hex("#F7F4EE")
			t.Surface2 = ui.Hex("#EDE7DC")
			t.Card = ui.Hex("#FFFFFF")
			t.Ink = ui.Hex("#231A10")
			t.Ink2 = ui.Hex("#503E2B")
			t.Mute = ui.Hex("#6E5B45")
			t.Inactive = ui.Hex("#948069")
			t.Hair = ui.RGBA(35, 26, 16, 0.11)
			t.Hair2 = ui.RGBA(35, 26, 16, 0.055)
			t.Hover = ui.RGBA(35, 26, 16, 0.04)
			t.Accent = ui.Hex("#9E5B08")
			t.AccentInk = ui.Hex("#FFFFFF")
			t.AccentText = ui.Hex("#9E5B08")
			t.AccentSoft = ui.RGBA(158, 91, 8, 0.10)
			t.LogoFrom = ui.Hex("#F6BC5E")
			t.LogoTo = ui.Hex("#C77B14")
			t.LogoGlyph = ui.Hex("#231A10")
			t.DotRGB = [3]uint8{110, 91, 69}
			t.Good = ui.Hex("#1B6C50")
			t.GoodWash = ui.Hex("#E7F1EC")
			t.Warn = ui.Hex("#A64B00")
			t.WarnWash = ui.Hex("#F8ECE0")
			t.Bad = ui.Hex("#B03039")
			t.BadWash = ui.Hex("#F6E8E8")
		} else {
			t.Canvas = ui.Hex("#120F0B")
			t.Surface2 = ui.Hex("#1C1711")
			t.Card = ui.Hex("#251F17")
			t.Ink = ui.Hex("#F8F3EB")
			t.Ink2 = ui.Hex("#D4C5B2")
			t.Mute = ui.Hex("#9E8D78")
			t.Inactive = ui.Hex("#766550")
			t.Hair = ui.RGBA(248, 243, 235, 0.11)
			t.Hair2 = ui.RGBA(248, 243, 235, 0.055)
			t.Hover = ui.RGBA(248, 243, 235, 0.045)
			t.Accent = ui.Hex("#F0A83C")
			t.AccentInk = ui.Hex("#1D1306")
			t.AccentText = ui.Hex("#F6BC5E")
			t.AccentSoft = ui.RGBA(240, 168, 60, 0.15)
			t.LogoFrom = ui.Hex("#F9D186")
			t.LogoTo = ui.Hex("#D88B1C")
			t.LogoGlyph = ui.Hex("#1D1306")
			t.DotRGB = [3]uint8{246, 188, 94}
			t.Good = ui.Hex("#4CC99B")
			t.GoodWash = ui.Hex("#172922")
			t.Warn = ui.Hex("#F08C42")
			t.WarnWash = ui.Hex("#2D1E13")
			t.Bad = ui.Hex("#EF6D75")
			t.BadWash = ui.Hex("#2D181A")
		}

	default: // PaletteAmethyst
		t.Palette = PaletteAmethyst
		if !dark {
			t.Canvas = ui.Hex("#F5F5F8")
			t.Surface2 = ui.Hex("#ECECF2")
			t.Card = ui.Hex("#FFFFFF")
			t.Ink = ui.Hex("#14151F")
			t.Ink2 = ui.Hex("#3E4256")
			t.Mute = ui.Hex("#5E637A")
			t.Inactive = ui.Hex("#8388A0")
			t.Hair = ui.RGBA(20, 21, 31, 0.10)
			t.Hair2 = ui.RGBA(20, 21, 31, 0.055)
			t.Hover = ui.RGBA(20, 21, 31, 0.04)
			t.Accent = ui.Hex("#5E47C7")
			t.AccentInk = ui.Hex("#FFFFFF")
			t.AccentText = ui.Hex("#5E47C7")
			t.AccentSoft = ui.RGBA(94, 71, 199, 0.10)
			t.LogoFrom = ui.Hex("#B9A7FF")
			t.LogoTo = ui.Hex("#7C63F2")
			t.LogoGlyph = ui.Hex("#12101D")
			t.DotRGB = [3]uint8{94, 99, 122}
			t.Good = ui.Hex("#1A6E53")
			t.GoodWash = ui.Hex("#E7F3EE")
			t.Warn = ui.Hex("#8C560A")
			t.WarnWash = ui.Hex("#F7EFE2")
			t.Bad = ui.Hex("#B2313F")
			t.BadWash = ui.Hex("#F7E9EB")
		} else {
			t.Canvas = ui.Hex("#0B0C10")
			t.Surface2 = ui.Hex("#141720")
			t.Card = ui.Hex("#1B1F2B")
			t.Ink = ui.Hex("#F4F6FA")
			t.Ink2 = ui.Hex("#C1C7D9")
			t.Mute = ui.Hex("#8B93AB")
			t.Inactive = ui.Hex("#626982")
			t.Hair = ui.RGBA(244, 246, 250, 0.10)
			t.Hair2 = ui.RGBA(244, 246, 250, 0.055)
			t.Hover = ui.RGBA(244, 246, 250, 0.045)
			t.Accent = ui.Hex("#6E56CF")
			t.AccentInk = ui.Hex("#FFFFFF")
			t.AccentText = ui.Hex("#B7A6FF")
			t.AccentSoft = ui.RGBA(155, 135, 255, 0.14)
			t.LogoFrom = ui.Hex("#9B87FF")
			t.LogoTo = ui.Hex("#6E56CF")
			t.LogoGlyph = ui.Hex("#12101D")
			t.DotRGB = [3]uint8{183, 166, 255}
			t.Good = ui.Hex("#4AC79B")
			t.GoodWash = ui.Hex("#152A23")
			t.Warn = ui.Hex("#E8B154")
			t.WarnWash = ui.Hex("#2B2214")
			t.Bad = ui.Hex("#EC6B79")
			t.BadWash = ui.Hex("#2C181C")
		}
	}

	if pnl == PnLGreenUp {
		t.Up = t.Good
		t.Down = t.Bad
		t.UpWash = t.GoodWash
		t.DownWash = t.BadWash
	} else {
		t.PnL = PnLRedUp
		t.Up = t.Bad
		t.Down = t.Good
		t.UpWash = t.BadWash
		t.DownWash = t.GoodWash
	}

	dotAlpha := float32(0)
	if texture {
		if dark {
			dotAlpha = 0.14
		} else {
			dotAlpha = 0.12
		}
	}
	t.DotColor = ui.RGBA(t.DotRGB[0], t.DotRGB[1], t.DotRGB[2], dotAlpha)

	if dark {
		t.MenuHover = ui.RGBA(255, 255, 255, 0.10)
		t.Backdrop = ui.RGBA(0, 0, 0, 0.60)
		t.Classes = map[AssetClass]ClassColor{
			ClassStock:  {Main: ui.Hex("#7BA0F4"), Wash: ui.Hex("#1B2B4B"), OnWash: ui.Hex("#F4F6FA")},
			ClassFund:   {Main: ui.Hex("#AE92F2"), Wash: ui.Hex("#2B2249"), OnWash: ui.Hex("#F4F6FA")},
			ClassCrypto: {Main: ui.Hex("#CF92D6"), Wash: ui.Hex("#3A2442"), OnWash: ui.Hex("#F4F6FA")},
			ClassCash:   {Main: ui.Hex("#62B8BE"), Wash: ui.Hex("#18333A"), OnWash: ui.Hex("#F4F6FA")},
			ClassOther:  {Main: ui.Hex("#9BA3B8"), Wash: ui.Hex("#252934"), OnWash: ui.Hex("#F4F6FA")},
		}
	} else {
		t.MenuHover = ui.RGBA(20, 21, 31, 0.075)
		t.Backdrop = ui.RGBA(15, 18, 32, 0.22)
		t.Classes = map[AssetClass]ClassColor{
			ClassStock:  {Main: ui.Hex("#3659B8"), Wash: ui.Hex("#E7EEF9"), OnWash: ui.Hex("#14161F")},
			ClassFund:   {Main: ui.Hex("#6D4FC2"), Wash: ui.Hex("#EDE8FA"), OnWash: ui.Hex("#14161F")},
			ClassCrypto: {Main: ui.Hex("#8F4F96"), Wash: ui.Hex("#F3E8F5"), OnWash: ui.Hex("#14161F")},
			ClassCash:   {Main: ui.Hex("#266D73"), Wash: ui.Hex("#E4F1F2"), OnWash: ui.Hex("#14161F")},
			ClassOther:  {Main: ui.Hex("#5C6375"), Wash: ui.Hex("#ECEEF2"), OnWash: ui.Hex("#14161F")},
		}
	}

	return t
}

// ToUITheme converts Portfolix tokens into a MyGo *ui.Theme so built-in controls (inputs, scrollbars, selection, markdown) harmonize seamlessly.
func (t Tokens) ToUITheme() *ui.Theme {
	base := ui.LightTheme()
	if t.Dark {
		base = ui.DarkTheme()
	}
	base.Dark = t.Dark
	base.Background = t.Canvas
	base.Surface = t.Card
	base.SurfaceHover = t.Surface2
	base.SurfacePressed = t.Surface2
	base.Border = t.Hair
	base.Text = t.Ink
	base.TextMuted = t.Mute
	base.Accent = t.Accent
	base.AccentHover = t.Accent
	base.AccentPressed = t.Accent
	base.AccentText = t.AccentInk
	base.InactiveAccent = t.Surface2
	base.Danger = t.Bad
	base.Warning = t.Warn
	base.Success = t.Good
	base.Selection = t.AccentSoft
	base.Focus = t.Hair
	base.FocusRingWidth = 1.5
	base.FocusRingOffset = 0
	base.Inverse = t.Ink
	base.InverseText = t.Canvas
	base.Radius = 10
	base.Spacing = 4
	base.FontSize = 13
	base.TooltipDelay = 120 * time.Millisecond
	return base
}
