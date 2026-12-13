package views

import (
	"fmt"
	"math"
	"time"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/egoist/mygo/ui"
)

// RiskProfileView renders the Portfolix v0.2.0 Risk Profile & 6 Quantitative Guardrails page.
// Uses horizontal sliders (P1-12), pale-red left danger zone for minimum cash reserve, and red threshold markers.
func RiskProfileView(c *ui.Context, s *app.State, t theme.Tokens) {
	now := time.Now()
	perf := analytics.ComputePerformanceSeries(s.Snapshots, s.DailyProfits, analytics.RangeAll, now)
	var ddPtr *float64
	if len(perf.ProfitSeriesCNY) > 0 {
		v := perf.MaxDrawdownPct
		ddPtr = &v
	}
	guards := domain.EvaluateAllGuardrails(s.Positions, s.RiskDraft, ddPtr)

	okCnt, warnCnt, breachCnt := 0, 0, 0
	for _, g := range guards {
		switch g.Severity {
		case domain.SeverityNormal:
			okCnt++
		case domain.SeverityApproaching:
			warnCnt++
		case domain.SeverityBreached:
			breachCnt++
		}
	}

	ui.Scroll(c.Key("risk-scroll")).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(16, 28, 28, 28).Gap(18).Children(func() {
			// Header row: Title + Colored Guardrail Counts + Dirty Actions + Apply Preset + AI Diagnosis
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Gap(14).AlignItems(ui.End).Children(func() {
					ui.Text(c, i18n.T(s.Language, "风险偏好", "Risk Profile")).FontSize(28).FontWeight(700).LetterSpacing(-0.5).TextColor(t.Ink)
					// P1-12: Highlight warn count in amber and breach count in red!
					ui.Row(c).Gap(6).AlignItems(ui.Center).Padding(0, 0, 2, 0).Children(func() {
						ui.Textf(c, i18n.T(s.Language, "正常 %d", "OK %d"), okCnt).FontSize(13).FontWeight(500).FontFeatures("tnum").TextColor(t.Mute)
						ui.Text(c, "·").FontSize(13).FontWeight(500).TextColor(t.Mute)
						wCol, wWeight := t.Mute, 500
						if warnCnt > 0 {
							wCol, wWeight = t.Warn, 600
						}
						ui.Textf(c, i18n.T(s.Language, "临界 %d", "Near %d"), warnCnt).FontSize(13).FontWeight(wWeight).FontFeatures("tnum").TextColor(wCol)
						ui.Text(c, "·").FontSize(13).FontWeight(500).TextColor(t.Mute)
						bCol, bWeight := t.Mute, 500
						if breachCnt > 0 {
							bCol, bWeight = t.Bad, 600
						}
						ui.Textf(c, i18n.T(s.Language, "超限 %d", "Breach %d"), breachCnt).FontSize(13).FontWeight(bWeight).FontFeatures("tnum").TextColor(bCol)
					})
				})

				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					if s.RiskDirty {
						if components.SecondaryPillButton(c, "rk-discard", i18n.T(s.Language, "放弃修改", "Discard"), t, false).Clicked() {
							s.DiscardRiskDraft()
						}
						if components.PrimaryPillButton(c, "rk-save", i18n.T(s.Language, "保存配置", "Save"), t, false).Clicked() {
							s.SaveRiskDraft()
						}
					} else if s.RiskSavedToast {
						ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
							components.VectorIcon(c, components.IconCheck, 13, 2.2, t.Good)
							ui.Text(c, i18n.T(s.Language, "已保存", "Saved")).FontSize(12).FontWeight(500).TextColor(t.Good)
						})
					}

					presetBtn := components.SecondaryPillButton(c, "rk-preset", i18n.T(s.Language, "套用推荐护栏", "Apply Preset"), t, false)
					if presetBtn.Clicked() {
						s.RiskPresetOpen = !s.RiskPresetOpen
					}
					shadowA := float32(0.18)
					if t.Dark {
						shadowA = 0.44
					}
					ui.PopoverBase(c.Key("rk-preset-pop"), presetBtn, &s.RiskPresetOpen, func(panel ui.Element) {
						pr := s.RiskDraft.Tier.RecommendedGuardrails()
						allDiffs := [][3]string{
							{i18n.T(s.Language, "单一资产集中度", "Single Holding"), fmt.Sprintf("%.0f%%", s.RiskDraft.PositionLimit), fmt.Sprintf("%.0f%%", pr.PositionLimit)},
							{i18n.T(s.Language, "股票与加密总上限", "Stocks & Crypto"), fmt.Sprintf("%.0f%%", s.RiskDraft.RiskAssetLimit), fmt.Sprintf("%.0f%%", pr.RiskAssetLimit)},
							{i18n.T(s.Language, "加密资产上限", "Crypto Limit"), fmt.Sprintf("%.0f%%", s.RiskDraft.CryptoLimit), fmt.Sprintf("%.0f%%", pr.CryptoLimit)},
							{i18n.T(s.Language, "外币资产占比", "FX Exposure"), fmt.Sprintf("%.0f%%", s.RiskDraft.ForeignCurrencyLimit), fmt.Sprintf("%.0f%%", pr.ForeignCurrencyLimit)},
							{i18n.T(s.Language, "最低现金占比", "Min Cash"), fmt.Sprintf("%.0f%%", s.RiskDraft.LiquidityMinimum), fmt.Sprintf("%.0f%%", pr.LiquidityMinimum)},
							{i18n.T(s.Language, "阶段性最大回撤", "Max Drawdown"), fmt.Sprintf("%.0f%%", s.RiskDraft.MaxDrawdownLimit), fmt.Sprintf("%.0f%%", pr.MaxDrawdownLimit)},
						}
						var changedDiffs [][3]string
						for _, d := range allDiffs {
							if d[1] != d[2] {
								changedDiffs = append(changedDiffs, d)
							}
						}
						panel.Width(296).Padding(12, 14).Radius(12).Background(t.Card).
							BorderWidth(1).BorderColor(t.Hair).
							Shadow(0, 14, 34, -8, ui.RGBA(0, 0, 0, shadowA))
						if !s.ReducedMotion {
							pp := panel.AnimateTo("rk-pop-in", 1, ui.Animation{Duration: 160 * time.Millisecond, Ease: components.StandardEase})
							sc := float32(0.97 + 0.03*pp)
							panel.Opacity(0.15+0.85*pp).Scale(sc, sc)
						}
						panel.Children(func() {
							ui.Column(c).FillWidth().Gap(8).Children(func() {
								ui.Textf(c, i18n.T(s.Language, "套用「%s」推荐护栏", "Apply %s Preset"), s.RiskDraft.Tier.FullTitle(s.Language)).
									FontSize(12.5).FontWeight(600).TextColor(t.Ink)

								if len(changedDiffs) == 0 {
									ui.Box(c).FillWidth().Padding(8, 0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
										ui.Textf(c, i18n.T(s.Language, "当前护栏已与「%s」推荐值一致", "Guardrails already match %s preset"), s.RiskDraft.Tier.FullTitle(s.Language)).
											FontSize(11.5).TextColor(t.Mute)
									})
								} else {
									ui.Column(c).FillWidth().Gap(6).Children(func() {
										for _, d := range changedDiffs {
											ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
												ui.Text(c, d[0]).FontSize(11.5).TextColor(t.Mute)
												ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
													ui.Textf(c, "%s →", d[1]).FontSize(11.5).FontWeight(500).FontFeatures("tnum").TextColor(t.Ink).SingleLine()
													ui.Text(c, d[2]).FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(t.AccentText).SingleLine()
												})
											})
										}
									})
								}

								// Divider + compact 26px Cancel / Confirm Apply buttons (strictly centered text)
								ui.Row(c).FillWidth().Justify(ui.End).AlignItems(ui.Center).Gap(6).
									Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(t.Hair2).Children(func() {
									cancelBtn := ui.ButtonBase(c.Key("rk-preset-cancel")).Height(26).Padding(0, 12).Radius(999).
										Background(t.Surface2).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
									if cancelBtn.Hovered() {
										cancelBtn.Background(t.MenuHover)
									}
									cancelBtn.Children(func() {
										ui.Text(c, i18n.T(s.Language, "取消", "Cancel")).FontSize(11.5).FontWeight(500).TextColor(t.Ink2).SingleLine()
									})
									if cancelBtn.Clicked() {
										s.RiskPresetOpen = false
									}

									okBtn := ui.ButtonBase(c.Key("rk-preset-ok")).Height(26).Padding(0, 12).Radius(999).
										Background(t.Accent).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
									okBtn.Children(func() {
										ui.Text(c, i18n.T(s.Language, "确认套用", "Apply")).FontSize(11.5).FontWeight(600).TextColor(t.AccentInk).SingleLine()
									})
									if okBtn.Clicked() {
										if len(changedDiffs) > 0 {
											s.ApplyRiskPreset()
										} else {
											s.RiskPresetOpen = false
										}
									}
								})
							})
						})
					})

					if components.OutlineAccentButton(c, "rk-ai", i18n.T(s.Language, "AI 诊断", "AI Diagnosis"), t).Clicked() {
						s.SwitchMainTab(app.TabAI, false)
					}
				})
			})

			// Top Profile Grid: Risk Tier Switch (Left 42%) + 4 Dropdowns (Right 58%)
			ui.Row(c).FillWidth().BorderWidth(1, 0, 1, 0).BorderColor(t.Hair).AlignItems(ui.Stretch).Children(func() {
				// Risk Tier
				ui.Column(c).WidthPercent(42).Padding(18, 24, 18, 0).Justify(ui.Center).Gap(10).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, i18n.T(s.Language, "风险定位", "Risk Tier")).FontSize(12).TextColor(t.Mute)
						nextRev := s.RiskDraft.NextReviewDate().Format("2006-01-02")
						ui.Row(c).Height(22).Padding(0, 9).Radius(999).Background(t.GoodWash).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
							ui.Textf(c, i18n.T(s.Language, "下次复评 %s", "Review %s"), nextRev).FontSize(11).FontWeight(450).FontFeatures("tnum").TextColor(t.Good).SingleLine()
						})
					})
					ui.Row(c).Gap(20).AlignItems(ui.Center).Children(func() {
						for _, tier := range domain.AllRiskTiers {
							on := s.RiskDraft.Tier == tier
							col := t.Inactive
							if on {
								col = t.Ink
							}
							b := ui.ButtonBase(c.Key("rk-tier-" + string(tier))).Background(ui.Transparent).Cursor(ui.CursorPointer)
							b.Children(func() {
								ui.Text(c, tier.FullTitle(s.Language)).FontSize(20).FontWeight(700).TextColor(col)
							})
							if b.Clicked() && tier != s.RiskDraft.Tier {
								s.RiskDraft.Tier = tier
								s.RiskDirty = true
								s.RiskSavedToast = false
							}
						}
					})
				})

				// 4 Profile Fields
				ui.Row(c).Grow(1).Padding(18, 0, 18, 24).BorderWidth(0, 0, 0, 1).BorderColor(t.Hair).Gap(12).AlignItems(ui.Center).Children(func() {
					goalIdx := indexOf(domain.RiskGoals, s.RiskDraft.InvestmentGoal)
					horIdx := indexOf(domain.RiskHorizons, s.RiskDraft.InvestmentHorizon)
					expIdx := indexOf(domain.RiskExperiences, s.RiskDraft.InvestmentExperience)
					cadIdx := 1
					if s.RiskDraft.ReviewCadenceMonths == 3 {
						cadIdx = 0
					} else if s.RiskDraft.ReviewCadenceMonths == 12 {
						cadIdx = 2
					}

					ui.Column(c).Grow(1).Gap(6).Children(func() {
						ui.Text(c, i18n.T(s.Language, "核心投资目标", "Goal")).FontSize(11.5).TextColor(t.Mute)
						if components.DropdownSelect(c, "rk-goal", domain.RiskGoals, &goalIdx, &s.RiskGoalOpen, 0, 32, t) &&
							domain.RiskGoals[goalIdx] != s.RiskDraft.InvestmentGoal {
							s.RiskDraft.InvestmentGoal = domain.RiskGoals[goalIdx]
							s.RiskDirty = true
							s.RiskSavedToast = false
						}
					})
					ui.Column(c).Grow(1).Gap(6).Children(func() {
						ui.Text(c, i18n.T(s.Language, "预计持有周期", "Horizon")).FontSize(11.5).TextColor(t.Mute)
						if components.DropdownSelect(c, "rk-hor", domain.RiskHorizons, &horIdx, &s.RiskHorizonOpen, 0, 32, t) &&
							domain.RiskHorizons[horIdx] != s.RiskDraft.InvestmentHorizon {
							s.RiskDraft.InvestmentHorizon = domain.RiskHorizons[horIdx]
							s.RiskDirty = true
							s.RiskSavedToast = false
						}
					})
					ui.Column(c).Grow(1).Gap(6).Children(func() {
						ui.Text(c, i18n.T(s.Language, "投资经验", "Experience")).FontSize(11.5).TextColor(t.Mute)
						if components.DropdownSelect(c, "rk-exp", domain.RiskExperiences, &expIdx, &s.RiskExpOpen, 0, 32, t) &&
							domain.RiskExperiences[expIdx] != s.RiskDraft.InvestmentExperience {
							s.RiskDraft.InvestmentExperience = domain.RiskExperiences[expIdx]
							s.RiskDirty = true
							s.RiskSavedToast = false
						}
					})
					ui.Column(c).Grow(1).Gap(6).Children(func() {
						ui.Text(c, i18n.T(s.Language, "复评提醒周期", "Review")).FontSize(11.5).TextColor(t.Mute)
						cadLabels := []string{"每 3 个月", "每 6 个月", "每 12 个月"}
						if components.DropdownSelect(c, "rk-cad", cadLabels, &cadIdx, &s.RiskCadenceOpen, 0, 32, t) {
							months := []int{3, 6, 12}
							if months[cadIdx] != s.RiskDraft.ReviewCadenceMonths {
								s.RiskDraft.ReviewCadenceMonths = months[cadIdx]
								s.RiskDirty = true
								s.RiskSavedToast = false
							}
						}
					})
				})
			})

			// 6 Quantitative Guardrails Table
			ui.Column(c).FillWidth().Children(func() {
				ui.Row(c).FillWidth().Padding(0, 0, 10, 0).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
					ui.Row(c).WidthPercent(33).Children(func() { ui.Text(c, i18n.T(s.Language, "风险指标", "Metric")).FontSize(11.5).TextColor(t.Mute) })
					ui.Row(c).WidthPercent(33).Children(func() { ui.Text(c, i18n.T(s.Language, "当前风险水平", "Current Level")).FontSize(11.5).TextColor(t.Mute) })
					ui.Row(c).WidthPercent(20).Children(func() { ui.Text(c, i18n.T(s.Language, "阈值设置", "Threshold")).FontSize(11.5).TextColor(t.Mute) })
					ui.Row(c).Grow(1).Justify(ui.End).Children(func() { ui.Text(c, i18n.T(s.Language, "风险状态", "Status")).FontSize(11.5).TextColor(t.Mute) })
				})

				for _, g := range guards {
					limitPtr := guardrailLimitPtr(&s.RiskDraft, g.ID)
					ui.Row(c.Key("gr-row-"+g.ID)).Height(62).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Hair2).AlignItems(ui.Center).Children(func() {
						// Name & Subtitle
						name, sub := g.NameZH, g.SubZH
						if s.Language == domain.LangEN {
							name, sub = g.NameEN, g.SubEN
						}
						ui.Column(c).WidthPercent(33).Gap(2).Padding(0, 12, 0, 0).Children(func() {
							ui.Text(c, name).FontSize(13.5).FontWeight(500).TextColor(t.Ink).SingleLine()
							ui.Text(c, sub).FontSize(11.5).TextColor(t.Mute).SingleLine()
						})

						// P1-12 Progress Bar:
						// - For minimum floor (最低现金占比 ≥), shade LEFT danger zone (0..limPos) with t.BadWash!
						// - Threshold marker tick is RED (t.Bad) 2px × 11px on ALL 6 rows!
						barCol := t.Good
						switch g.Severity {
						case domain.SeverityApproaching:
							barCol = t.Warn
						case domain.SeverityBreached:
							barCol = t.Bad
						case domain.SeverityNoData:
							barCol = t.Mute
						}
						ui.Column(c).WidthPercent(33).Padding(0, 24, 0, 0).Gap(6).Children(func() {
							curStr := "—"
							curVal := 0.0
							if g.Actual != nil {
								curVal = *g.Actual
								curStr = fmt.Sprintf("%.1f%%", curVal)
							}
							ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
								ui.Text(c, curStr).FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
								op := "≤"
								if g.IsMinimum {
									op = "≥"
								}
								ui.Textf(c, "%s %.0f%%", op, g.Limit).FontSize(12).FontFeatures("tnum").TextColor(t.Mute)
							})
							ui.Box(c).Height(5).FillWidth().Draw(func(p *ui.Painter, r ui.Rect) {
								p.Fill(r, t.Hair, 2.5)
								scaleMax := math.Max(g.Max, math.Max(curVal*1.15, math.Max(g.Limit*1.25, 25)))
								limFrac := float32(math.Min(0.96, math.Max(0.04, g.Limit/scaleMax)))
								curFrac := float32(math.Min(1.0, math.Max(0, curVal/scaleMax)))

								// R1-1: For minimum-floor guardrail (最低现金占比 ≥), keep left danger zone (0..limFrac) visibly tinted
								// even when current cash is healthy (curFrac > limFrac) by painting safe green surplus from limFrac..curFrac.
								if g.IsMinimum {
									dangerTint := ui.RGBA(t.Bad.R, t.Bad.G, t.Bad.B, 0.24)
									if !t.Dark {
										dangerTint = ui.RGBA(t.Bad.R, t.Bad.G, t.Bad.B, 0.20)
									}
									p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(2, limFrac*r.W), H: r.H}, dangerTint, 2.5)
									if g.Actual != nil && curFrac > 0 {
										if curFrac <= limFrac {
											p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(4, curFrac*r.W), H: r.H}, barCol, 2.5)
										} else {
											sx := r.X + limFrac*r.W
											p.Fill(ui.Rect{X: sx, Y: r.Y, W: max(4, (curFrac-limFrac)*r.W), H: r.H}, barCol, 2.5)
										}
									}
								} else if g.Actual != nil && curFrac > 0 {
									p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(4, curFrac*r.W), H: r.H}, barCol, 2.5)
								}
								// Red vertical threshold tick marker (t.Bad, 2px × 11px)
								mx := r.X + limFrac*r.W
								p.Fill(ui.Rect{X: mx - 1, Y: r.Y - 3, W: 2, H: r.H + 6}, t.Bad, 1)
							})
						})

						// P1-12: Horizontal Slider + bold percentage readout!
						ui.Row(c).WidthPercent(20).Gap(10).AlignItems(ui.Center).Children(func() {
							if limitPtr != nil {
								if components.ThresholdSlider(c, "gr-sl-"+g.ID, limitPtr, g.Min, g.Max, t) {
									*limitPtr = math.Round(*limitPtr)
									s.RiskDirty = true
									s.RiskSavedToast = false
								}
							}
							ui.Row(c).Width(38).Justify(ui.End).Children(func() {
								ui.Textf(c, "%.0f%%", g.Limit).FontSize(13).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink).SingleLine()
							})
						})

						// Compact Right-Aligned Status Pill
						ui.Row(c).Grow(1).Justify(ui.End).AlignItems(ui.Center).Children(func() {
							lbl, tone := i18n.T(s.Language, "无数据", "No Data"), "mute"
							switch g.Severity {
							case domain.SeverityNormal:
								lbl, tone = i18n.T(s.Language, "正常", "OK"), "good"
							case domain.SeverityApproaching:
								lbl, tone = i18n.T(s.Language, "临界", "Near"), "warn"
							case domain.SeverityBreached:
								lbl, tone = i18n.T(s.Language, "超限", "Breach"), "bad"
							}
							components.StatusBadge(c, lbl, tone, t)
						})
					})
				}
			})
		})
	})
}

func guardrailLimitPtr(rp *domain.RiskProfile, id string) *float64 {
	switch id {
	case "single":
		return &rp.PositionLimit
	case "highvol":
		return &rp.RiskAssetLimit
	case "crypto":
		return &rp.CryptoLimit
	case "fx":
		return &rp.ForeignCurrencyLimit
	case "cash":
		return &rp.LiquidityMinimum
	case "drawdown":
		return &rp.MaxDrawdownLimit
	default:
		return nil
	}
}

func indexOf(list []string, target string) int {
	for i, s := range list {
		if s == target {
			return i
		}
	}
	return 0
}
