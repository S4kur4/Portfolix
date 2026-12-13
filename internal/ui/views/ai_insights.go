package views

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/S4kur4/Portfolix/internal/ai"
	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/storage"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/charts"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/egoist/mygo/ui"
)

// AIInsightsView renders the Portfolix v0.2.0 AI Research Workspace.
func AIInsightsView(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).Fill().Children(func() {
		// Top 56px Dot-Banner Header (0 top border avoids doubling with 56px toolbar's 1px bottom hairline)
		ui.Row(c).Height(56).FillWidth().Padding(0, 28).AlignItems(ui.Center).Justify(ui.SpaceBetween).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).
			Draw(func(p *ui.Painter, r ui.Rect) {
				charts.DrawDotBanner(p, r, t)
			}).Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				components.PortfolixLogo(c, 30, true, t)
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, "Portfolix Agent").FontSize(14).FontWeight(600).TextColor(t.Ink)
					ui.Textf(c, "%s · %s", s.AICfg.Style, s.AICfg.Mode).FontSize(11.5).TextColor(t.Mute)
				})
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				memBtn := ui.ButtonBase(c.Key("ai-open-mem")).Height(30).Padding(0, 14).Radius(999).
					Background(t.Card).BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				if memBtn.Hovered() {
					memBtn.BorderColor(t.Ink2)
				}
				memBtn.Children(func() {
					ui.Text(c, i18n.T(s.Language, "投研记忆", "Memory")).FontSize(12).FontWeight(450).TextColor(t.Ink2)
				})
				if memBtn.Clicked() {
					s.OpenSheet(app.SheetMemory)
				}

				histBtn := ui.ButtonBase(c.Key("ai-hist-btn")).Height(30).Padding(0, 14).Radius(999).
					Background(t.Card).BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Center).Gap(6).Cursor(ui.CursorPointer)
				if histBtn.Hovered() || s.HistoryOpen {
					histBtn.BorderColor(t.Ink2)
				}
				histBtn.Children(func() {
					ui.Text(c, i18n.T(s.Language, "历史话题", "History")).FontSize(12).FontWeight(450).TextColor(t.Ink2)
					ui.Textf(c, "%d", len(s.Topics)).FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute)
				})
				if histBtn.Clicked() {
					s.HistoryOpen = !s.HistoryOpen
					s.ClearConfirm = false
				}
				ui.PopoverBase(c.Key("ai-hist-pop"), histBtn, &s.HistoryOpen, func(panel ui.Element) {
					shadowA := float32(0.18)
					if t.Dark {
						shadowA = 0.42
					}
					panel.Shadow(0, 14, 34, -8, ui.RGBA(0, 0, 0, shadowA)).Children(func() {
						renderAIHistoryPopover(c, s, t)
					})
				})

				newBtn := ui.ButtonBase(c.Key("ai-new-chat")).Height(30).Padding(0, 14).Radius(999).
					Background(t.Surface2).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				if newBtn.Hovered() {
					newBtn.Background(t.MenuHover)
				}
				newBtn.Children(func() {
					ui.Text(c, i18n.T(s.Language, "新建对话", "New Chat")).FontSize(12).FontWeight(500).TextColor(t.Ink)
				})
				if newBtn.Clicked() {
					if s.AIStreaming && s.AICancel != nil {
						s.AICancel()
						s.AIStreaming = false
					}
					if s.VoiceRecording && s.OnStopVoiceInput != nil {
						s.OnStopVoiceInput()
					}
					s.ActiveTopicID = ""
					s.ClearAIMessageLaunch()
					s.ComposerText = ""
					s.AICtxMenuMsgID = ""
					s.AIChatScroll.Y = 0
				}
			})
		})

		// Conversation Scroll Area: auto-follow bottom on send and during streaming (unless user manually scrolled up).
		if s.AIScrollPinFrames > 0 {
			s.AIChatScroll.Y = math.MaxFloat32
			s.AIScrollPinFrames--
		} else if s.AIStreaming && (s.AIChatScroll.MaxY <= 0 || s.AIChatScroll.Y >= s.AIChatScroll.MaxY-64) {
			s.AIChatScroll.Y = math.MaxFloat32
		}
		ui.Scroll(c.Key("ai-messages-scroll")).TrackScroll(&s.AIChatScroll).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(24, 28, 36, 28).AlignItems(ui.Center).Children(func() {
				ui.Column(c).FillWidth().MaxWidth(820).Gap(20).Children(func() {
					topic := s.ActiveTopic()
					if topic == nil || len(topic.Messages) == 0 {
						renderAIWelcome(c, s, t)
						return
					}
					for idx := range topic.Messages {
						renderAIMessage(c, s, &topic.Messages[idx], idx, t)
					}
				})
			})
		})

		// Bottom Auto-Growing Multi-Line Composer (1-5 lines)
		ui.Box(c).FillWidth().Padding(14, 28, 16, 28).BorderWidth(1, 0, 0, 0).BorderColor(t.Hair).AlignItems(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(820).Padding(12, 16).Radius(14).
				Background(t.Card).BorderWidth(1).BorderColor(t.Hair).Gap(10).Children(func() {
				ui.TextAreaBase(c.Key("ai-composer-ta"), &s.ComposerText).
					FillWidth().Lines(1, 5).FontSize(13.5).TextColor(t.Ink).Cursor(ui.CursorText).
					Label("AI 投研输入框").
					Placeholder(i18n.T(s.Language, "输入问题，结合当前持仓与风险护栏进行分析…（Enter 发送，⇧Enter 换行）", "Ask about your portfolio, drawdowns, or allocation… (Enter to send, ⇧Enter for newline)")).
					OnTextKey(func(k ui.TextKey) bool {
						if k.Key == ui.KeyEnter && k.Mods == 0 {
							s.ComposerText = k.Text()
							s.SendAIMessage()
							k.SetText("")
							return true
						}
						return false
					})

				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					// Left: Unified Model selector + Mode selector (P1-D) + Shortcut hint
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						modelOpts := s.LLMModelOptions()
						modelIdx := 0
						for i, m := range modelOpts {
							if m == s.AICfg.Model {
								modelIdx = i
							}
						}
						if components.CompactPillDropdown(c, "ai-model-btn", modelOpts, &modelIdx, &s.ModelOpen, t) {
							s.AICfg.Model = modelOpts[modelIdx]
							s.SavePreference("ai.model", s.AICfg.Model)
						}

						aiModes := []ai.AnalysisMode{ai.ModeBasic, ai.ModeWebResearch}
						modeLabels := []string{string(ai.ModeBasic), string(ai.ModeWebResearch)}
						modeIdx := 0
						if s.AICfg.Mode == ai.ModeWebResearch {
							modeIdx = 1
						}
						if components.CompactPillDropdown(c, "ai-mode-btn", modeLabels, &modeIdx, &s.ModeOpen, t) {
							s.AICfg.Mode = aiModes[modeIdx]
							s.SavePreference("ai.mode", string(s.AICfg.Mode))
						}

						ui.Text(c, i18n.T(s.Language, "⇧Enter 换行 · 点击麦克风语音", "⇧Enter newline · Click mic for voice")).FontSize(11).TextColor(t.Mute)
					})

					// Right: Unified morphing voice button (.ai-voice-morph: 28×28 circle -> waveform+timer+stop capsule) + Send / Stop button
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						vBtn := components.VoiceMorphButton(c, "ai-voice-btn", s.VoiceRecording, s.VoiceElapsedSec, s.VoiceLevel, s.Language == domain.LangEN, t, s.ReducedMotion)
						if vBtn.Clicked() {
							if s.OnToggleVoiceInput != nil {
								s.OnToggleVoiceInput()
							} else {
								s.VoiceRecording = !s.VoiceRecording
								if s.VoiceRecording && s.VoiceElapsedSec == 0 {
									s.VoiceElapsedSec = 1
								} else if !s.VoiceRecording {
									s.VoiceElapsedSec = 0
								}
							}
						}

						if s.AIStreaming {
							stopBtn := ui.ButtonBase(c.Key("ai-stop-btn")).Height(28).Padding(0, 14).Radius(999).
								Background(t.Surface2).AlignItems(ui.Center).Gap(6).Cursor(ui.CursorPointer)
							stopBtn.Children(func() {
								ui.Box(c).Size(8, 8).Radius(2).Background(t.Ink)
								ui.Text(c, i18n.T(s.Language, "停止", "Stop")).FontSize(12).FontWeight(600).TextColor(t.Ink).SingleLine().Translate(0, -1)
							})
							if stopBtn.Clicked() {
								s.SendAIMessage()
							}
						} else {
							sendDis := strings.TrimSpace(s.ComposerText) == ""
							sendCur := ui.CursorPointer
							if sendDis {
								sendCur = ui.CursorNotAllowed
							}
							sendBtn := ui.ButtonBase(c.Key("ai-send-btn")).Height(28).Padding(0, 16).Radius(999).
								Background(t.Accent).AlignItems(ui.Center).Disabled(sendDis).Cursor(sendCur)
							sendBtn.Children(func() {
								ui.Text(c, i18n.T(s.Language, "发送", "Send")).FontSize(12).FontWeight(600).TextColor(t.AccentInk).SingleLine().Translate(0, -1)
							})
							if sendBtn.Clicked() {
								s.SendAIMessage()
							}
						}
					})
				})
			})
		})
	})

	if s.AICtxMenuMsgID != "" && s.ActiveSheet == app.SheetNone {
		renderAIMessageContextMenu(c, s, t)
	}
}

func renderAIWelcome(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).FillWidth().Padding(32, 0).AlignItems(ui.Center).Gap(20).Children(func() {
		components.PortfolixLogo(c, 44, true, t)
		ui.Column(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, i18n.T(s.Language, "有什么可以帮你分析？", "How can I analyze your portfolio?")).FontSize(22).FontWeight(700).TextColor(t.Ink)
			ui.Text(c, i18n.T(s.Language, "结合当前持仓与风险偏好分析你的投资组合", "Analyze your portfolio with holdings and risk preferences")).FontSize(13).TextColor(t.Mute)
		})

		// Readiness Row
		llmKey, _ := s.Creds.Read(storage.CredLLM)
		enabledSearch := 0
		for _, sp := range s.SearchProviders {
			if sp.Enabled {
				enabledSearch++
			}
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if len(s.Positions) > 0 {
				components.StatusBadge(c, fmt.Sprintf(i18n.T(s.Language, "持仓数据已就绪 (%d)", "Holdings Ready (%d)"), len(s.Positions)), "good", t)
			} else {
				components.StatusBadge(c, i18n.T(s.Language, "尚未添加持仓", "No Holdings Yet"), "warn", t)
			}
			llmBtn := ui.ButtonBase(c.Key("ready-llm")).Background(ui.Transparent)
			llmBtn.Children(func() {
				if llmKey != "" {
					components.StatusBadge(c, i18n.T(s.Language, "DeepSeek API 已配置", "DeepSeek Ready"), "good", t)
				} else {
					components.StatusBadge(c, i18n.T(s.Language, "配置 DeepSeek API", "Configure DeepSeek"), "warn", t)
				}
			})
			if llmBtn.Clicked() {
				s.OpenSheet(app.SheetLLM)
			}
			srchBtn := ui.ButtonBase(c.Key("ready-search")).Background(ui.Transparent)
			srchBtn.Children(func() {
				if enabledSearch > 0 {
					components.StatusBadge(c, fmt.Sprintf(i18n.T(s.Language, "搜索 API 已启用 %d 个", "%d Search Sources On"), enabledSearch), "good", t)
				} else {
					components.StatusBadge(c, i18n.T(s.Language, "搜索 API 未启用", "Search Off"), "mute", t)
				}
			})
			if srchBtn.Clicked() {
				s.OpenSheet(app.SheetSearch)
			}
		})

		// Quick Prompt Chips
		prompts := []string{
			"如果港股与美股同时回调 15%，组合回撤多少？",
			"外币占比已达临界区，下一步加仓如何优化？",
			"结合风险护栏复盘当前持仓结构与防御缓冲是否充足。",
		}
		ui.Column(c).Gap(8).AlignItems(ui.Center).Children(func() {
			for i, pr := range prompts {
				chip := ui.ButtonBase(c.Key(fmt.Sprintf("ai-chip-%d", i))).Height(32).Padding(0, 14).Radius(999).
					Background(t.Card).BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				if chip.Hovered() {
					chip.BorderColor(t.Ink2)
				}
				chip.Children(func() {
					ui.Text(c, pr).FontSize(12).FontWeight(450).TextColor(t.Ink2)
				})
				if chip.Clicked() {
					s.ComposerText = pr
				}
			}
		})

		ui.Text(c, i18n.T(s.Language, "内容由 AI 基于当前持仓与公开信息生成，仅供参考，不构成投资建议。", "Generated by AI based on local holdings and public data. For reference only, not investment advice.")).
			FontSize(11).TextColor(t.Mute)
	})
}

func renderAIHistoryPopover(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).Width(272).Padding(10).Radius(12).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).Gap(6).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(0, 6).Children(func() {
			ui.Textf(c, i18n.T(s.Language, "近期对话（%d）", "Recent (%d)"), len(s.Topics)).FontSize(11).TextColor(t.Mute)
			if len(s.Topics) > 0 {
				clrLbl := i18n.T(s.Language, "清空所有", "Clear All")
				clrCol := t.Mute
				if s.ClearConfirm {
					clrLbl = i18n.T(s.Language, "确认清空？", "Confirm Clear?")
					clrCol = t.Bad
				}
				clrBtn := ui.ButtonBase(c.Key("ai-clear-all")).Background(ui.Transparent).Cursor(ui.CursorPointer)
				clrBtn.Children(func() { ui.Text(c, clrLbl).FontSize(11).FontWeight(500).TextColor(clrCol) })
				if clrBtn.Clicked() {
					if !s.ClearConfirm {
						s.ClearConfirm = true
					} else {
						s.ClearAllTopics()
					}
				}
			}
		})
		if len(s.Topics) == 0 {
			ui.Text(c, i18n.T(s.Language, "暂无历史话题", "No history yet")).FontSize(12).TextColor(t.Mute).Padding(16, 0).Margin(ui.Auto)
			return
		}
		delIdx := -1
		for i, tp := range s.Topics {
			cur := tp.ID == s.ActiveTopicID
			bg, fg := ui.Transparent, t.Ink
			if cur {
				bg, fg = t.AccentSoft, t.AccentText
			}
			row := ui.Row(c.Key("tp-"+tp.ID)).Height(34).FillWidth().Padding(0, 8).Radius(8).AlignItems(ui.Center).Justify(ui.SpaceBetween)
			if !cur && row.Hovered() {
				bg = t.MenuHover
			}
			row.Background(bg)
			row.Children(func() {
				pick := ui.ButtonBase(c.Key("tpp-" + tp.ID)).Grow(1).Background(ui.Transparent).Cursor(ui.CursorPointer)
				pick.Children(func() { ui.Text(c, tp.Title).FontSize(12).FontWeight(450).TextColor(fg).SingleLine() })
				if pick.Clicked() {
					s.ActiveTopicID = tp.ID
					s.ClearAIMessageLaunch()
					s.HistoryOpen = false
					s.AICtxMenuMsgID = ""
					s.AIScrollPinFrames = 2
				}
				del := ui.ButtonBase(c.Key("tpd-" + tp.ID)).Size(20, 20).Radius(999).Background(ui.Transparent).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
				del.Children(func() { ui.Text(c, "✕").FontSize(10).TextColor(t.Mute) })
				if del.Clicked() {
					delIdx = i
				}
			})
		}
		if delIdx >= 0 {
			s.DeleteTopic(s.Topics[delIdx].ID)
		}
	})
}

// applyMessageLaunchMotion animates newly sent User (.msg-launch-user) and AI (.msg-launch-ai)
// messages following Portfolix-v0.2.0-Design-Spec.html:
//   - User bubble: 210ms cubic-bezier(0.32, 0.72, 0, 1), origin bottom-right, opacity 0->1, translateY 10->0, scale 0.96->1
//   - AI reply:    210ms cubic-bezier(0.32, 0.72, 0, 1) (+35ms natural stagger), opacity 0->1, translateY 8->0
//   - ReducedMotion: 120ms soft opacity-only fade (0.4->1) with zero displacement or scaling.
func applyMessageLaunchMotion(c *ui.Context, s *app.State, el ui.Element, msgID string, isUser bool) {
	if isUser {
		if msgID == "" || msgID != s.LastLaunchedUserMsgID {
			return
		}
	} else {
		if msgID == "" || msgID != s.LastLaunchedAIMsgID {
			return
		}
	}
	if s.LastLaunchAt.IsZero() {
		s.LastLaunchAt = c.Now()
	}
	elapsed := c.Now().Sub(s.LastLaunchAt)
	if elapsed < 0 {
		elapsed = 0
	}
	if s.ReducedMotion {
		const dur = 120 * time.Millisecond
		if elapsed >= dur {
			if isUser {
				s.LastLaunchedUserMsgID = ""
			} else {
				s.LastLaunchedAIMsgID = ""
			}
			return
		}
		raw := float32(elapsed) / float32(dur)
		eased := components.StandardEase(raw)
		el.Opacity(0.4 + 0.6*eased)
		c.AnimationFrame()
		return
	}

	const dur = 210 * time.Millisecond
	if isUser {
		if elapsed >= dur {
			s.LastLaunchedUserMsgID = ""
			return
		}
		raw := float32(elapsed) / float32(dur)
		eased := components.StandardEase(raw)
		sc := 0.96 + 0.04*eased
		dy := 10 * (1 - eased)
		el.TransformOrigin(1, 1).Opacity(0.01 + 0.99*eased).Scale(sc, sc).Translate(0, dy)
		c.AnimationFrame()
		return
	}

	const delay = 35 * time.Millisecond
	if elapsed >= delay+dur {
		s.LastLaunchedAIMsgID = ""
		return
	}
	if elapsed < delay {
		el.Opacity(0.01).Translate(0, 8)
		c.AnimationFrame()
		return
	}
	raw := float32(elapsed-delay) / float32(dur)
	eased := components.StandardEase(raw)
	el.Opacity(0.01 + 0.99*eased).Translate(0, 8*(1-eased))
	c.AnimationFrame()
}

func renderAIMessage(c *ui.Context, s *app.State, msg *ai.ChatMessage, idx int, t theme.Tokens) {
	if msg.Role == "user" {
		ui.Row(c.Key(fmt.Sprintf("usrmsg-%d-%s", idx, msg.ID))).FillWidth().Justify(ui.End).Children(func() {
			bubble := ui.Box(c.Key("usr-bub-"+msg.ID)).MaxWidth(560).Padding(10, 16).Radius(16).Background(t.Accent).Selectable().Cursor(ui.CursorText)
			applyMessageLaunchMotion(c, s, bubble, msg.ID, true)
			bubble.Children(func() {
				ui.Text(c, msg.Text).FontSize(13.5).LineHeight(1.65).FontWeight(500).TextColor(t.AccentInk)
			})
			bubble.ContextMenu(func(*ui.Menu) {
				openAIMessageContextMenu(s, bubble, msg.ID, true, msg.Text, joinSelectedTexts(bubble.SelectedTexts()))
			})
			if bubble.RightClicked() {
				openAIMessageContextMenu(s, bubble, msg.ID, true, msg.Text, joinSelectedTexts(bubble.SelectedTexts()))
			}
		})
		return
	}

	aiRow := ui.Row(c.Key(fmt.Sprintf("aimsg-%d-%s", idx, msg.ID))).FillWidth().Gap(12).AlignItems(ui.Start)
	applyMessageLaunchMotion(c, s, aiRow, msg.ID, false)
	aiRow.Children(func() {
		components.PortfolixLogo(c, 28, true, t)
		ui.Column(c).Grow(1).Gap(10).Children(func() {
			if msg.Streaming {
				ui.Row(c).Height(26).Padding(0, 12).Radius(999).Background(t.Surface2).AlignItems(ui.Center).Gap(8).Unselectable().Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(t.AccentText)
					ui.Text(c, msg.LiveStep).FontSize(12).TextColor(t.Ink2)
				})
				if msg.Text != "" {
					streamBox := ui.Column(c.Key("ai-stream-" + msg.ID)).FillWidth().Selectable().Cursor(ui.CursorText)
					streamBox.Children(func() {
						ui.Text(c, msg.Text).FontSize(13.5).LineHeight(1.75).TextColor(t.Ink)
					})
				}
				return
			}

			// P1-10: Compact hug-content Collapsible Steps Pill (never stretched full width)
			if len(msg.Steps) > 0 {
				open := s.ExpandedSteps[msg.ID]
				ui.Row(c).FillWidth().Justify(ui.Start).Unselectable().Children(func() {
					pill := ui.ButtonBase(c.Key("steps-btn-" + msg.ID)).Height(26).Padding(0, 12).Radius(999).
						Background(t.Surface2).AlignItems(ui.Center).Gap(7).Cursor(ui.CursorPointer)
					if pill.Hovered() {
						pill.Background(t.MenuHover)
					}
					pill.Children(func() {
						components.VectorIcon(c, components.IconCheck, 12, 2.0, t.Good)
						ui.Textf(c, i18n.T(s.Language, "已完成 %d 步投研", "Completed %d research steps"), len(msg.Steps)).FontSize(12).TextColor(t.Ink2).SingleLine()
						deg := float32(0)
						if open {
							deg = 180
						}
						components.VectorIcon(c, components.IconChevD, 12, 1.8, t.Mute).Rotate(deg)
					})
					if pill.Clicked() {
						s.ExpandedSteps[msg.ID] = !open
					}
				})
				if open {
					ui.Column(c).FillWidth().Padding(10, 14).Radius(10).Background(t.Surface2).BorderWidth(1).BorderColor(t.Hair2).Gap(5).Unselectable().Children(func() {
						for si, st := range msg.Steps {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								components.VectorIcon(c, components.IconCheck, 12, 2.0, t.Good)
								ui.Textf(c, "%d. %s", si+1, st).FontSize(12).TextColor(t.Ink2)
							})
						}
					})
				}
			}

			if msg.Kind == "prose" {
				// Archetype 2: Editorial Follow-up Prose (NO outer card box) with unified 13.5px Ink typography,
				// ordered Markdown blocks (headings, paragraphs, bullets, numbered lists), and inline .ai-cite-link pills.
				proseBody := ui.Column(c.Key("ai-prose-" + msg.ID)).FillWidth().Gap(10).Selectable().Cursor(ui.CursorText)
				proseBody.Children(func() {
					if len(msg.Blocks) > 0 {
						renderContentBlocks(c, "blk-"+msg.ID, msg.Blocks, msg.SourceLinks, s, t)
					} else {
						for pi, p := range msg.Paragraphs {
							renderRichParagraph(c, fmt.Sprintf("p-%s-%d", msg.ID, pi), p, msg.SourceLinks, s, 13.5, 1.75, t.Ink, t)
						}
						for bi, b := range msg.Bullets {
							renderLegacyBulletOrHeading(c, fmt.Sprintf("b-%s-%d", msg.ID, bi), b, msg.SourceLinks, s, t)
						}
						if msg.Closing != "" {
							renderRichParagraph(c, "cls-"+msg.ID, msg.Closing, msg.SourceLinks, s, 13.5, 1.75, t.Ink, t)
						}
					}
				})
				proseBody.ContextMenu(func(*ui.Menu) {
					openAIMessageContextMenu(s, proseBody, msg.ID, false, fullMessageCopyText(msg), joinSelectedTexts(proseBody.SelectedTexts()))
				})
				if proseBody.RightClicked() {
					openAIMessageContextMenu(s, proseBody, msg.ID, false, fullMessageCopyText(msg), joinSelectedTexts(proseBody.SelectedTexts()))
				}
				renderAIMessageFooter(c, s, msg, t)
				return
			}

			// Archetype 1: Full Structured Report Card with container-wide selection & right-click copy menu.
			cardCol := ui.Column(c.Key("ai-card-" + msg.ID)).FillWidth().Padding(20).Radius(12).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).Gap(14).Selectable()
			cardCol.Children(func() {
				if msg.Intro != "" {
					renderRichParagraph(c, "intro-"+msg.ID, msg.Intro, msg.SourceLinks, s, 13.5, 1.75, t.Ink, t)
				}
				if len(msg.Metrics) > 0 {
					shownMetrics := msg.Metrics
					if len(shownMetrics) > 4 {
						shownMetrics = shownMetrics[:4]
					}
					ui.Row(c).FillWidth().Radius(10).Background(t.Canvas).BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Stretch).Children(func() {
						for mi, mt := range shownMetrics {
							col := t.AccentText
							switch mt.Tone {
							case "up":
								col = t.Up
							case "down":
								col = t.Down
							case "warn":
								col = t.Warn
							case "stock":
								col = t.Classes[theme.ClassStock].Main
							case "crypto":
								col = t.Classes[theme.ClassCrypto].Main
							case "cash":
								col = t.Classes[theme.ClassCash].Main
							}
							bwRight := float32(1)
							if mi == len(shownMetrics)-1 {
								bwRight = 0
							}
							ui.Column(c).Grow(1).Padding(14).BorderWidth(0, bwRight, 0, 0).BorderColor(t.Hair).Gap(4).Children(func() {
								ui.Text(c, mt.Label).FontSize(11).TextColor(t.Mute)
								ui.Text(c, mt.Value).FontSize(24).FontWeight(700).FontFeatures("tnum").TextColor(col)
								ui.Text(c, mt.Sub).FontSize(11.5).TextColor(t.Ink2)
							})
						}
					})
				}
				for aiIdx, al := range msg.Alerts {
					ui.Row(c).FillWidth().Padding(10, 14).Radius(10).Background(t.WarnWash).Gap(8).AlignItems(ui.Start).Children(func() {
						// Match first-line box height (13 * 1.65 ≈ 21.5px) so icon is centered on both 1-line and multi-line alerts.
						ui.Row(c).Height(21).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
							components.VectorIcon(c, components.IconWarn, 15, 1.8, t.Warn)
						})
						ui.Box(c).Grow(1).MinWidth(0).Children(func() {
							renderAlertRichText(c, fmt.Sprintf("al-%s-%d", msg.ID, aiIdx), al.Asset, al.Text, msg.SourceLinks, s, t)
						})
					})
				}
				if len(msg.Rebalances) > 0 {
					ui.Column(c).FillWidth().Radius(10).Background(t.Canvas).BorderWidth(1).BorderColor(t.Hair2).Children(func() {
						ui.Text(c, i18n.T(s.Language, "调仓与仓位建议", "Rebalance Suggestions")).FontSize(11).FontWeight(500).TextColor(t.Mute).Padding(8, 14)
						for ri, rb := range msg.Rebalances {
							ui.Column(c).FillWidth().Padding(10, 14).BorderWidth(1, 0, 0, 0).BorderColor(t.Hair2).Gap(6).Children(func() {
								ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
									ui.Row(c).Height(22).Padding(0, 9).Radius(999).Background(t.AccentSoft).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
										ui.Text(c, rb.Action).FontSize(11).FontWeight(500).TextColor(t.AccentText).SingleLine()
									})
									ui.Text(c, rb.Asset).FontSize(13).FontWeight(600).TextColor(t.Ink).SingleLine()
								})
								renderRichParagraph(c, fmt.Sprintf("rb-%s-%d", msg.ID, ri), rb.Note, msg.SourceLinks, s, 13, 1.65, t.Ink, t)
							})
						}
					})
				}
				if len(msg.Blocks) > 0 {
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						renderContentBlocks(c, "cblk-"+msg.ID, msg.Blocks, msg.SourceLinks, s, t)
					})
				} else if len(msg.Bullets) > 0 {
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						for bi, b := range msg.Bullets {
							renderLegacyBulletOrHeading(c, fmt.Sprintf("cb-%s-%d", msg.ID, bi), b, msg.SourceLinks, s, t)
						}
					})
				}
				if msg.ExtractedMemory != "" && !msg.MemoryUndone {
					ui.Row(c).FillWidth().Padding(8, 12).Radius(8).Background(t.AccentSoft).Justify(ui.SpaceBetween).AlignItems(ui.Center).Unselectable().Children(func() {
						ui.Text(c, msg.ExtractedMemory).FontSize(11.5).TextColor(t.AccentText).SingleLine().Grow(1)
						undoBtn := ui.ButtonBase(c.Key("undo-mem-" + msg.ID)).Background(ui.Transparent)
						undoBtn.Children(func() { ui.Text(c, i18n.T(s.Language, "撤销", "Undo")).FontSize(11.5).FontWeight(600).TextColor(t.AccentText) })
						if undoBtn.Clicked() {
							msg.MemoryUndone = true
						}
					})
				}
				ui.Box(c).Height(1).FillWidth().Background(t.Hair2)
				renderAIMessageFooter(c, s, msg, t)
			})
			cardCol.ContextMenu(func(*ui.Menu) {
				openAIMessageContextMenu(s, cardCol, msg.ID, false, fullMessageCopyText(msg), joinSelectedTexts(cardCol.SelectedTexts()))
			})
			if cardCol.RightClicked() {
				openAIMessageContextMenu(s, cardCol, msg.ID, false, fullMessageCopyText(msg), joinSelectedTexts(cardCol.SelectedTexts()))
			}
		})
	})
}

func renderAIMessageFooter(c *ui.Context, s *app.State, msg *ai.ChatMessage, t theme.Tokens) {
	ui.Column(c).FillWidth().Gap(8).Unselectable().Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				srcCount := len(msg.SourceLinks)
				if srcCount == 0 {
					srcCount = len(msg.Sources)
				}
				if srcCount > 0 {
					srcBtn := ui.ButtonBase(c.Key("src-tog-" + msg.ID)).Background(ui.Transparent).AlignItems(ui.Center).Gap(4).Cursor(ui.CursorPointer)
					srcBtn.Children(func() {
						ui.Textf(c, i18n.T(s.Language, "参考来源 (%d)", "Sources (%d)"), srcCount).FontSize(11.5).FontWeight(500).TextColor(t.AccentText)
						deg := float32(0)
						if s.ExpandedSources[msg.ID] {
							deg = 180
						}
						components.VectorIcon(c, components.IconChevD, 11, 1.8, t.AccentText).Rotate(deg)
					})
					if srcBtn.Clicked() {
						s.ExpandedSources[msg.ID] = !s.ExpandedSources[msg.ID]
					}
				}
				ui.Text(c, i18n.T(s.Language, "仅供参考，不构成投资建议。", "For reference only, not investment advice.")).FontSize(11.5).TextColor(t.Mute)
			})

			// P1-11 & M-5: Copy (1500ms morph to ✓ 已复制) + Regenerate action buttons
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				regenBtn := ui.ButtonBase(c.Key("ai-regen-" + msg.ID)).Height(24).Padding(0, 10).Radius(999).Background(t.Surface2).
					AlignItems(ui.Center).Gap(5).Cursor(ui.CursorPointer)
				if regenBtn.Hovered() {
					regenBtn.Background(t.MenuHover)
				}
				regenBtn.Children(func() {
					components.VectorIcon(c, components.IconRegenerate, 11.5, 1.9, t.Ink2)
					ui.Text(c, i18n.T(s.Language, "重新生成", "Regenerate")).FontSize(11.5).FontWeight(450).TextColor(t.Ink2).SingleLine()
				})
				if regenBtn.Clicked() {
					s.RegenerateAIMessage(msg.ID)
				}

				cpKey := "ai-cp-" + msg.ID
				copied := s.IsCopied(cpKey, c.Now())
				if copied {
					c.AnimationFrame()
				}
				copyBtn := ui.ButtonBase(c.Key(cpKey)).Height(24).Padding(0, 10).Radius(999).Background(t.Surface2).AlignItems(ui.Center).Gap(4).Cursor(ui.CursorPointer)
				if copyBtn.Hovered() {
					copyBtn.Background(t.MenuHover)
				}
				copyBtn.Children(func() {
					if copied {
						components.VectorIcon(c, components.IconCheck, 11, 2.2, t.Good)
						ui.Text(c, i18n.T(s.Language, "已复制", "Copied")).FontSize(11.5).FontWeight(500).TextColor(t.Good).SingleLine()
					} else {
						ui.Text(c, i18n.T(s.Language, "复制", "Copy")).FontSize(11.5).FontWeight(450).TextColor(t.Ink2).SingleLine()
					}
				})
				if copyBtn.Clicked() {
					if s.OnCopyClipboard != nil {
						s.OnCopyClipboard(fullMessageCopyText(msg))
					}
					s.MarkCopied(cpKey)
					s.ShowToast("已复制到剪贴板")
				}
			})
		})

		if s.ExpandedSources[msg.ID] {
			if len(msg.SourceLinks) > 0 {
				const perRow = 3
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					for start := 0; start < len(msg.SourceLinks); start += perRow {
						end := start + perRow
						if end > len(msg.SourceLinks) {
							end = len(msg.SourceLinks)
						}
						ui.Row(c).FillWidth().Gap(8).Children(func() {
							for _, sl := range msg.SourceLinks[start:end] {
								card := ui.ButtonBase(c.Key(fmt.Sprintf("sl-%s-%d", msg.ID, sl.Index))).Grow(1).MinWidth(0).Padding(8, 10).Radius(10).
									Background(t.Card).BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Start).Cursor(ui.CursorPointer)
								if card.Hovered() {
									card.BorderColor(t.Ink2)
								}
								card.Children(func() {
									ui.Column(c).FillWidth().Gap(4).Children(func() {
										ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
											ui.Row(c).Gap(6).AlignItems(ui.Center).Grow(1).MinWidth(0).Children(func() {
												ui.Row(c).Height(18).MinWidth(18).Padding(0, 6).Radius(999).Shrink(0).Background(t.AccentSoft).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
													ui.Textf(c, "%d", sl.Index).FontSize(10).FontWeight(600).TextColor(t.AccentText).SingleLine()
												})
												ui.Text(c, sl.Domain).Font("monospace").FontSize(10.5).TextColor(t.Mute).SingleLine()
											})
											components.VectorIcon(c, components.IconExtLink, 11, 1.8, t.Mute)
										})
										ui.Text(c, sl.Title).FontSize(11.5).FontWeight(450).TextColor(t.Ink).SingleLine()
									})
								})
								if card.Clicked() && s.OnOpenExternalURL != nil {
									s.OnOpenExternalURL(sl.URL)
								}
							}
							// Pad final partial row so card widths remain uniform across rows.
							for pad := end - start; pad < perRow && len(msg.SourceLinks) > perRow; pad++ {
								ui.Box(c).Grow(1).MinWidth(0)
							}
						})
					}
				})
			} else if len(msg.Sources) > 0 {
				ui.Row(c).Gap(6).Wrap().Children(func() {
					for _, src := range msg.Sources {
						ui.Row(c).Height(24).Padding(0, 10).Radius(999).Background(t.Surface2).BorderWidth(1).BorderColor(t.Hair2).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
							ui.Text(c, src).FontSize(11).TextColor(t.Ink2).SingleLine()
						})
					}
				})
			}
		}
	})
}

type inlineToken struct {
	text    string
	bold    bool
	citeIdx int // > 0 for [N] inline citation pill
}

func tokenizeInlineMarkdown(text string) []inlineToken {
	var tokens []inlineToken
	flushPlain := func(seg string, bold bool) {
		rem := seg
		for {
			idx := strings.IndexByte(rem, '[')
			if idx < 0 {
				if rem != "" {
					tokens = append(tokens, inlineToken{text: rem, bold: bold})
				}
				return
			}
			if idx > 0 {
				tokens = append(tokens, inlineToken{text: rem[:idx], bold: bold})
			}
			end := strings.IndexByte(rem[idx:], ']')
			if end > 1 && end <= 3 {
				numStr := rem[idx+1 : idx+end]
				n := 0
				valid := true
				for _, ch := range numStr {
					if ch < '0' || ch > '9' {
						valid = false
						break
					}
					n = n*10 + int(ch-'0')
				}
				if valid && n > 0 {
					tokens = append(tokens, inlineToken{citeIdx: n})
					rem = rem[idx+end+1:]
					continue
				}
			}
			tokens = append(tokens, inlineToken{text: "[", bold: bold})
			rem = rem[idx+1:]
		}
	}

	// Split inline **bold** segments while preserving [1][2] citation tokens inside or outside bold text.
	rem := text
	for {
		open := strings.Index(rem, "**")
		if open < 0 {
			flushPlain(rem, false)
			break
		}
		if open > 0 {
			flushPlain(rem[:open], false)
		}
		rest := rem[open+2:]
		cl := strings.Index(rest, "**")
		if cl < 0 {
			flushPlain(rem[open:], false)
			break
		}
		if cl > 0 {
			flushPlain(rest[:cl], true)
		}
		rem = rest[cl+2:]
	}
	return tokens
}

// renderInlineTokens emits flowing inline Text and clickable .ai-cite-link pill elements inside a parent ui.RichText.
func renderInlineTokens(c *ui.Context, key string, tokens []inlineToken, links []ai.SourceLink, s *app.State, size float32, fg ui.Color, t theme.Tokens) {
	linkMap := make(map[int]ai.SourceLink, len(links))
	for _, sl := range links {
		linkMap[sl.Index] = sl
	}
	for ti, tok := range tokens {
		if tok.citeIdx > 0 {
			citeKey := fmt.Sprintf("%s-cit-%d-%d", key, tok.citeIdx, ti)
			bg, cFg := t.AccentSoft, t.AccentText
			if s.HoveredCiteKey == citeKey {
				bg, cFg = t.Accent, t.AccentInk
			}
			sl, hasLink := linkMap[tok.citeIdx]
			// Matches Design Spec .ai-cite-link: 17px inline rounded pill, 10.5px bold, AccentSoft -> Accent on hover.
			ui.Text(c, " ")
			cite := ui.RichText(c.Key(citeKey), ui.Span{
				Text:          fmt.Sprintf("[%d]", tok.citeIdx),
				Size:          10.5,
				Weight:        700,
				Color:         cFg,
				Background:    bg,
				Radius:        999,
				PaddingX:      5.5,
				PaddingY:      1.5,
				BaselineShift: 1,
			}).Cursor(ui.CursorPointer)
			if cite.Hovered() {
				s.HoveredCiteKey = citeKey
			} else if s.HoveredCiteKey == citeKey {
				s.HoveredCiteKey = ""
			}
			if hasLink {
				tip := sl.Title
				if sl.Domain != "" {
					tip = sl.Domain + " · " + sl.Title
				}
				components.ThemedTooltip(c, cite, tip, 260, t)
				if cite.Clicked() && s.OnOpenExternalURL != nil {
					s.OnOpenExternalURL(sl.URL)
				}
			}
			ui.Text(c, " ")
			continue
		}
		if tok.text == "" {
			continue
		}
		txt := ui.Text(c, tok.text).FontSize(size).TextColor(fg)
		if tok.bold {
			txt.FontWeight(600)
		}
	}
}

// renderRichParagraph renders a flowing paragraph with inline **bold** emphasis and Design-Spec .ai-cite-link pills.
func renderRichParagraph(c *ui.Context, key, text string, links []ai.SourceLink, s *app.State, size, lineHeight float32, fg ui.Color, t theme.Tokens) {
	tokens := tokenizeInlineMarkdown(text)
	if len(tokens) == 0 {
		return
	}
	ui.RichText(c).FontSize(size).LineHeight(lineHeight).TextColor(fg).Children(func() {
		renderInlineTokens(c, key, tokens, links, s, size, fg, t)
	})
}

func renderAlertRichText(c *ui.Context, key, asset, text string, links []ai.SourceLink, s *app.State, t theme.Tokens) {
	tokens := tokenizeInlineMarkdown(text)
	ui.RichText(c).FontSize(13).LineHeight(1.65).TextColor(t.Ink).Children(func() {
		if strings.TrimSpace(asset) != "" {
			ui.Text(c, asset+"  ").FontSize(13).FontWeight(600).TextColor(t.Warn)
		}
		renderInlineTokens(c, key, tokens, links, s, 13, t.Ink, t)
	})
}

func renderContentBlocks(c *ui.Context, key string, blocks []ai.ContentBlock, links []ai.SourceLink, s *app.State, t theme.Tokens) {
	for i, blk := range blocks {
		bk := fmt.Sprintf("%s-%d", key, i)
		switch blk.Kind {
		case "heading":
			topPad := float32(6)
			if i == 0 {
				topPad = 0
			}
			ui.Box(c).FillWidth().Padding(topPad, 0, 0, 0).Children(func() {
				ui.Text(c, blk.Text).FontSize(14).FontWeight(600).LineHeight(1.5).TextColor(t.Ink)
			})
		case "bullet":
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
				ui.Row(c).Height(23).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, "•").FontSize(13.5).TextColor(t.Ink)
				})
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					renderRichParagraph(c, bk, blk.Text, links, s, 13.5, 1.75, t.Ink, t)
				})
			})
		case "ordered":
			marker := blk.Marker
			if marker == "" {
				marker = "•"
			}
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
				ui.Row(c).Height(23).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, marker).FontSize(13.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
				})
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					renderRichParagraph(c, bk, blk.Text, links, s, 13.5, 1.75, t.Ink, t)
				})
			})
		default:
			renderRichParagraph(c, bk, blk.Text, links, s, 13.5, 1.75, t.Ink, t)
		}
	}
}

// renderLegacyBulletOrHeading gracefully upgrades old persisted messages that had headings or "1. ..." stored in Bullets.
func renderLegacyBulletOrHeading(c *ui.Context, key, raw string, links []ai.SourceLink, s *app.State, t theme.Tokens) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return
	}
	parsed := ai.ParseMarkdownBlocks(trimmed + "\n后续说明。")
	if len(parsed) > 0 && (parsed[0].Kind == "heading" || parsed[0].Kind == "ordered") {
		renderContentBlocks(c, key, parsed[:1], links, s, t)
		return
	}
	renderContentBlocks(c, key, []ai.ContentBlock{{Kind: "bullet", Text: trimmed}}, links, s, t)
}

func joinSelectedTexts(parts []ui.SelectedText) string {
	var out []string
	for _, p := range parts {
		runes := []rune(p.Text)
		start, end := p.Start, p.End
		if start < 0 {
			start = 0
		}
		if end > len(runes) {
			end = len(runes)
		}
		if end > start {
			if seg := strings.TrimSpace(string(runes[start:end])); seg != "" {
				out = append(out, seg)
			}
		}
	}
	return strings.Join(out, "\n")
}

func fullMessageCopyText(msg *ai.ChatMessage) string {
	if msg == nil {
		return ""
	}
	if msg.Role == "user" {
		return msg.Text
	}
	if msg.Kind == "card" {
		var parts []string
		if strings.TrimSpace(msg.Intro) != "" {
			parts = append(parts, strings.TrimSpace(msg.Intro))
		}
		if len(msg.Metrics) > 0 {
			var ms []string
			for _, m := range msg.Metrics {
				line := fmt.Sprintf("%s：%s", m.Label, m.Value)
				if strings.TrimSpace(m.Sub) != "" {
					line += "（" + strings.TrimSpace(m.Sub) + "）"
				}
				ms = append(ms, line)
			}
			parts = append(parts, strings.Join(ms, "\n"))
		}
		if len(msg.Alerts) > 0 {
			var als []string
			for _, a := range msg.Alerts {
				als = append(als, fmt.Sprintf("风险提示 · %s：%s", a.Asset, a.Text))
			}
			parts = append(parts, strings.Join(als, "\n"))
		}
		if len(msg.Rebalances) > 0 {
			var rbs []string
			for _, rb := range msg.Rebalances {
				rbs = append(rbs, fmt.Sprintf("[%s] %s：%s", rb.Action, rb.Asset, rb.Note))
			}
			parts = append(parts, "调仓与仓位建议：\n"+strings.Join(rbs, "\n"))
		}
		if len(msg.Bullets) > 0 {
			var bls []string
			for _, b := range msg.Bullets {
				bls = append(bls, "• "+b)
			}
			parts = append(parts, strings.Join(bls, "\n"))
		}
		if len(parts) > 0 {
			return strings.Join(parts, "\n\n")
		}
	}
	if strings.TrimSpace(msg.CopyText) != "" {
		return msg.CopyText
	}
	var parts []string
	parts = append(parts, msg.Paragraphs...)
	for _, b := range msg.Bullets {
		parts = append(parts, "• "+b)
	}
	if strings.TrimSpace(msg.Closing) != "" {
		parts = append(parts, strings.TrimSpace(msg.Closing))
	}
	return strings.Join(parts, "\n\n")
}

func openAIMessageContextMenu(s *app.State, el ui.Element, msgID string, isUser bool, fullText, selText string) {
	s.AICtxMenuMsgID = msgID
	s.AICtxMenuIsUser = isUser
	s.AICtxMenuCopyText = fullText
	s.AICtxMenuSelText = selText
	rb := el.Bounds()
	if px, py, ok := el.PointerPosition(); ok {
		s.AICtxMenuX = rb.X + px
		s.AICtxMenuY = rb.Y + py
	} else {
		s.AICtxMenuX = rb.X + rb.W*0.5
		s.AICtxMenuY = rb.Y + min(rb.H*0.5, 48)
	}
}

// renderAIMessageContextMenu renders an App-styled floating right-click menu matching Holdings' context menu.
func renderAIMessageContextMenu(c *ui.Context, s *app.State, t theme.Tokens) {
	type ctxAction struct {
		id    string
		icon  *ui.Path
		label string
	}
	var primary []ctxAction
	if strings.TrimSpace(s.AICtxMenuSelText) != "" {
		primary = append(primary, ctxAction{"copy-sel", components.IconCopy, i18n.T(s.Language, "复制选中内容", "Copy Selection")})
	}
	allLabel := i18n.T(s.Language, "复制全部内容", "Copy Full Reply")
	if s.AICtxMenuIsUser {
		allLabel = i18n.T(s.Language, "复制消息", "Copy Message")
	}
	primary = append(primary, ctxAction{"copy-all", components.IconCopy, allLabel})

	var extra []ctxAction
	if !s.AICtxMenuIsUser {
		extra = append(extra, ctxAction{"regen", components.IconRegenerate, i18n.T(s.Language, "重新生成", "Regenerate")})
	}

	const menuW = float32(192)
	const pad = float32(12)
	menuH := float32(34 + len(primary)*32)
	if len(extra) > 0 {
		menuH += 9 + float32(len(extra)*32)
	}
	winW, winH := c.Size()
	if winW <= 0 {
		winW = 1120
	}
	if winH <= 0 {
		winH = 760
	}
	left := s.AICtxMenuX + 2
	if left > winW-menuW-pad {
		left = winW - menuW - pad
	}
	if left < pad {
		left = pad
	}
	top := s.AICtxMenuY + 2
	if top > winH-menuH-pad {
		top = winH - menuH - pad
	}
	if top < pad {
		top = pad
	}

	shadowA := float32(0.24)
	if t.Dark {
		shadowA = 0.46
	}
	headerText := i18n.T(s.Language, "Portfolix Agent", "Portfolix Agent")
	if s.AICtxMenuIsUser {
		headerText = i18n.T(s.Language, "我的提问", "Your Message")
	}

	ui.Overlay(c, func() {
		backdrop := ui.ButtonBase(c.Key("ai-ctx-backdrop")).Fill().Background(ui.Transparent).Cursor(ui.CursorDefault)
		if backdrop.Clicked() || backdrop.RightClicked() || backdrop.OverlayShortcut(0, ui.KeyEscape) {
			s.AICtxMenuMsgID = ""
		}

		panel := ui.Column(c.Key("ai-ctx-menu")).Absolute().Left(left).Top(top).Width(menuW).
			Padding(5).Radius(12).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).
			Shadow(0, 14, 36, -10, ui.RGBA(0, 0, 0, shadowA))
		panel.Children(func() {
			ui.Row(c).FillWidth().Padding(5, 10, 6, 10).Margin(0, 0, 4, 0).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Hair2).
				AlignItems(ui.Center).Children(func() {
				ui.Text(c, headerText).FontSize(11).FontWeight(600).TextColor(t.Ink2).SingleLine()
			})

			renderItem := func(act ctxAction) {
				b := ui.ButtonBase(c.Key("ai-ctx-"+act.id)).Height(30).FillWidth().Padding(0, 10).Radius(8).
					AlignItems(ui.Center).Justify(ui.Start).Gap(8).Cursor(ui.CursorPointer)
				fg := t.Ink2
				icoCol := t.Mute
				if b.Hovered() {
					b.Background(t.MenuHover)
					fg = t.Ink
					icoCol = t.Ink
				} else {
					b.Background(ui.Transparent)
				}
				b.Children(func() {
					components.VectorIcon(c, act.icon, 13.5, 1.9, icoCol)
					ui.Text(c, act.label).FontSize(12.5).FontWeight(500).TextColor(fg).SingleLine()
				})
				if b.Clicked() {
					msgID := s.AICtxMenuMsgID
					selTxt := s.AICtxMenuSelText
					fullTxt := s.AICtxMenuCopyText
					s.AICtxMenuMsgID = ""
					switch act.id {
					case "copy-sel":
						if s.OnCopyClipboard != nil {
							s.OnCopyClipboard(selTxt)
						}
						s.ShowToast(i18n.T(s.Language, "已复制选中内容", "Selection copied"))
					case "copy-all":
						if s.OnCopyClipboard != nil {
							s.OnCopyClipboard(fullTxt)
						}
						s.ShowToast(i18n.T(s.Language, "已复制到剪贴板", "Copied to clipboard"))
					case "regen":
						s.RegenerateAIMessage(msgID)
					}
				}
			}

			for _, it := range primary {
				renderItem(it)
			}
			if len(extra) > 0 {
				ui.Box(c).FillWidth().Height(1).Margin(4, 6).Background(t.Hair2)
				for _, it := range extra {
					renderItem(it)
				}
			}
		})
	})
}
