package components_test

import (
	"testing"

	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/egoist/mygo/ui"
)

func TestDiffOnlyOdometerPlan(t *testing.T) {
	// 1. ¥0.00 -> $0.00: zero digit changes!
	plans, changed := components.BuildOdometerPlan("¥0.00", "$0.00")
	if changed != 0 {
		t.Fatalf("expected 0 changed digits for ¥0.00 -> $0.00, got %d (%+v)", changed, plans)
	}

	// 2. +$2,364.09 -> +$2,384.09: ONLY tens digit (6 -> 8) rolls!
	plans, changed = components.BuildOdometerPlan("+$2,364.09", "+$2,384.09")
	if changed != 1 {
		t.Fatalf("expected exactly 1 changed digit for +$2,364.09 -> +$2,384.09, got %d", changed)
	}
	// Index of '8' in "+$2,384.09" is 5
	runes := []rune("+$2,384.09")
	for i, pl := range plans {
		if i == 5 {
			if !pl.IsChanged() {
				t.Fatalf("expected rune %q at index 5 to roll", runes[i])
			}
		} else if pl.IsChanged() {
			t.Fatalf("expected rune %q at index %d to stay strictly static", runes[i], i)
		}
	}

	// 3. ¥1,031,133.99 -> $151,798.95: thousands '1' and tenths '9' remain strictly static!
	plans, changed = components.BuildOdometerPlan("¥1,031,133.99", "$151,798.95")
	// "$151,798.95": indices 0='$', 1='1'(ch), 2='5'(ch), 3='1'(static vs 1), 4=',', 5='7'(ch), 6='9'(ch), 7='8'(ch), 8='.', 9='9'(static vs 9), 10='5'(ch)
	if changed != 6 {
		t.Fatalf("expected 6 changed digits for ¥1,031,133.99 -> $151,798.95, got %d", changed)
	}
	if plans[3].IsChanged() {
		t.Fatalf("expected thousands digit '1' to stay static")
	}
	if plans[9].IsChanged() {
		t.Fatalf("expected tenths digit '9' to stay static")
	}
}

func TestPillButtonOpticalCentering(t *testing.T) {
	tk := theme.Resolve(theme.PaletteAmethyst, true, theme.PnLRedUp, false)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(tk.Canvas).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			components.PrimaryPillButton(c, "btn-test", "确认套用", tk, false)
		})
	}, 200, 80)
	tt.Frame()
	img := tt.Image()
	// Find button bounding box (accent purple pixels) and text ink bounding box (white pixels)
	btnMinY, btnMaxY := 999, -1
	inkMinY, inkMaxY := 999, -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := r>>8, g>>8, b>>8
			// Button accent purple is roughly (139, 118, 255)
			if b8 > 160 && r8 > 80 {
				if y < btnMinY {
					btnMinY = y
				}
				if y > btnMaxY {
					btnMaxY = y
				}
			}
			// White text ink inside button
			if r8 > 220 && g8 > 220 && b8 > 220 {
				if y < inkMinY {
					inkMinY = y
				}
				if y > inkMaxY {
					inkMaxY = y
				}
			}
		}
	}
	topMargin := inkMinY - btnMinY
	botMargin := btnMaxY - inkMaxY
	t.Logf("PrimaryPillButton (34px): btnY=[%d..%d] inkY=[%d..%d] topMargin=%d botMargin=%d delta=%d",
		btnMinY, btnMaxY, inkMinY, inkMaxY, topMargin, botMargin, topMargin-botMargin)
	if topMargin-botMargin > 1 || botMargin-topMargin > 1 {
		t.Fatalf("PrimaryPillButton text not optically centered: top=%d bot=%d", topMargin, botMargin)
	}
}

func TestFormFieldWithErrorClickAndType(t *testing.T) {
	tk := theme.Resolve(theme.PaletteAmethyst, true, theme.PnLRedUp, false)
	val := ""
	errMsg := "请输入持有份额"
	focused := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(20).Background(tk.Canvas).Children(func() {
			if components.FormFieldWithError(c, "test-qty", "份额", &val, "0", "", errMsg, func() { focused = true }, tk) {
				if val != "" {
					errMsg = ""
				}
			}
		})
	}, 300, 120)
	tt.Frame()
	// Click near top-middle of the 36px field (label is ~15px + 6px gap + 20px pad = y=41..77, center y=59, top inside box y=45)
	tt.ClickAt(120, 45)
	tt.Frame()
	tt.Type("10")
	tt.Frame()
	t.Logf("After click at y=45 (top third of 36px field): val=%q focused=%v err=%q", val, focused, errMsg)
	if val != "10" {
		// Try dead center y=59
		tt.ClickAt(120, 59)
		tt.Frame()
		tt.Type("10")
		tt.Frame()
		t.Logf("After click at y=59 (dead center): val=%q focused=%v err=%q", val, focused, errMsg)
		t.Fatalf("clicking top third of 36px FormFieldWithError did NOT focus TextInputBase! (val at center=%q)", val)
	}
}
