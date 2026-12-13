package components

import (
	"testing"
	"time"

	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
)

func TestDateTimePickerParseFormatAndFutureBlocking(t *testing.T) {
	now := time.Date(2026, 12, 6, 17, 30, 0, 0, time.Local)

	parsed := ParseDateTimeValue("2026-12-03 09:15", now)
	if got := FormatDateTimeValue(parsed); got != "2026-12-03 09:15" {
		t.Fatalf("expected 2026-12-03 09:15, got %q", got)
	}

	// Invalid input safely falls back to now.
	if got := FormatDateTimeValue(ParseDateTimeValue("not-a-date", now)); got != "2026-12-06 17:30" {
		t.Fatalf("expected fallback to now, got %q", got)
	}

	// Future timestamp is clamped to now.
	future := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)
	if got := ClampDateTimeToNow(future, now); !got.Equal(now) {
		t.Fatalf("expected future time to clamp to now, got %v", got)
	}

	// Calendar grid marks today (Dec 6) and disables all future days (Dec 7..31).
	cells := BuildMonthCalendarCells(2026, time.December, now)
	if len(cells)%7 != 0 || len(cells) < 35 {
		t.Fatalf("expected week-aligned calendar grid, got %d cells", len(cells))
	}
	foundToday, futureCnt, pastCnt := false, 0, 0
	for _, cell := range cells {
		if !cell.InMonth {
			continue
		}
		if cell.Day == 6 {
			foundToday = true
			if !cell.IsToday || cell.IsFuture {
				t.Fatalf("Dec 6 should be today and non-future: %+v", cell)
			}
		} else if cell.Day > 6 {
			if !cell.IsFuture {
				t.Fatalf("Dec %d should be marked future", cell.Day)
			}
			futureCnt++
		} else {
			if cell.IsFuture || cell.IsToday {
				t.Fatalf("Dec %d should be past day: %+v", cell.Day, cell)
			}
			pastCnt++
		}
	}
	if !foundToday || futureCnt != 25 || pastCnt != 5 {
		t.Fatalf("unexpected Dec 2026 calendar counts: today=%v past=%d future=%d", foundToday, pastCnt, futureCnt)
	}
}

func TestDateTimePickerInteractivePopover(t *testing.T) {
	now := time.Date(2026, 12, 6, 17, 30, 0, 0, time.Local)
	tok := theme.Resolve(theme.PaletteAmethyst, false, theme.PnLRedUp, true)
	val := "2026-12-06 14:20"
	var st DateTimePickerState

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(24).Background(tok.Canvas).Children(func() {
			ui.Box(c).Width(240).Children(func() {
				DateTimePicker(c, "test-dtp", "成交时间", &val, &st, false, now, tok)
			})
		})
	}, 640, 520)

	tt.Frame()
	if st.Open {
		t.Fatalf("picker should start closed")
	}
	// Click trigger to open popover
	if err := tt.Click("2026-12-06 14:20"); err != nil {
		t.Fatalf("failed clicking DateTimePicker trigger: %v", err)
	}
	tt.Frame()
	if !st.Open {
		t.Fatalf("expected DateTimePicker popover to open on trigger click")
	}
	if !tt.HasText("2026年 12月") || !tt.HasText("此刻") || !tt.HasText("确定") {
		t.Fatalf("expected DateTimePicker popover month header, 此刻, and 确定 controls")
	}

	// Clicking a future day (Dec 20) MUST NOT change selected day.
	_ = tt.Click("20")
	tt.Frame()
	if st.SelDay != 6 {
		t.Fatalf("expected future day 20 to be blocked, got SelDay=%d", st.SelDay)
	}

	// Clicking a valid past day (Dec 5) + clicking 确定 commits "2026-12-05 14:20".
	if err := tt.Click("5"); err != nil {
		t.Fatalf("failed clicking valid past day 5: %v", err)
	}
	tt.Frame()
	if st.SelDay != 5 {
		t.Fatalf("expected SelDay=5, got %d", st.SelDay)
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatalf("failed clicking 确定: %v", err)
	}
	tt.Frame()
	if st.Open {
		t.Fatalf("expected popover to close on 确定")
	}
	if val != "2026-12-05 14:20" {
		t.Fatalf("expected committed value 2026-12-05 14:20, got %q", val)
	}

	// Re-open and click 此刻 -> resets immediately to now.
	if err := tt.Click("2026-12-05 14:20"); err != nil {
		t.Fatalf("failed reopening trigger: %v", err)
	}
	tt.Frame()
	if err := tt.Click("此刻"); err != nil {
		t.Fatalf("failed clicking 此刻: %v", err)
	}
	tt.Frame()
	if val != "2026-12-06 17:30" || st.Open {
		t.Fatalf("expected 此刻 to set now and close popover, got val=%q open=%v", val, st.Open)
	}
}

func TestFormFieldErrorClearanceAndActionPill(t *testing.T) {
	tok := theme.Resolve(theme.PaletteAmethyst, true, theme.PnLRedUp, true)
	sym := ""
	qty := ""
	sellAllClicked := false

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Gap(12).Background(tok.Canvas).Children(func() {
			// P3-1: Narrow 150px field with long placeholder + active error badge '!'
			ui.Box(c).Width(150).Children(func() {
				FormFieldWithError(c, "narrow-sym", "代码", &sym, "CNY / USD / HKD", "", "请输入代码", nil, tok)
			})
			// NEW-3: Inline clickable action pill ("全部卖出")
			ui.Box(c).Width(240).Children(func() {
				_, act := FormFieldWithAction(c, "sell-qty", "卖出份额", &qty, "100", "", "全部卖出", "", nil, tok)
				if act {
					sellAllClicked = true
					qty = "100"
				}
			})
		})
	}, 480, 260)

	tt.Frame()
	if !tt.HasText("!") {
		t.Fatalf("expected error badge '!' in narrow FormFieldWithError")
	}
	if err := tt.Click("全部卖出"); err != nil {
		t.Fatalf("failed clicking inline 全部卖出 action pill: %v", err)
	}
	tt.Frame()
	if !sellAllClicked || qty != "100" {
		t.Fatalf("expected 全部卖出 pill click to set qty=100, got clicked=%v qty=%q", sellAllClicked, qty)
	}
}
