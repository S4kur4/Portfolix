package views

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/charts"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/egoist/mygo/ui"
	"github.com/shopspring/decimal"
)

// OverviewView renders the Portfolix v0.2.0 Swiss Precision 3-Row Dashboard.
// At width > 980px (standard 1120×760 & wide 1320×820), it locks all 3 rows (304 + 172 + 228 = 704px) with zero scroll.
// At width <= 980px (narrow 920×680), it reflows cleanly and unlocks vertical scroll.
func OverviewView(c *ui.Context, s *app.State, t theme.Tokens) {
	now := time.Now()
	empty := len(s.Positions) == 0
	sum := analytics.ComputePortfolioSummary(s.Positions, s.Trades, s.Closures)
	snaps := s.Snapshots
	if !empty && len(snaps) == 0 {
		snaps = []domain.PortfolioSnapshot{{
			Date:           now.Format("2006-01-02"),
			TotalValueCNY:  sum.TotalValueCNY,
			TotalCostCNY:   sum.TotalCostCNY,
			TotalProfitCNY: sum.UnrealizedProfitCNY,
			CostKnown:      sum.CostKnown,
		}}
	}
	perf := analytics.ComputePerformanceSeries(snaps, s.DailyProfits, s.Range, now)
	trend30 := analytics.Compute30DayTrend(s.Snapshots, now)
	calMonths := analytics.ComputeCalendarMonths(s.DailyProfits, now)
	if s.CalMonthIdx >= len(calMonths) {
		s.CalMonthIdx = max(0, len(calMonths)-1)
	}
	ddVal := perf.MaxDrawdownPct
	var ddPtr *float64
	if len(perf.ProfitSeriesCNY) > 0 {
		ddPtr = &ddVal
	}
	guards := domain.EvaluateAllGuardrails(s.Positions, s.RiskProfile, ddPtr)

	winW, winH := c.Size()
	// R4-5: Immediately trigger a follow-up layout settle frame when window dimensions change
	// so adaptive row heights and Risk/Holdings row counts expand on the very first resize frame.
	if s.LastOvW != winW || s.LastOvH != winH {
		s.LastOvW = winW
		s.LastOvH = winH
		c.AnimationFrame()
	}
	narrow := winW <= 980

	// 改造 2: Adaptive 3-row height distribution (baseline 304 + 172 + 228 = 704px at 760px window height).
	// Extra height distributes by 0.2 : 0.8 : 1.0 (0.10 / 0.40 / 0.50) prioritizing Row 2 (Risk) and Row 3 (Holdings).
	availH := max(float32(624), winH-56)
	extraH := availH - 704
	var row1H, row2H, row3H float32
	if extraH >= 0 {
		row1H = float32(math.Round(304 + float64(extraH)*0.10))
		row2H = float32(math.Round(172 + float64(extraH)*0.40))
		row3H = availH - row1H - row2H
	} else {
		row1H = max(276, float32(math.Round(304+float64(extraH)*0.30)))
		row2H = max(148, float32(math.Round(172+float64(extraH)*0.30)))
		row3H = max(180, availH-row1H-row2H)
	}
	if narrow {
		row1H, row2H, row3H = 270, 164, 220
	}

	// Adaptive capacities matching Design Spec §4 formulas:
	// Risk Guardrails: cap = clamp(floor((listH + 6) / 25), 3, 6) -> 4 at 760px, 6 at 860px+
	riskListH := row2H - 40 - 16 - 12
	riskCap := int(math.Floor(float64(riskListH+6) / 25.0))
	if riskCap < 3 {
		riskCap = 3
	} else if riskCap > 6 {
		riskCap = 6
	}
	// Top Holdings: cap = clamp(floor((listH + 5) / 27), 3, total) -> 5 at 760px, 7-8 at 880px
	posListH := row3H - 32 - 16 - 12 - 16 - 4
	posCap := int(math.Floor(float64(posListH+5) / 27.0))
	if posCap < 3 {
		posCap = 3
	}

	renderRows := func() {
		// ================= ROW 1: HERO (adaptive 304px+) =================
		renderHeroLeft := func() {
			// 改造 3 (§4): Padding 16 / 28 / 24 / 28; buttons sit flush above 24px bottom pad; extra height goes between top & bottom groups.
			ui.Column(c).Fill().Padding(16, 28, 24, 28).Justify(ui.SpaceBetween).Children(func() {
				// Top group: Title -> 10px -> Total Value (42px) -> 14px -> Today's P&L -> 8px -> Cost & Cash
				ui.Column(c).Children(func() {
					ui.Text(c, i18n.T(s.Language, "组合总值", "Portfolio Value")).FontSize(12).FontWeight(450).TextColor(t.Mute)

					totalText := domain.FormatCNY(decimal.Zero, s.Currency, false, 2, false)
					if !empty {
						totalText = domain.FormatCNY(sum.TotalValueCNY, s.Currency, false, 2, false)
					}
					valSize := float32(42)
					if narrow {
						valSize = 36
					}
					ui.Box(c).Padding(10, 0, 0, 0).Children(func() {
						components.OdometerText(c, "ov-hero-total", totalText, valSize, 700, -1.0, t.Ink, s.ReducedMotion)
					})

					// Today's P&L (14px below total, no parentheses around rate!)
					ui.Row(c).Padding(14, 0, 0, 0).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, i18n.T(s.Language, "今日盈亏", "Today's P&L")).FontSize(12).TextColor(t.Mute)
						if empty {
							ui.Text(c, "—").FontSize(13.5).FontWeight(600).TextColor(t.Mute)
						} else {
							todayCol := t.Mute
							if sum.TodayProfitCNY.IsPositive() {
								todayCol = t.Up
							} else if sum.TodayProfitCNY.IsNegative() {
								todayCol = t.Down
							}
							components.OdometerText(c, "ov-hero-today", domain.FormatCNY(sum.TodayProfitCNY, s.Currency, true, 2, false), 13.5, 600, 0, todayCol, s.ReducedMotion)
							ui.Text(c, domain.FormatPercent(sum.TodayRatePct, true, 2)).
								FontSize(13.5).FontWeight(500).FontFeatures("tnum").TextColor(todayCol).SingleLine()
						}
					})

					// Inline single-row Cost & Cash (8px below Today's P&L)
					ui.Row(c).Padding(8, 0, 0, 0).Gap(20).AlignItems(ui.Center).Children(func() {
						costTxt := "—"
						if !empty && sum.CostKnown {
							costTxt = domain.FormatCNY(sum.TotalCostCNY, s.Currency, false, 0, false)
						}
						cashTxt := domain.FormatCNY(decimal.Zero, s.Currency, false, 0, false)
						if !empty {
							cashTxt = domain.FormatCNY(sum.CashCNY, s.Currency, false, 0, false)
						}
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							ui.Text(c, i18n.T(s.Language, "持仓成本", "Cost")).FontSize(12).TextColor(t.Mute)
							components.OdometerText(c, "ov-hero-cost", costTxt, 12, 500, 0, t.Ink2, s.ReducedMotion)
						})
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							ui.Text(c, i18n.T(s.Language, "现金", "Cash")).FontSize(12).TextColor(t.Mute)
							components.OdometerText(c, "ov-hero-cash", cashTxt, 12, 500, 0, t.Ink2, s.ReducedMotion)
						})
					})
				})

				// Bottom group: Unrealized % + 30-day bars -> 20px -> 34px CTA buttons (flush above 24px bottom pad)
				ui.Column(c).Gap(20).FillWidth().Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(12).Children(func() {
						// +7.28% with "当前浮盈" aligned to its right on baseline
						ui.Row(c).Gap(8).AlignItems(ui.End).Children(func() {
							rateTxt := "0.00%"
							rateCol := t.Mute
							unrealLbl := i18n.T(s.Language, "当前浮盈", "Unrealized")
							if !empty && sum.CostKnown {
								rateTxt = domain.FormatPercent(sum.UnrealizedRatePct, true, 2)
								if sum.UnrealizedRatePct.IsPositive() {
									rateCol = t.Up
								} else if sum.UnrealizedRatePct.IsNegative() {
									rateCol = t.Down
									unrealLbl = i18n.T(s.Language, "当前浮亏", "Unrealized")
								}
							}
							ui.Text(c, rateTxt).FontSize(34).FontWeight(700).LetterSpacing(-0.8).FontFeatures("tnum").TextColor(rateCol).SingleLine()
							ui.Box(c).Padding(0, 0, 4, 0).Children(func() {
								ui.Text(c, unrealLbl).FontSize(12).TextColor(t.Mute).SingleLine()
							})
						})

						// Right-aligned 30-day real calendar bar sparkline (bars strictly 144px wide, 24px tall)
						ui.Column(c).MinWidth(144).AlignItems(ui.End).Gap(5).Children(func() {
							hoverIdx := s.Spark30State.HoverIndex
							if !empty && hoverIdx >= 0 && hoverIdx < len(trend30) && trend30[hoverIdx].HasData {
								// Neutral t.Ink highlight + explicit "总资产" label so portfolio value is never mistaken for P&L
								pt := trend30[hoverIdx]
								dateLbl := pt.LabelZH
								if s.Language == domain.LangEN {
									dateLbl = pt.LabelEN
								}
								ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
									ui.Text(c, dateLbl+" ·").FontSize(11).FontWeight(450).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
									ui.Text(c, i18n.T(s.Language, "总资产", "Value")).FontSize(11).FontWeight(450).TextColor(t.Mute).SingleLine()
									ui.Text(c, domain.FormatCNY(pt.ValueCNY, s.Currency, false, 0, true)).FontSize(11).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink).SingleLine()
								})
							} else {
								ui.Text(c, i18n.T(s.Language, "近 30 天总资产走势", "30-Day Value Trend")).FontSize(11).FontWeight(400).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
							}
							ui.Box(c).Width(144).Children(func() {
								charts.Sparkline30D(c, s.Spark30State, trend30, empty, t)
							})
						})
					})

					// Core Hero CTA buttons: 添加资产 + AI 诊断 (P0-4)
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						if components.PrimaryPillButton(c, "ov-hero-add", i18n.T(s.Language, "添加资产", "Add Holding"), t, false).Clicked() {
							s.OpenSheet(app.SheetEditor)
						}
						if components.OutlineAccentButton(c, "ov-hero-ai", i18n.T(s.Language, "AI 诊断", "AI Diagnosis"), t).Clicked() {
							s.SwitchMainTab(app.TabAI, false)
						}
					})
				})
			})
		}

		renderHeroRight := func() {
			// 改造 3 (§4): Padding 16 / 28 / 20 / 28, vertical gap 4px
			ui.Column(c).Fill().Padding(16, 28, 20, 28).Gap(4).AlignItems(ui.Stretch).Children(func() {
				// Top header: Title + HelpIcon + Hover readout + Sliding Range Tabs
				ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Text(c, i18n.T(s.Language, "收益与回撤", "Return & Drawdown")).FontSize(12).FontWeight(450).TextColor(t.Mute)
						components.HelpIcon(c, i18n.T(s.Language,
							"上部展示组合浮盈曲线（不受入金影响），下部展示相对历史峰值的回撤带，共享时间轴与悬停标尺。",
							"Upper curve shows cumulative unrealized P&L; lower curve tracks peak-to-trough drawdown."), t)
						if !empty && s.HeroChartState.HoverIndex >= 0 && s.HeroChartState.HoverIndex < len(perf.Dates) {
							// H-2 & NEW-2: Show Date · 浮盈/浮亏 (sign-colored bold) · 回撤 (t.Down bold) matching dual bands
							idx := s.HeroChartState.HoverIndex
							pnlVal := fromFloat32(perf.ProfitSeriesCNY[idx])
							pnlLbl := i18n.T(s.Language, "浮盈", "P&L")
							pnlCol := t.Mute
							if pnlVal.IsPositive() {
								pnlCol = t.Up
							} else if pnlVal.IsNegative() {
								pnlLbl = i18n.T(s.Language, "浮亏", "Loss")
								pnlCol = t.Down
							}
							ddVal := fromFloat32(perf.DrawdownCNY[idx])
							ddCol := t.Mute
							if ddVal.IsNegative() {
								ddCol = t.Down
							}
							ui.Row(c).Gap(6).AlignItems(ui.Center).Padding(0, 0, 0, 4).Children(func() {
								ui.Text(c, perf.Dates[idx]).FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
								ui.Text(c, "·").FontSize(11.5).TextColor(t.Mute)
								ui.Text(c, pnlLbl).FontSize(11.5).TextColor(t.Mute).SingleLine()
								ui.Text(c, domain.FormatCNY(pnlVal, s.Currency, true, 0, true)).FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(pnlCol).SingleLine()
								ui.Text(c, "·").FontSize(11.5).TextColor(t.Mute)
								ui.Text(c, i18n.T(s.Language, "回撤", "DD")).FontSize(11.5).TextColor(t.Mute).SingleLine()
								ui.Text(c, domain.FormatCNY(ddVal, s.Currency, false, 0, true)).FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(ddCol).SingleLine()
							})
						}
					})

					ranges := []analytics.PerformanceRange{analytics.Range1M, analytics.Range3M, analytics.Range1Y, analytics.RangeAll}
					rangeLabels := []string{
						i18n.T(s.Language, "1月", "1M"),
						i18n.T(s.Language, "3月", "3M"),
						i18n.T(s.Language, "1年", "1Y"),
						i18n.T(s.Language, "全部", "All"),
					}
					selIdx := 3
					for i, r := range ranges {
						if r == s.Range {
							selIdx = i
						}
					}
					if components.UnderlineTextTabsMotion(c, "ov-range-tabs", rangeLabels, &selIdx, 12, 16, t, s.ReducedMotion) {
						s.Range = ranges[selIdx]
					}
				})

				// Main Dual-Layer Neon Glow + Dot Matrix Chart
				ui.Box(c).Grow(1).FillWidth().Children(func() {
					endLbl := ""
					if !empty && len(perf.ProfitSeriesCNY) > 0 {
						endLbl = domain.FormatCNY(fromFloat32(perf.ProfitSeriesCNY[len(perf.ProfitSeriesCNY)-1]), s.Currency, true, 0, true)
					}
					charts.HeroChart(c, s.HeroChartState, charts.HeroChartData{
						Empty:          empty,
						Dates:          perf.Dates,
						AxisTicks:      perf.AxisTicks,
						ProfitSeries:   perf.ProfitSeriesCNY,
						DrawdownSeries: perf.DrawdownCNY,
						MaxDDPrefix:    i18n.T(s.Language, "最大回撤 ", "Max DD "),
						MaxDDValue:     fmt.Sprintf("%.2f%%", perf.MaxDrawdownPct),
						EndValueLabel:  endLbl,
						FormatYAxis: func(cny float64) string {
							if math.Abs(cny) < 0.5 {
								return domain.FormatCNY(decimal.Zero, s.Currency, false, 0, false)
							}
							return domain.FormatCNY(decimal.NewFromFloat(cny), s.Currency, true, 0, true)
						},
						ReducedMotion: s.ReducedMotion,
					}, t)
				})

				// Bottom stats strip (P1-3 exact labels + Odometer) + Bottom-right Legend (浮盈 — / 回撤 —)
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					statItem := func(key, lbl, val string, col ui.Color) {
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							ui.Text(c, lbl).FontSize(12).TextColor(t.Mute)
							components.OdometerText(c, key, val, 12, 600, 0, col, s.ReducedMotion)
						})
					}
					ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
						if empty || perf.IsBaseline || len(perf.ProfitSeriesCNY) < 2 {
							statItem("ov-st-dd", i18n.T(s.Language, "最大回撤", "Max DD"), "—", t.Mute)
							statItem("ov-st-vol", i18n.T(s.Language, "年化波动率", "Annual Vol"), "—", t.Mute)
							statItem("ov-st-win", i18n.T(s.Language, "上涨日占比", "Win Days"), "—", t.Mute)
							statItem("ov-st-worst", i18n.T(s.Language, "最差单日", "Worst Day"), "—", t.Mute)
						} else {
							statItem("ov-st-dd", i18n.T(s.Language, "最大回撤", "Max DD"), fmt.Sprintf("%.2f%%", perf.MaxDrawdownPct), t.Ink)
							statItem("ov-st-vol", i18n.T(s.Language, "年化波动率", "Annual Vol"), fmt.Sprintf("%.1f%%", perf.VolatilityPct), t.Ink)
							statItem("ov-st-win", i18n.T(s.Language, "上涨日占比", "Win Days"), fmt.Sprintf("%.1f%%", perf.WinRatePct), t.Ink)
							statItem("ov-st-worst", i18n.T(s.Language, "最差单日", "Worst Day"), domain.FormatCNY(perf.WorstDayCNY, s.Currency, false, 0, false), t.Down)
						}
					})

					// Legend: 浮盈 — / 回撤 —
					ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							ui.Text(c, i18n.T(s.Language, "浮盈", "P&L")).FontSize(11).TextColor(t.Ink2)
							ui.Box(c).Size(10, 2).Radius(1).Background(t.Up)
						})
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							ui.Text(c, i18n.T(s.Language, "回撤", "DD")).FontSize(11).TextColor(t.Ink2)
							ui.Box(c).Size(10, 2).Radius(1).Background(t.Down)
						})
					})
				})
			})
		}

		if narrow {
			ui.Column(c).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
				ui.Box(c).Height(270).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(renderHeroLeft)
				ui.Box(c).Height(240).FillWidth().Children(renderHeroRight)
			})
		} else {
			ui.Row(c).Height(row1H).FillWidth().AlignItems(ui.Stretch).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
				ui.Box(c).WidthPercent(39).FillHeight().BorderWidth(0, 1, 0, 0).BorderColor(t.Hair).Children(renderHeroLeft)
				ui.Box(c).Grow(1).FillHeight().Children(renderHeroRight)
			})
		}

		// ================= ROW 2: 3-COL SWISS GRID (adaptive 172px+) =================
		renderRow2Col1 := func() {
			// 改造 3 (§4): Padding 20 / 28 / 20 / 28; Top gap 10px; Bottom gaps 8px
			ui.Column(c).Fill().Padding(20, 28, 20, 28).Justify(ui.SpaceBetween).Children(func() {
				// Currency Big Display Switch
				ui.Column(c).Gap(10).Children(func() {
					ui.Text(c, i18n.T(s.Language, "展示币种", "Display Currency")).FontSize(12).TextColor(t.Mute)
					ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
						for _, cur := range domain.AllCurrencies {
							on := s.Currency == cur
							col := t.Inactive
							if on {
								col = t.Ink
							}
							b := ui.ButtonBase(c.Key("ov-cur-" + string(cur))).Background(ui.Transparent).Cursor(ui.CursorPointer)
							if !on && b.Hovered() {
								col = t.Ink2
							}
							b.Children(func() {
								ui.Text(c, string(cur)).FontSize(22).FontWeight(700).LetterSpacing(-0.5).TextColor(col)
							})
							if b.Clicked() {
								s.Currency = cur
								s.SavePreference("ui.currency", string(cur))
							}
						}
					})
				})

				// Asset Allocation Segmented Bar + 5-Class Legend (8px gaps per §4)
				ui.Column(c).Gap(8).FillWidth().Children(func() {
					ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, i18n.T(s.Language, "持仓占比", "Allocation")).FontSize(11).TextColor(t.Mute)
						metaTxt := i18n.T(s.Language, "暂无持仓", "No holdings")
						if !empty {
							metaTxt = fmt.Sprintf(i18n.T(s.Language, "%d 类 · %d 项", "%d classes · %d items"), sum.ClassCount, sum.HoldingCount)
						}
						ui.Text(c, metaTxt).FontSize(11).FontFeatures("tnum").TextColor(t.Mute)
					})
					ui.Row(c).Height(5).FillWidth().Radius(999).Gap(2).Background(t.Surface2).Children(func() {
						if !empty {
							for _, al := range sum.Allocations {
								if al.SharePct <= 0 {
									continue
								}
								ui.Box(c).WidthPercent(float32(al.SharePct)).FillHeight().Radius(3).Background(t.Classes[al.Class].Main)
							}
						}
					})
					ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						if empty {
							ui.Text(c, i18n.T(s.Language, "添加资产后自动按大类汇总", "Auto-grouped by asset class")).FontSize(11).TextColor(t.Mute)
						} else {
							for _, al := range sum.Allocations {
								ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
									ui.Box(c).Size(6, 6).Radius(1.5).Background(t.Classes[al.Class].Main)
									ui.Textf(c, "%s %.1f%%", i18n.AssetClassLabel(s.Language, al.Class), al.SharePct).
										FontSize(11).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
								})
							}
						}
					})
				})
			})
		}

		renderRow2Col2 := func() {
			// 改造 3 (§4): Padding 20 / 28 / 20 / 28; Title top-aligned; center 2 metrics vertically with 14px gaps
			ui.Column(c).Fill().Padding(20, 28, 20, 28).Children(func() {
				ui.Text(c, i18n.T(s.Language, "收益概览", "Return Summary")).FontSize(12).TextColor(t.Mute)
				ui.Column(c).Grow(1).FillWidth().Justify(ui.Center).Gap(14).Children(func() {
					ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						r2UnrealLbl := i18n.T(s.Language, "当前浮盈", "Unrealized")
						if !empty && sum.CostKnown && sum.UnrealizedProfitCNY.IsNegative() {
							r2UnrealLbl = i18n.T(s.Language, "当前浮亏", "Unrealized")
						}
						ui.Text(c, r2UnrealLbl).FontSize(18).FontWeight(600).TextColor(t.Ink)
						if empty || !sum.CostKnown {
							ui.Text(c, "—").FontSize(20).FontWeight(700).TextColor(t.Mute)
						} else {
							col := t.Mute
							if sum.UnrealizedProfitCNY.IsPositive() {
								col = t.Up
							} else if sum.UnrealizedProfitCNY.IsNegative() {
								col = t.Down
							}
							ui.Row(c).Gap(6).AlignItems(ui.End).Children(func() {
								components.OdometerText(c, "ov-r2-unreal", domain.FormatCNY(sum.UnrealizedProfitCNY, s.Currency, true, 0, false), 20, 700, 0, col, s.ReducedMotion)
								ui.Text(c, domain.FormatPercent(sum.UnrealizedRatePct, true, 2)).
									FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
							})
						}
					})
					ui.Box(c).Height(1).FillWidth().Background(t.Hair)
					ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, i18n.T(s.Language, "已实现收益", "Realized")).FontSize(18).FontWeight(600).TextColor(t.Inactive)
						if empty {
							ui.Text(c, "—").FontSize(18).FontWeight(600).TextColor(t.Mute)
						} else {
							col := t.Mute
							if sum.RealizedProfitCNY.IsPositive() {
								col = t.Up
							} else if sum.RealizedProfitCNY.IsNegative() {
								col = t.Down
							}
							components.OdometerText(c, "ov-r2-real", domain.FormatCNY(sum.RealizedProfitCNY, s.Currency, !sum.RealizedProfitCNY.IsZero(), 2, false), 18, 600, 0, col, s.ReducedMotion)
						}
					})
				})
			})
		}

		renderRow2Col3 := func() {
			// 改造 2 & 3 (§4): Padding 20 / 28 / 20 / 28; Header -> 12px -> flex-1 Justify(SpaceBetween) adaptive 3–6 guardrails
			ui.Column(c).Fill().Padding(20, 28, 20, 28).Gap(12).Children(func() {
				ui.Row(c).Height(16).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.T(s.Language, "风险护栏", "Risk Guardrails")).FontSize(12).TextColor(t.Mute)
					// P1-6: Full tier title ("稳健平衡 →")
					link := ui.ButtonBase(c.Key("ov-risk-link")).Background(ui.Transparent).Cursor(ui.CursorPointer)
					link.Children(func() {
						ui.Textf(c, "%s →", s.RiskProfile.Tier.FullTitle(s.Language)).FontSize(12).FontWeight(450).TextColor(t.AccentText)
					})
					if link.Clicked() {
						s.SwitchMainTab(app.TabRisk, false)
					}
				})

				if empty {
					ui.Text(c, i18n.T(s.Language, "暂无持仓可评估，添加资产后自动启用 6 项量化护栏", "Add holdings to activate 6 guardrails")).FontSize(12).TextColor(t.Mute)
				} else {
					// Priority sort: Breached -> Approaching -> Normal -> NoData, tie-breaking by canonical §4 order
					sortedGuards := append([]domain.GuardrailStatus(nil), guards...)
					sort.Slice(sortedGuards, func(i, j int) bool {
						si, sj := guardrailSeverityRank(sortedGuards[i].Severity), guardrailSeverityRank(sortedGuards[j].Severity)
						if si != sj {
							return si < sj
						}
						return guardrailCanonicalRank(sortedGuards[i].ID) < guardrailCanonicalRank(sortedGuards[j].ID)
					})
					shownGuards := sortedGuards
					if len(shownGuards) > riskCap {
						shownGuards = shownGuards[:riskCap]
					}
					ui.Column(c).Grow(1).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						for _, g := range shownGuards {
							dotCol := t.Good
							valCol := t.Mute // P1-6: Normal items stay calm muted; only Warn/Breach highlight!
							switch g.Severity {
							case domain.SeverityApproaching:
								dotCol = t.Warn
								valCol = t.Warn
							case domain.SeverityBreached:
								dotCol = t.Bad
								valCol = t.Bad
							case domain.SeverityNoData:
								dotCol = t.Mute
							}
							name := g.NameZH
							if s.Language == domain.LangEN {
								name = g.NameEN
							}
							op := "/"
							if g.IsMinimum {
								op = "≥"
							}
							valStr := "—"
							if g.Actual != nil {
								valStr = fmt.Sprintf("%.1f%% %s %.0f%%", *g.Actual, op, g.Limit)
							}
							ui.Row(c).Height(18).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
								ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
									ui.Box(c).Size(7, 7).Radius(3.5).Background(dotCol)
									ui.Text(c, name).FontSize(12).FontWeight(450).TextColor(t.Ink).SingleLine()
								})
								ui.Text(c, valStr).FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(valCol).SingleLine()
							})
						}
					})
				}
			})
		}

		if narrow {
			ui.Column(c).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
				ui.Box(c).Height(156).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(renderRow2Col1)
				ui.Box(c).Height(156).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(renderRow2Col2)
				ui.Box(c).Height(164).FillWidth().Children(renderRow2Col3)
			})
		} else {
			ui.Row(c).Height(row2H).FillWidth().AlignItems(ui.Stretch).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
				ui.Box(c).Grow(1).FillHeight().BorderWidth(0, 1, 0, 0).BorderColor(t.Hair).Children(renderRow2Col1)
				ui.Box(c).Grow(1).FillHeight().BorderWidth(0, 1, 0, 0).BorderColor(t.Hair).Children(renderRow2Col2)
				ui.Box(c).Grow(1).FillHeight().Children(renderRow2Col3)
			})
		}

		// ================= ROW 3: 3-COL SWISS GRID (adaptive 228px+) =================
		renderRow3Col1 := func() {
			var curMonth analytics.CalendarMonthData
			if len(calMonths) > 0 {
				curMonth = calMonths[s.CalMonthIdx]
			}
			winCnt, lossCnt, validDays := 0, 0, 0
			for _, v := range curMonth.Values {
				if v != nil {
					validDays++
					if v.IsPositive() {
						winCnt++
					} else if v.IsNegative() {
						lossCnt++
					}
				}
			}

			// 改造 3 (§4): Padding 16 / 28 / 16 / 28, gap 6px
			ui.Column(c).Fill().Padding(16, 28, 16, 28).Gap(6).AlignItems(ui.Stretch).Children(func() {
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.T(s.Language, "盈亏日历", "P&L Calendar")).FontSize(12).TextColor(t.Mute)
					calIdx := 0
					if s.CalMode == "cal" {
						calIdx = 1
					}
					if components.UnderlineTextTabsMotion(c, "ov-cal-tabs", []string{
						i18n.T(s.Language, "柱状图", "Bars"),
						i18n.T(s.Language, "日历", "Calendar"),
					}, &calIdx, 12, 12, t, s.ReducedMotion) {
						if calIdx == 1 {
							s.CalMode = "cal"
						} else {
							s.CalMode = "bar"
						}
					}
				})

				// P1-5 & 改造 6 Summary row: Odometer monthly total / hovered day P&L + "盈 N · 亏 M"
				ui.Row(c).Height(24).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					hoverDay := s.CalChartState.HoverDay
					if !empty && hoverDay >= 1 && hoverDay <= curMonth.DaysInMonth && curMonth.Values[hoverDay-1] != nil {
						v := *curMonth.Values[hoverDay-1]
						col := t.Mute
						if v.IsPositive() {
							col = t.Up
						} else if v.IsNegative() {
							col = t.Down
						}
						components.OdometerText(c, "ov-cal-val", domain.FormatCNY(v, s.Currency, true, 0, false), 22, 700, 0, col, s.ReducedMotion)
						ui.Textf(c, "%d月%d日", curMonth.Month, hoverDay).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
					} else if empty {
						ui.Text(c, "—").FontSize(22).FontWeight(700).TextColor(t.Mute)
						ui.Text(c, i18n.T(s.Language, "暂无日盈亏记录", "No daily P&L")).FontSize(11.5).TextColor(t.Mute)
					} else {
						col := t.Mute
						if curMonth.TotalCNY.IsPositive() {
							col = t.Up
						} else if curMonth.TotalCNY.IsNegative() {
							col = t.Down
						}
						components.OdometerText(c, "ov-cal-val", domain.FormatCNY(curMonth.TotalCNY, s.Currency, true, 0, false), 22, 700, 0, col, s.ReducedMotion)
						ui.Textf(c, i18n.T(s.Language, "盈 %d · 亏 %d", "Win %d · Loss %d"), winCnt, lossCnt).FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute)
					}
				})

				ui.Box(c).Grow(1).FillWidth().Children(func() {
					charts.ProfitCalendar(c, s.CalChartState, curMonth, s.CalMode, empty, t)
				})

				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						prevDis := s.CalMonthIdx <= 0
						prevCur := ui.CursorPointer
						if prevDis {
							prevCur = ui.CursorNotAllowed
						}
						prevBtn := ui.ButtonBase(c.Key("cal-prev")).Size(20, 20).Radius(10).Background(t.Surface2).
							AlignItems(ui.Center).Justify(ui.Center).Disabled(prevDis).Cursor(prevCur)
						prevBtn.Children(func() { components.VectorIcon(c, components.IconChevL, 11, 2, t.Ink2) })
						if prevBtn.Clicked() && s.CalMonthIdx > 0 {
							s.CalMonthIdx--
						}
						lbl := curMonth.LabelZH
						if s.Language == domain.LangEN {
							lbl = curMonth.LabelEN
						}
						ui.Text(c, lbl).FontSize(11.5).FontWeight(450).TextColor(t.Ink2)
						nextDis := s.CalMonthIdx >= len(calMonths)-1
						nextCur := ui.CursorPointer
						if nextDis {
							nextCur = ui.CursorNotAllowed
						}
						nextBtn := ui.ButtonBase(c.Key("cal-next")).Size(20, 20).Radius(10).Background(t.Surface2).
							AlignItems(ui.Center).Justify(ui.Center).Disabled(nextDis).Cursor(nextCur)
						nextBtn.Children(func() { components.VectorIcon(c, components.IconChevR, 11, 2, t.Ink2) })
						if nextBtn.Clicked() && s.CalMonthIdx < len(calMonths)-1 {
							s.CalMonthIdx++
						}
					})
					ui.Textf(c, "%d/%d 天", validDays, curMonth.DaysInMonth).FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute)
				})
			})
		}

		renderRow3Col2 := func() {
			// 改造 2 & 3 (§4): Padding 16 / 28 / 16 / 28, adaptive 3..N holdings with zero scrollbar
			shownPosCount := 0
			ui.Column(c).Fill().Padding(16, 28, 16, 28).Gap(6).AlignItems(ui.Stretch).Children(func() {
				// Header + Sort Tabs (R6-N1: unified 12px sliding underline tabs matching Calendar & Cloud)
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.T(s.Language, "主要持仓", "Top Holdings")).FontSize(12).TextColor(t.Mute)
					sortKeys := []string{"valCNY", "totalPct", "todayCNY"}
					sortLabels := []string{
						i18n.T(s.Language, "市值", "Value"),
						i18n.T(s.Language, "收益率", "Return"),
						i18n.T(s.Language, "今日", "Today"),
					}
					sortIdx := 0
					for i, k := range sortKeys {
						if s.OvPosSort == k {
							sortIdx = i
						}
					}
					if components.UnderlineTextTabsMotion(c, "ov-pos-sort-tabs", sortLabels, &sortIdx, 12, 12, t, s.ReducedMotion) {
						s.OvPosSort = sortKeys[sortIdx]
					}
				})

				// P1-1: Top N rows with Name + Share % + Colored Progress Bar + Metric.
				// Use SpaceBetween when filling full capacity (5+ items); stack cleanly from top (Gap 6) when user has fewer holdings.
				posCol := ui.Column(c).Grow(1).FillWidth().Padding(2, 0)
				if !empty && len(s.Positions) >= posCap {
					posCol.Justify(ui.SpaceBetween)
				} else {
					posCol.Justify(ui.Start).Gap(6)
				}
				posCol.Children(func() {
					if empty {
						ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Gap(8).Children(func() {
							ui.Text(c, i18n.T(s.Language, "暂无持仓记录", "No holdings yet")).FontSize(12).TextColor(t.Mute)
							addFirst := ui.ButtonBase(c.Key("ov-add-first")).Height(26).Padding(0, 12).Radius(999).Background(t.AccentSoft).AlignItems(ui.Center).Cursor(ui.CursorPointer)
							addFirst.Children(func() {
								ui.Text(c, i18n.T(s.Language, "添加第一笔资产", "Add first holding")).FontSize(11.5).FontWeight(500).TextColor(t.AccentText)
							})
							if addFirst.Clicked() {
								s.OpenSheet(app.SheetEditor)
							}
						})
					} else {
						sorted := append([]domain.Position(nil), s.Positions...)
						sort.Slice(sorted, func(i, j int) bool {
							switch s.OvPosSort {
							case "totalPct":
								return sorted[i].ProfitRate().GreaterThan(sorted[j].ProfitRate())
							case "todayCNY":
								return sorted[i].TodayProfitCNY().GreaterThan(sorted[j].TodayProfitCNY())
							default:
								return sorted[i].MarketValueCNY().GreaterThan(sorted[j].MarketValueCNY())
							}
						})
						limit := min(posCap, len(sorted))
						if len(sorted) > limit {
							sorted = sorted[:limit]
						}
						shownPosCount = len(sorted)
						totalF, _ := sum.TotalValueCNY.Float64()
						maxShare := 24.0
						for _, p := range sorted {
							if totalF > 0 {
								sh := (p.MarketValueCNY().InexactFloat64() / totalF) * 100
								if sh > maxShare {
									maxShare = sh
								}
							}
						}

						for _, p := range sorted {
							mv := p.MarketValueCNY()
							share := 0.0
							if totalF > 0 {
								share = (mv.InexactFloat64() / totalF) * 100
							}
							row := ui.ButtonBase(c.Key("ov-top-"+p.ID)).Height(23).FillWidth().Padding(0, 4).Radius(6).Background(ui.Transparent).
								AlignItems(ui.Center).Gap(8).Cursor(ui.CursorPointer)
							if row.Hovered() {
								row.Background(t.Hover)
							}
							row.Children(func() {
								// Left 50%: Name + Share %
								ui.Row(c).WidthPercent(48).Gap(5).AlignItems(ui.Center).Children(func() {
									ui.Text(c, p.Name).FontSize(12).FontWeight(500).TextColor(t.Ink).SingleLine()
									ui.Textf(c, "%.0f%%", share).FontSize(10.5).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
								})
								// Middle 24%: Colored Asset-Class Progress Bar
								barFillPct := float32(min(100, (share/maxShare)*100))
								clsCol := t.Classes[p.Category.AssetClass()].Main
								ui.Row(c).Grow(1).Height(4).Radius(2).Background(t.Hair).Children(func() {
									if barFillPct > 0 {
										ui.Box(c).WidthPercent(max(6, barFillPct)).FillHeight().Radius(2).Background(clsCol)
									}
								})
								// Right 26%: Value / Return / Today
								var metric string
								mCol := t.Ink
								switch s.OvPosSort {
								case "totalPct":
									r := p.ProfitRate()
									if r.IsZero() {
										metric = "—"
										mCol = t.Mute
									} else {
										metric = domain.FormatPercent(r, true, 1)
										if r.IsPositive() {
											mCol = t.Up
										} else {
											mCol = t.Down
										}
									}
								case "todayCNY":
									td := p.TodayProfitCNY()
									if td.IsZero() {
										metric = "—"
										mCol = t.Mute
									} else {
										metric = domain.FormatCNY(td, s.Currency, true, 0, false)
										if td.IsPositive() {
											mCol = t.Up
										} else {
											mCol = t.Down
										}
									}
								default:
									metric = domain.FormatCNY(mv, s.Currency, false, 0, true)
								}
								ui.Row(c).Width(68).Justify(ui.End).Children(func() {
									ui.Text(c, metric).FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(mCol).SingleLine()
								})
							})
							if row.Clicked() {
								s.SelectedPosID = p.ID
								s.SwitchMainTab(app.TabPositions, false)
							}
						}
					}
				})

				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					var cntTxt string
					if shownPosCount > 0 && shownPosCount < len(s.Positions) {
						cntTxt = fmt.Sprintf(i18n.T(s.Language, "显示 %d / 共 %d 项", "Showing %d of %d"), shownPosCount, len(s.Positions))
					} else {
						cntTxt = fmt.Sprintf(i18n.T(s.Language, "共 %d 项", "%d items"), len(s.Positions))
					}
					ui.Text(c, cntTxt).FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute)
					allBtn := ui.ButtonBase(c.Key("ov-view-all")).Background(ui.Transparent).Cursor(ui.CursorPointer)
					allBtn.Children(func() {
						ui.Text(c, i18n.T(s.Language, "查看全部 →", "View all →")).FontSize(11.5).FontWeight(450).TextColor(t.AccentText)
					})
					if allBtn.Clicked() {
						s.PosFilter = "all"
						s.PosSub = "list"
						s.SwitchMainTab(app.TabPositions, false)
					}
				})
			})
		}

		renderRow3Col3 := func() {
			totalF, _ := sum.TotalValueCNY.Float64()
			var tmItems []analytics.TreemapInput
			upCnt, downCnt, flatCnt := 0, 0, 0

			if s.CloudMode == "dist" {
				// P1-2: Aggregate by Investment Domain / Theme (美股科技 / A 股宽基 / 短债固收 / 现金储备...)
				type domAgg struct {
					name      string
					cls       theme.AssetClass
					filterKey string
					val       decimal.Decimal
					first     string
				}
				byTheme := make(map[string]*domAgg)
				var order []string
				for _, p := range s.Positions {
					th := p.InvestmentTheme(s.Language)
					ag, ok := byTheme[th]
					if !ok {
						ag = &domAgg{
							name:      th,
							cls:       p.Category.AssetClass(),
							filterKey: categoryFilterKey(p.Category),
							first:     p.ID,
						}
						byTheme[th] = ag
						order = append(order, th)
					}
					ag.val = ag.val.Add(p.MarketValueCNY())
				}
				for _, k := range order {
					ag := byTheme[k]
					mvF, _ := ag.val.Float64()
					sh := 0.0
					if totalF > 0 {
						sh = (mvF / totalF) * 100
					}
					tmItems = append(tmItems, analytics.TreemapInput{
						ID:        ag.first,
						Name:      ag.name,
						FilterKey: ag.filterKey,
						Weight:    mvF,
						Class:     ag.cls,
						SharePct:  sh,
						ValueCNY:  ag.val,
					})
				}
			} else {
				hasActiveToday := false
				for _, p := range s.Positions {
					if !p.TodayProfitCNY().IsZero() {
						hasActiveToday = true
						break
					}
				}
				for _, p := range s.Positions {
					mv := p.MarketValueCNY()
					mvF, _ := mv.Float64()
					sh := 0.0
					if totalF > 0 {
						sh = (mvF / totalF) * 100
					}
					td := p.TodayProfitCNY()
					if td.IsPositive() {
						upCnt++
					} else if td.IsNegative() {
						downCnt++
					} else {
						flatCnt++
					}
					var weight float64
					if hasActiveToday {
						weight = math.Abs(td.InexactFloat64())
					} else {
						// When all holdings are 0% / ¥0 today, split the cloud into equal-area tiles.
						weight = 1.0
					}
					if weight <= 0 {
						continue
					}
					tmItems = append(tmItems, analytics.TreemapInput{
						ID:        p.ID,
						Name:      p.Name,
						FilterKey: categoryFilterKey(p.Category),
						Weight:    weight,
						Class:     p.Category.AssetClass(),
						TodayPct:  p.TodayProfitRate().InexactFloat64(),
						TodayCNY:  td,
						SharePct:  sh,
						ValueCNY:  mv,
					})
				}
			}
			sort.SliceStable(tmItems, func(i, j int) bool {
				if tmItems[i].Weight != tmItems[j].Weight {
					return tmItems[i].Weight > tmItems[j].Weight
				}
				if !tmItems[i].ValueCNY.Equal(tmItems[j].ValueCNY) {
					return tmItems[i].ValueCNY.GreaterThan(tmItems[j].ValueCNY)
				}
				return tmItems[i].Name < tmItems[j].Name
			})

			// 改造 3 (§4): Padding 16 / 28 / 16 / 28, gap 6px
			ui.Column(c).Fill().Padding(16, 28, 16, 28).Gap(6).AlignItems(ui.Stretch).Children(func() {
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.T(s.Language, "投资云图", "Investment Cloud")).FontSize(12).TextColor(t.Mute)
					clIdx := 0
					if s.CloudMode == "dist" {
						clIdx = 1
					}
					if components.UnderlineTextTabsMotion(c, "ov-cloud-tabs", []string{
						i18n.T(s.Language, "今日盈亏", "Today"),
						i18n.T(s.Language, "投资分布", "Themes"),
					}, &clIdx, 12, 12, t, s.ReducedMotion) {
						if clIdx == 1 {
							s.CloudMode = "dist"
						} else {
							s.CloudMode = "today"
						}
					}
				})

				var hovered *analytics.TreemapInput
				ui.Box(c).Grow(1).FillWidth().Children(func() {
					// 改造 4: Restore Treemap click navigation with CursorPointer (today -> select asset; dist -> filter by category)
					var clicked *analytics.TreemapInput
					hovered, clicked = charts.InvestmentCloudTreemap(c, s.TreemapState, tmItems, s.CloudMode, empty, t)
					if clicked != nil {
						s.PosSub = "list"
						s.SelectedPosID = clicked.ID
						if s.CloudMode == "dist" && clicked.FilterKey != "" {
							s.PosFilter = clicked.FilterKey
						} else {
							s.PosFilter = "all"
						}
						s.SwitchMainTab(app.TabPositions, false)
					}
				})

				// P1-2 & H-1 Footer: hover detail includes today's P&L in "today" mode, share+value in "dist" mode
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					if empty {
						ui.Text(c, i18n.T(s.Language, "0 项持仓", "0 holdings")).FontSize(11.5).TextColor(t.Mute)
						ui.Text(c, "—").FontSize(11.5).TextColor(t.Mute)
					} else if hovered != nil {
						ui.Text(c, hovered.Name).FontSize(11.5).FontWeight(500).TextColor(t.Ink).SingleLine()
						if s.CloudMode == "today" {
							hCol := t.Mute
							if hovered.TodayCNY.IsPositive() {
								hCol = t.Up
							} else if hovered.TodayCNY.IsNegative() {
								hCol = t.Down
							}
							ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
								ui.Textf(c, "%s %s ·", i18n.T(s.Language, "市值", "Val"), domain.FormatCNY(hovered.ValueCNY, s.Currency, false, 0, true)).
									FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
								ui.Text(c, domain.FormatCNY(hovered.TodayCNY, s.Currency, true, 0, false)).
									FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(hCol).SingleLine()
							})
						} else {
							ui.Textf(c, "%.1f%% · %s", hovered.SharePct, domain.FormatCNY(hovered.ValueCNY, s.Currency, false, 0, true)).
								FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
						}
					} else if s.CloudMode == "dist" {
						ui.Textf(c, i18n.T(s.Language, "%d 个领域", "%d themes"), len(tmItems)).FontSize(11.5).TextColor(t.Mute)
						ui.Text(c, domain.FormatCNY(sum.TotalValueCNY, s.Currency, false, 0, true)).FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink2)
					} else {
						ui.Textf(c, i18n.T(s.Language, "涨 %d · 跌 %d · 平 %d", "Up %d · Dn %d · Flat %d"), upCnt, downCnt, flatCnt).
							FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute)
						tdCol := t.Mute
						if sum.TodayProfitCNY.IsPositive() {
							tdCol = t.Up
						} else if sum.TodayProfitCNY.IsNegative() {
							tdCol = t.Down
						}
						ui.Text(c, domain.FormatCNY(sum.TodayProfitCNY, s.Currency, true, 2, false)).
							FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(tdCol)
					}
				})
			})
		}

		if narrow {
			ui.Column(c).FillWidth().Children(func() {
				ui.Box(c).Height(220).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(renderRow3Col1)
				ui.Box(c).Height(220).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(renderRow3Col2)
				ui.Box(c).Height(220).FillWidth().Children(renderRow3Col3)
			})
		} else {
			ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).FillHeight().BorderWidth(0, 1, 0, 0).BorderColor(t.Hair).Children(renderRow3Col1)
				ui.Box(c).Grow(1).FillHeight().BorderWidth(0, 1, 0, 0).BorderColor(t.Hair).Children(renderRow3Col2)
				ui.Box(c).Grow(1).FillHeight().Children(renderRow3Col3)
			})
		}
	}

	if narrow {
		ui.Scroll(c.Key("ov-scroll")).Fill().Children(func() {
			ui.Column(c).FillWidth().Children(renderRows)
		})
	} else {
		root := ui.Column(c.Key("ov-root")).Fill()
		rb := root.Bounds()
		if rb.H > 100 && math.Abs(float64(rb.H-availH)) > 2 {
			c.AnimationFrame()
		}
		root.Children(renderRows)
	}
}

func fromFloat32(f float32) decimal.Decimal {
	return decimal.NewFromFloat32(f)
}

func guardrailSeverityRank(sev domain.GuardrailSeverity) int {
	switch sev {
	case domain.SeverityBreached:
		return 0
	case domain.SeverityApproaching:
		return 1
	case domain.SeverityNormal:
		return 2
	default:
		return 3
	}
}

func guardrailCanonicalRank(id string) int {
	switch id {
	case "single":
		return 0
	case "highvol":
		return 1
	case "fx":
		return 2
	case "cash":
		return 3
	case "crypto":
		return 4
	case "drawdown":
		return 5
	default:
		return 9
	}
}

func categoryFilterKey(cat domain.AssetCategory) string {
	switch cat {
	case domain.CategoryCNStock:
		return "cn"
	case domain.CategoryBStock:
		return "b"
	case domain.CategoryHKStock:
		return "hk"
	case domain.CategoryUSStock:
		return "us"
	case domain.CategoryFund:
		return "fund"
	case domain.CategoryCrypto:
		return "crypto"
	case domain.CategoryCash:
		return "cash"
	default:
		return "all"
	}
}
