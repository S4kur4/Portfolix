package views

import (
	"time"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/S4kur4/Portfolix/internal/ui/sheets"
	"github.com/egoist/mygo/ui"
)

// MainWindowView renders the complete Portfolix v0.2.0 main window:
// Unified 56px Toolbar (traffic light clearance + sliding capsule nav + refresh/settings) + Active Page + Modal Sheets + Toast.
func MainWindowView(c *ui.Context, s *app.State) {
	t := s.Tokens()
	c.SetTheme(t.ToUITheme())

	// Global keyboard shortcuts (⌘, opens Settings; ⌘R refreshes quotes; F1 toggles voice input).
	if c.Shortcut(ui.Cmd, ui.KeyComma) && s.OnOpenSettings != nil {
		s.OnOpenSettings()
	}
	if c.Shortcut(ui.Cmd, ui.KeyR) {
		s.RefreshAllQuotes()
	}
	if c.Shortcut(0, ui.KeyF1) && s.ActiveTab == app.TabAI && s.OnToggleVoiceInput != nil {
		s.OnToggleVoiceInput()
	}

	now := time.Now()
	empty := len(s.Positions) == 0
	perf := analytics.ComputePerformanceSeries(s.Snapshots, s.DailyProfits, s.Range, now)
	var ddPtr *float64
	if len(perf.ProfitSeriesCNY) > 0 {
		v := perf.MaxDrawdownPct
		ddPtr = &v
	}
	guards := domain.EvaluateAllGuardrails(s.Positions, s.RiskProfile, ddPtr)
	riskHealth := domain.PortfolioRiskHealth(guards, s.RiskProfile, s.RiskDirty, empty, now)

	// Always reserve >= 108px on the left so macOS native traffic lights (x: 28..80) have >= 32px clearance.
	bar := c.TitleBar()
	leftPad := max(bar.Right+32, float32(108))

	ui.Column(c).Fill().Background(t.Canvas).Children(func() {
		// ================= UNIFIED 56px TOOLBAR =================
		ui.Row(c).Height(56).FillWidth().Padding(0, 28, 0, leftPad).AlignItems(ui.Center).Justify(ui.SpaceBetween).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Background(t.Canvas).DragWindow().Children(func() {
			// Left: Unified capsule track containing all 4 full-name navigation tabs + continuous sliding pill
			tabs := []struct {
				id    app.MainTab
				label string
			}{
				{app.TabOverview, i18n.T(s.Language, "资产总览", "Overview")},
				{app.TabPositions, i18n.T(s.Language, "持仓明细", "Holdings")},
				{app.TabAI, i18n.T(s.Language, "AI 投研", "AI Insights")},
				{app.TabRisk, i18n.T(s.Language, "风险偏好", "Risk Profile")},
			}
			activeIdx := 0
			for i, tb := range tabs {
				if s.ActiveTab == tb.id {
					activeIdx = i
				}
			}

			tabBtns := make([]ui.Element, len(tabs))
			track := ui.Row(c.Key("main-tab-track")).Padding(3).Radius(999).Background(t.Surface2).Gap(2).AlignItems(ui.Center)
			track.Children(func() {
				for i, tb := range tabs {
					active := i == activeIdx
					fg := t.Ink2
					if active {
						fg = t.AccentInk
					}
					btn := ui.ButtonBase(c.Key("nav-"+string(tb.id))).Height(28).Padding(0, 16).Radius(999).
						Background(ui.Transparent).AlignItems(ui.Center).Gap(6).Cursor(ui.CursorPointer)
					if !active && btn.Hovered() {
						fg = t.Ink
					}
					// P1-B: Constant FontWeight(550) across active/inactive states prevents 1px track jitter.
					btn.Children(func() {
						ui.Text(c, tb.label).FontSize(13).FontWeight(550).TextColor(fg).SingleLine()
						if tb.id == app.TabRisk {
							dotCol := t.Good
							switch riskHealth {
							case "warn":
								dotCol = t.Warn
							case "bad":
								dotCol = t.Bad
							case "mute":
								dotCol = t.Mute
							}
							if active {
								dotCol = t.AccentInk
							}
							ui.Box(c).Size(6, 6).Radius(3).Background(dotCol)
						}
					})
					tabBtns[i] = btn
					if btn.Clicked() {
						s.SwitchMainTab(tb.id, false)
					}
				}
			})

			tbBounds := track.Bounds()
			actBounds := tabBtns[activeIdx].Bounds()
			if tbBounds.W > 0 && actBounds.W > 0 {
				relX := actBounds.X - tbBounds.X
				var ax, aw float32
				if s.ReducedMotion {
					ax, aw = relX, actBounds.W
				} else {
					ax = track.AnimateTo("navx", relX, components.MotionAnim(false))
					aw = track.AnimateTo("navw", actBounds.W, components.MotionAnim(false))
				}
				track.Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, t.Surface2, r.H/2)
					p.Fill(ui.Rect{X: r.X + ax, Y: r.Y + 3, W: aw, H: 28}, t.Accent, 14)
				})
			} else {
				tabBtns[activeIdx].Background(t.Accent)
				c.AnimationFrame()
			}

			// Right: Demo Badge (subtle) + Quote Refresh Pill (green dot + relative time) + Settings Pill (⌘,)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if s.DemoMode {
					demoBtn := ui.ButtonBase(c.Key("tb-demo-pill")).Height(28).Padding(0, 12).Radius(999).
						Background(t.AccentSoft).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
					demoBtn.Children(func() {
						ui.Text(c, i18n.T(s.Language, "演示模式", "Demo")).FontSize(12).FontWeight(500).TextColor(t.AccentText).SingleLine()
					})
					if demoBtn.Clicked() {
						s.DemoToastUntil = time.Time{}
						s.ToastUntil = time.Time{}
						s.ActiveSheet = app.SheetDemoIntercept
					}
				}

				refBtn := ui.ButtonBase(c.Key("tb-refresh")).Height(28).Padding(0, 12).Radius(999).
					Background(t.Surface2).AlignItems(ui.Center).Gap(7).
					Label(i18n.T(s.Language, "刷新行情", "Refresh Quotes")).Cursor(ui.CursorPointer)
				if refBtn.Hovered() {
					refBtn.Background(t.MenuHover)
				}
				components.ThemedTooltip(c, refBtn, i18n.T(s.Language, "点击刷新最新行情 (⌘R)", "Refresh quotes (⌘R)"), 200, t)
				refBtn.Children(func() {
					lbl := s.RefreshLabel
					synced := s.DemoMode || lbl != ""
					if empty {
						lbl = i18n.T(s.Language, "未同步", "Not synced")
						synced = false
					} else if lbl == "" {
						if s.DemoMode {
							lbl = i18n.T(s.Language, "3 分钟前", "3m ago")
						} else {
							lbl = i18n.T(s.Language, "未同步", "Not synced")
						}
					}
					dotCol := t.Good
					if !synced {
						dotCol = t.Mute
					}
					if s.Refreshing {
						components.VectorIconSpin(c, "tb-ref-spin", components.IconRefresh, 12, 2.0, t.AccentText, true, s.ReducedMotion)
					} else {
						ui.Box(c).Size(6, 6).Radius(3).Background(dotCol)
					}
					ui.Text(c, lbl).FontSize(12.5).FontWeight(450).FontFeatures("tnum").TextColor(t.Ink2).SingleLine()
				})
				if refBtn.Clicked() {
					s.RefreshAllQuotes()
				}

				setBtn := ui.ButtonBase(c.Key("tb-settings")).Height(28).Padding(0, 12).Radius(999).
					Background(t.Surface2).AlignItems(ui.Center).Gap(6).
					Label(i18n.T(s.Language, "设置", "Settings")).Cursor(ui.CursorPointer)
				if setBtn.Hovered() {
					setBtn.Background(t.MenuHover)
				}
				components.ThemedTooltip(c, setBtn, i18n.T(s.Language, "设置 (⌘,)", "Settings (⌘,)"), 160, t)
				setBtn.Children(func() {
					components.VectorIcon(c, components.IconSettings, 13.5, 1.9, t.Ink2)
					ui.Text(c, i18n.T(s.Language, "设置", "Settings")).FontSize(12.5).FontWeight(450).TextColor(t.Ink2).SingleLine()
				})
				if setBtn.Clicked() && s.OnOpenSettings != nil {
					s.OnOpenSettings()
				}
			})
		})

		// ================= MAIN PAGE VIEWPORT (0ms instant switch per §7; top capsule slide is sole focus) =================
		ui.Box(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
			switch s.ActiveTab {
			case app.TabOverview:
				OverviewView(c, s, t)
			case app.TabPositions:
				PositionsView(c, s, t)
			case app.TabAI:
				AIInsightsView(c, s, t)
			case app.TabRisk:
				RiskProfileView(c, s, t)
			}
		})
	})

	// Active Modal Sheet (15 sheets with soft translucent backdrop)
	sheets.RenderActiveSheet(c, s, t)

	// §10.9 S-2: Unified inverted pure-hint bottom Toast (high-contrast Ink bg + Canvas text, no dot, no button,
	// pointer-events: none, 160ms in-place scale(0.94->1)+opacity with zero translateY vertical float).
	var toastMsg string
	var toastUntil time.Time
	toastNow := c.Now()
	if s.DemoMode && s.DemoToastMsg != "" && toastNow.Before(s.DemoToastUntil) {
		toastMsg = s.DemoToastMsg
		toastUntil = s.DemoToastUntil
	} else if s.ToastMessage != "" && toastNow.Before(s.ToastUntil) {
		toastMsg = s.ToastMessage
		toastUntil = s.ToastUntil
	}
	if toastMsg != "" {
		c.AnimationFrame()
		shadowA := float32(0.24)
		if t.Dark {
			shadowA = 0.48
		}
		// Compute smooth 160ms fade-out near expiration
		rem := toastUntil.Sub(toastNow)
		outAlpha := float32(1.0)
		if rem < 160*time.Millisecond {
			outAlpha = max(0, float32(rem)/float32(160*time.Millisecond))
		}
		ui.Overlay(c, func() {
			ui.Box(c).Fill().AlignItems(ui.Center).Justify(ui.End).Padding(0, 0, 18, 0).IgnoreInput(true).Children(func() {
				toast := ui.Row(c.Key("app-toast-pill")).Height(36).Padding(0, 16).Radius(999).
					Background(t.Ink).
					Shadow(0, 10, 28, -8, ui.RGBA(0, 0, 0, shadowA)).
					AlignItems(ui.Center).Justify(ui.Center).IgnoreInput(true)
				if !s.ReducedMotion {
					tp := toast.AnimateTo("toast-in", 1, ui.Animation{Duration: 160 * time.Millisecond, Ease: components.StandardEase})
					sc := float32(0.94 + 0.06*tp)
					toast.Opacity(tp*outAlpha).Scale(sc, sc)
				} else {
					toast.Opacity(outAlpha)
				}
				toast.Children(func() {
					ui.Text(c, toastMsg).FontSize(12).FontWeight(500).TextColor(t.Canvas).SingleLine()
				})
			})
		})
	}
}
