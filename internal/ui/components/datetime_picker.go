package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
)

// DateTimePickerState holds the popover open flag and draft calendar/time selection for DateTimePicker (§10.11 NEW-1).
type DateTimePickerState struct {
	Open      bool
	ViewYear  int
	ViewMonth time.Month
	SelYear   int
	SelMonth  time.Month
	SelDay    int
	Hour      int
	Minute    int
}

// CalendarCell represents one day slot inside the 7-column calendar month grid.
type CalendarCell struct {
	Day      int
	InMonth  bool
	IsToday  bool
	IsFuture bool
}

// ParseDateTimeValue parses "YYYY-MM-DD HH:mm" (or RFC3339 / date-only) with safe fallback to now.
func ParseDateTimeValue(raw string, fallback time.Time) time.Time {
	s := strings.TrimSpace(raw)
	loc := fallback.Location()
	if loc == nil {
		loc = time.Local
	}
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02 15:04:05", time.RFC3339, "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			if layout == "2006-01-02" {
				return time.Date(t.Year(), t.Month(), t.Day(), fallback.Hour(), fallback.Minute(), 0, 0, loc)
			}
			return t
		}
	}
	return fallback
}

// FormatDateTimeValue formats a timestamp in Portfolix's canonical "YYYY-MM-DD HH:mm" format.
func FormatDateTimeValue(t time.Time) string {
	return t.Format("2006-01-02 15:04")
}

// ClampDateTimeToNow ensures selected trade/transfer timestamps cannot exceed current local time.
func ClampDateTimeToNow(t, now time.Time) time.Time {
	if t.After(now) {
		return now
	}
	return t
}

// BuildMonthCalendarCells returns a 7-column-aligned grid of day slots for (year, month),
// flagging today and disabling any calendar date strictly after today's local date.
func BuildMonthCalendarCells(year int, month time.Month, now time.Time) []CalendarCell {
	loc := now.Location()
	if loc == nil {
		loc = time.Local
	}
	todayDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	first := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	nextMonth := first.AddDate(0, 1, 0)
	daysInMonth := int(nextMonth.Sub(first).Hours() / 24)
	lead := int(first.Weekday()) // 0=Sun..6=Sat

	total := lead + daysInMonth
	if rem := total % 7; rem != 0 {
		total += 7 - rem
	}
	cells := make([]CalendarCell, total)
	for d := 1; d <= daysInMonth; d++ {
		dt := time.Date(year, month, d, 0, 0, 0, 0, loc)
		cells[lead+d-1] = CalendarCell{
			Day:      d,
			InMonth:  true,
			IsToday:  dt.Equal(todayDate),
			IsFuture: dt.After(todayDate),
		}
	}
	return cells
}

// SyncFromString initializes the picker draft from a formatted string value.
func (st *DateTimePickerState) SyncFromString(raw string, now time.Time) {
	t := ClampDateTimeToNow(ParseDateTimeValue(raw, now), now)
	st.ViewYear = t.Year()
	st.ViewMonth = t.Month()
	st.SelYear = t.Year()
	st.SelMonth = t.Month()
	st.SelDay = t.Day()
	st.Hour = t.Hour()
	st.Minute = t.Minute()
}

// SelectedTime returns the currently selected draft timestamp clamped to now.
func (st *DateTimePickerState) SelectedTime(now time.Time) time.Time {
	loc := now.Location()
	if loc == nil {
		loc = time.Local
	}
	if st.SelYear == 0 {
		return now
	}
	t := time.Date(st.SelYear, st.SelMonth, st.SelDay, st.Hour, st.Minute, 0, 0, loc)
	return ClampDateTimeToNow(t, now)
}

// DateTimePicker renders Portfolix's App-style Date & Time Picker (§10.11 NEW-1):
// 36px rounded-[10px] trigger with monospace YYYY-MM-DD HH:mm + 14px calendar icon,
// opening a viewport-level PopoverBase (292px wide) with month navigation, future-date blocking,
// HH:MM steppers, "此刻" shortcut, and compact 26px "确定" button.
func DateTimePicker(
	c *ui.Context,
	key, label string,
	value *string,
	st *DateTimePickerState,
	isEN bool,
	now time.Time,
	t theme.Tokens,
) bool {
	if st == nil {
		return false
	}
	changed := false
	displayVal := strings.TrimSpace(*value)
	if displayVal == "" {
		displayVal = FormatDateTimeValue(now)
		*value = displayVal
	}

	ui.Column(c).Gap(6).FillWidth().Children(func() {
		if label != "" {
			ui.Text(c, label).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
		}
		borderCol := t.Hair
		if st.Open {
			borderCol = t.Accent
		}
		trigger := ui.ButtonBase(c.Key(key+"-trig")).Height(36).FillWidth().Padding(0, 12).Radius(10).
			Background(t.Card).BorderWidth(1).BorderColor(borderCol).Label(label).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Cursor(ui.CursorPointer)
		if trigger.Hovered() && !st.Open {
			trigger.BorderColor(t.Mute)
		}
		trigger.Children(func() {
			ui.Text(c, displayVal).Font("monospace").FontSize(12.5).FontWeight(500).FontFeatures("tnum").TextColor(t.Ink).SingleLine()
			VectorIcon(c, IconCalendar, 14, 1.8, t.Mute)
		})
		if trigger.Clicked() {
			if !st.Open {
				st.SyncFromString(*value, now)
			}
			st.Open = !st.Open
		}

		if st.Open && st.ViewYear == 0 {
			st.SyncFromString(*value, now)
		}

		shadowAlpha := float32(0.18)
		if t.Dark {
			shadowAlpha = 0.42
		}
		ui.PopoverBase(c.Key(key+"-pop"), trigger, &st.Open, func(panel ui.Element) {
			panel.Width(292).Padding(12, 14).Radius(12).Background(t.Card).
				BorderWidth(1).BorderColor(t.Hair).
				Shadow(0, 14, 34, -6, ui.RGBA(0, 0, 0, shadowAlpha))
			pProg := panel.AnimateTo("dtp-in", 1, ui.Animation{Duration: 150 * time.Millisecond, Ease: StandardEase})
			panel.Opacity(0.15 + 0.85*pProg).Scale(0.96+0.04*pProg, 0.96+0.04*pProg)
			panel.Children(func() {
				ui.Column(c).FillWidth().Gap(10).Children(func() {
			// 1. Month header: < 2026年 12月 >
			nextM := time.Date(st.ViewYear, st.ViewMonth, 1, 0, 0, 0, 0, now.Location()).AddDate(0, 1, 0)
			curMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			nextDisabled := nextM.After(curMonthStart)

			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				prevBtn := ui.ButtonBase(c.Key(key+"-mprev")).Size(24, 24).Radius(12).Background(t.Surface2).
					AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
				if prevBtn.Hovered() {
					prevBtn.Background(t.MenuHover)
				}
				prevBtn.Children(func() { VectorIcon(c, IconChevL, 12, 1.9, t.Ink2) })
				if prevBtn.Clicked() {
					pm := time.Date(st.ViewYear, st.ViewMonth, 1, 0, 0, 0, 0, now.Location()).AddDate(0, -1, 0)
					st.ViewYear = pm.Year()
					st.ViewMonth = pm.Month()
				}

				monthTitle := fmt.Sprintf("%d年 %d月", st.ViewYear, int(st.ViewMonth))
				if isEN {
					monthTitle = time.Date(st.ViewYear, st.ViewMonth, 1, 0, 0, 0, 0, time.UTC).Format("Jan 2006")
				}
				ui.Text(c, monthTitle).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink).SingleLine()

				nextCur := ui.CursorPointer
				if nextDisabled {
					nextCur = ui.CursorNotAllowed
				}
				nextBtn := ui.ButtonBase(c.Key(key+"-mnext")).Size(24, 24).Radius(12).Background(t.Surface2).
					AlignItems(ui.Center).Justify(ui.Center).Disabled(nextDisabled).Cursor(nextCur)
				if !nextDisabled && nextBtn.Hovered() {
					nextBtn.Background(t.MenuHover)
				}
				nextBtn.Children(func() {
					col := t.Ink2
					if nextDisabled {
						col = t.Inactive
					}
					VectorIcon(c, IconChevR, 12, 1.9, col)
				})
				if !nextDisabled && nextBtn.Clicked() {
					st.ViewYear = nextM.Year()
					st.ViewMonth = nextM.Month()
				}
			})

			// 2. Weekday headers
			weekdays := []string{"日", "一", "二", "三", "四", "五", "六"}
			if isEN {
				weekdays = []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}
			}
			ui.Row(c).FillWidth().Gap(2).Children(func() {
				for _, wd := range weekdays {
					ui.Box(c).Grow(1).Height(18).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						ui.Text(c, wd).FontSize(10.5).FontWeight(500).TextColor(t.Mute).SingleLine()
					})
				}
			})

			// 3. Calendar day grid (future dates disabled)
			cells := BuildMonthCalendarCells(st.ViewYear, st.ViewMonth, now)
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				for rowStart := 0; rowStart < len(cells); rowStart += 7 {
					ui.Row(c).FillWidth().Gap(2).Children(func() {
						for col := 0; col < 7; col++ {
							cell := cells[rowStart+col]
							if !cell.InMonth {
								ui.Box(c).Grow(1).Height(28)
								continue
							}
							isSel := st.SelYear == st.ViewYear && st.SelMonth == st.ViewMonth && st.SelDay == cell.Day
							bg := ui.Transparent
							fg := t.Ink
							fw := 450
							cur := ui.CursorPointer
							if cell.IsFuture {
								fg = t.Inactive
								cur = ui.CursorNotAllowed
							} else if isSel {
								bg = t.Accent
								fg = t.AccentInk
								fw = 600
							} else if cell.IsToday {
								bg = t.AccentSoft
								fg = t.AccentText
								fw = 600
							}
							btn := ui.ButtonBase(c.Key(fmt.Sprintf("%s-d-%d-%d-%d", key, st.ViewYear, int(st.ViewMonth), cell.Day))).
								Grow(1).Height(28).Radius(8).Background(bg).
								AlignItems(ui.Center).Justify(ui.Center).Disabled(cell.IsFuture).Cursor(cur)
							if !cell.IsFuture && !isSel && btn.Hovered() {
								btn.Background(t.MenuHover)
							}
							btn.Children(func() {
								ui.Textf(c, "%d", cell.Day).FontSize(12).FontWeight(fw).FontFeatures("tnum").TextColor(fg).SingleLine()
							})
							if !cell.IsFuture && btn.Clicked() {
								st.SelYear = st.ViewYear
								st.SelMonth = st.ViewMonth
								st.SelDay = cell.Day
								clamped := st.SelectedTime(now)
								st.Hour = clamped.Hour()
								st.Minute = clamped.Minute()
							}
						}
					})
				}
			})

			// 4. Time HH:MM steppers
			ui.Row(c).FillWidth().Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(t.Hair2).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				lbl := "时间 (本地)"
				if isEN {
					lbl = "Time (Local)"
				}
				ui.Text(c, lbl).FontSize(11.5).FontWeight(450).TextColor(t.Mute).SingleLine()

				stepNum := func(subKey string, val int, onDec, onInc func()) {
					ui.Row(c).Height(26).Radius(8).Background(t.Surface2).BorderWidth(1).BorderColor(t.Hair2).
						AlignItems(ui.Center).Padding(0, 2).Gap(2).Children(func() {
						dec := ui.ButtonBase(c.Key(subKey+"-dec")).Size(20, 22).Radius(6).Background(ui.Transparent).
							AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
						if dec.Hovered() {
							dec.Background(t.MenuHover)
						}
						dec.Children(func() { ui.Text(c, "−").FontSize(12).FontWeight(600).TextColor(t.Ink2).SingleLine() })
						if dec.Clicked() {
							onDec()
						}
						ui.Box(c).Width(24).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
							ui.Textf(c, "%02d", val).Font("monospace").FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink).SingleLine()
						})
						inc := ui.ButtonBase(c.Key(subKey+"-inc")).Size(20, 22).Radius(6).Background(ui.Transparent).
							AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
						if inc.Hovered() {
							inc.Background(t.MenuHover)
						}
						inc.Children(func() { ui.Text(c, "+").FontSize(12).FontWeight(600).TextColor(t.Ink2).SingleLine() })
						if inc.Clicked() {
							onInc()
						}
					})
				}

				ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
					stepNum(key+"-hh", st.Hour, func() {
						st.Hour = (st.Hour + 23) % 24
						clamped := st.SelectedTime(now)
						st.Hour, st.Minute = clamped.Hour(), clamped.Minute()
					}, func() {
						st.Hour = (st.Hour + 1) % 24
						clamped := st.SelectedTime(now)
						st.Hour, st.Minute = clamped.Hour(), clamped.Minute()
					})
					ui.Text(c, ":").FontSize(12.5).FontWeight(600).TextColor(t.Mute)
					stepNum(key+"-mm", st.Minute, func() {
						st.Minute = (st.Minute + 59) % 60
						clamped := st.SelectedTime(now)
						st.Hour, st.Minute = clamped.Hour(), clamped.Minute()
					}, func() {
						st.Minute = (st.Minute + 1) % 60
						clamped := st.SelectedTime(now)
						st.Hour, st.Minute = clamped.Hour(), clamped.Minute()
					})
				})
			})

			// 5. Footer: "此刻" (Now) + compact 26px "确定" (Done)
			ui.Row(c).FillWidth().Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(t.Hair2).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				nowLbl := "此刻"
				doneLbl := "确定"
				if isEN {
					nowLbl = "Now"
					doneLbl = "Done"
				}
				nowBtn := ui.ButtonBase(c.Key(key+"-now")).Height(26).Padding(0, 10).Radius(999).
					Background(ui.Transparent).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
				if nowBtn.Hovered() {
					nowBtn.Background(t.MenuHover)
				}
				nowBtn.Children(func() {
					ui.Text(c, nowLbl).FontSize(11.5).FontWeight(500).TextColor(t.AccentText).SingleLine()
				})
				if nowBtn.Clicked() {
					st.SyncFromString(FormatDateTimeValue(now), now)
					*value = FormatDateTimeValue(now)
					st.Open = false
					changed = true
				}

				okBtn := ui.ButtonBase(c.Key(key+"-ok")).Height(26).Padding(0, 14).Radius(999).
					Background(t.Accent).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
				okBtn.Children(func() {
					ui.Text(c, doneLbl).FontSize(11.5).FontWeight(600).TextColor(t.AccentInk).SingleLine()
				})
				if okBtn.Clicked() {
					*value = FormatDateTimeValue(st.SelectedTime(now))
					st.Open = false
					changed = true
				}
			})
				})
			})
		})
	})

	return changed
}
