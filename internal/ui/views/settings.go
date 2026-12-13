package views

import (
	"fmt"
	"strings"
	"time"

	"github.com/S4kur4/Portfolix/internal/ai"
	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/S4kur4/Portfolix/internal/ui/sheets"
	"github.com/egoist/mygo/ui"
)

const releaseNotesURL = "https://github.com/S4kur4/Portfolix/releases"

// SettingsWindowView renders the standalone 820×600 Portfolix Settings window (⌘,).
// Strictly matches Portfolix-v0.2.0-Design-Spec.html:
// - 44px centered title bar ("设置")
// - 200px sidebar (Surface2) with 6 vector-icon items (AccentSoft active state) + bottom build badge
// - Frameless 1px hairline-divided rows (54px min-height) with zero nested card clutter
func SettingsWindowView(c *ui.Context, s *app.State) {
	t := s.Tokens()
	c.SetTheme(t.ToUITheme())

	ui.Column(c).Fill().Background(t.Canvas).Children(func() {
		// ================= TOP 44px TITLE BAR =================
		ui.Row(c).Height(44).FillWidth().Padding(0, 16).AlignItems(ui.Center).Justify(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Background(t.Canvas).DragWindow().Children(func() {
			ui.Text(c, i18n.T(s.Language, "设置", "Settings")).FontSize(12.5).FontWeight(500).TextColor(t.Ink2)
		})

		// ================= SPLIT BODY =================
		ui.Row(c).Grow(1).MinHeight(0).FillWidth().AlignItems(ui.Stretch).Children(func() {
			// LEFT 200px SIDEBAR (strictly locked width + Shrink(0) to prevent any jitter when right pane changes)
			ui.Column(c).Width(200).MinWidth(200).MaxWidth(200).Shrink(0).FillHeight().Padding(12).Background(t.Surface2).
				BorderWidth(0, 1, 0, 0).BorderColor(t.Hair).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).FillWidth().Gap(3).Children(func() {
					panes := []struct {
						id    app.SettingsPane
						icon  *ui.Path
						label string
					}{
						{app.SettingsDisplay, components.IconDisplay, i18n.T(s.Language, "显示设置", "Display")},
						{app.SettingsQuotes, components.IconQuotes, i18n.T(s.Language, "行情更新", "Market Quotes")},
						{app.SettingsAI, components.IconAI, i18n.T(s.Language, "AI 投研", "AI Research")},
						{app.SettingsMCP, components.IconMCP, i18n.T(s.Language, "MCP 服务器", "MCP Server")},
						{app.SettingsData, components.IconData, i18n.T(s.Language, "数据管理", "Data")},
						{app.SettingsAbout, components.IconAbout, i18n.T(s.Language, "关于", "About")},
					}
					for _, p := range panes {
						on := s.SettingsPane == p.id
						bg := ui.Transparent
						fg := t.Ink2
						if on {
							bg = t.AccentSoft
							fg = t.AccentText
						}
						btn := ui.ButtonBase(c.Key("set-nav-"+string(p.id))).Height(34).Shrink(0).Padding(0, 14).Radius(999).
							AlignItems(ui.Center).Justify(ui.Start).Gap(10).FillWidth().Cursor(ui.CursorPointer)
						if !on && btn.Hovered() {
							bg = t.Hover
							fg = t.Ink
						}
						btn.Background(bg)
						// P1-C: Lock constant FontWeight(500) & zero press scale across all 6 sidebar items.
						btn.Children(func() {
							ui.Box(c).Size(15, 15).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).IgnoreInput(true).Children(func() {
								components.VectorIcon(c, p.icon, 15, 1.8, fg)
							})
							ui.Text(c, p.label).FontSize(13).FontWeight(500).TextColor(fg).SingleLine()
						})
						if btn.Clicked() {
							s.SettingsPane = p.id
						}
					}
				})

				// Bottom version indicator (§10.9 S-2: clean text without decorative green dot)
				ui.Row(c).Shrink(0).Padding(4, 12).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "v0.2.0 (Build 30)").FontSize(11).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
				})
			})

			// RIGHT CONTENT PANE (Frameless hairline rows; MinWidth(0) prevents wide content from pushing sidebar)
			ui.Scroll(c.Key("set-pane-scroll")).Grow(1).MinWidth(0).MinHeight(0).FillHeight().Children(func() {
				ui.Column(c).FillWidth().MinWidth(0).Padding(24, 32, 28, 32).Children(func() {
					switch s.SettingsPane {
					case app.SettingsDisplay:
						renderSettingsDisplay(c, s, t)
					case app.SettingsQuotes:
						renderSettingsQuotes(c, s, t)
					case app.SettingsAI:
						renderSettingsAI(c, s, t)
					case app.SettingsMCP:
						renderSettingsMCP(c, s, t)
					case app.SettingsData:
						renderSettingsData(c, s, t)
					case app.SettingsAbout:
						renderSettingsAbout(c, s, t)
					}
				})
			})
		})
	})

	sheets.RenderActiveSheet(c, s, t)
}

func settingsHeading(c *ui.Context, title string, t theme.Tokens) {
	ui.Box(c).FillWidth().Padding(0, 0, 12, 0).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
		ui.Text(c, title).FontSize(20).FontWeight(600).LetterSpacing(-0.3).TextColor(t.Ink)
	})
}

// settingsHairlineRow renders a frameless 54px min-height row separated by a 1px hairline divider.
func settingsHairlineRow(c *ui.Context, label, sub, help string, right func(), isLast bool, t theme.Tokens) {
	bwBottom := float32(1)
	if isLast {
		bwBottom = 0
	}
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(54).Padding(10, 0).BorderWidth(0, 0, bwBottom, 0).BorderColor(t.Hair2).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
		ui.Column(c).Gap(2).Grow(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(13.5).FontWeight(450).TextColor(t.Ink).SingleLine()
				if help != "" {
					components.HelpIcon(c, help, t)
				}
			})
			if sub != "" {
				ui.Text(c, sub).FontSize(11.5).TextColor(t.Mute)
			}
		})
		ui.Box(c).Shrink(0).Children(right)
	})
}

func renderSettingsDisplay(c *ui.Context, s *app.State, t theme.Tokens) {
	settingsHeading(c, i18n.T(s.Language, "显示设置", "Display"), t)

	// 1. 外观模式: 跟随系统 / 浅色 / 深色
	appIdx := 0
	switch s.Appearance {
	case domain.AppearanceLight:
		appIdx = 1
	case domain.AppearanceDark:
		appIdx = 2
	}
	settingsHairlineRow(c, i18n.T(s.Language, "外观模式", "Appearance"), "", "", func() {
		if components.SegmentedPillTrackMotion(c, "set-app-mode", []string{
			i18n.T(s.Language, "跟随系统", "System"),
			i18n.T(s.Language, "浅色", "Light"),
			i18n.T(s.Language, "深色", "Dark"),
		}, &appIdx, 26, false, t, s.ReducedMotion) {
			modes := []domain.AppearanceMode{domain.AppearanceSystem, domain.AppearanceLight, domain.AppearanceDark}
			s.Appearance = modes[appIdx]
			s.SavePreference("ui.appearance", string(s.Appearance))
		}
	}, false, t)

	// 2. 界面语言: 中文 / English
	langIdx := 0
	if s.Language == domain.LangEN {
		langIdx = 1
	}
	settingsHairlineRow(c, i18n.T(s.Language, "界面语言", "Language"), "", "", func() {
		if components.SegmentedPillTrackMotion(c, "set-lang", []string{"中文", "English"}, &langIdx, 26, false, t, s.ReducedMotion) {
			if langIdx == 1 {
				s.Language = domain.LangEN
			} else {
				s.Language = domain.LangZH
			}
			s.SavePreference("ui.language", string(s.Language))
			if s.DemoMode {
				s.ReloadLedger(time.Now())
			}
		}
	}, false, t)

	// 3. 默认展示币种: CNY / HKD / USD / USDT
	curIdx := 0
	curLabels := make([]string, len(domain.AllCurrencies))
	for i, cur := range domain.AllCurrencies {
		curLabels[i] = string(cur)
		if cur == s.Currency {
			curIdx = i
		}
	}
	settingsHairlineRow(c, i18n.T(s.Language, "默认展示币种", "Default Currency"), "", "", func() {
		if components.SegmentedPillTrackMotion(c, "set-cur", curLabels, &curIdx, 26, false, t, s.ReducedMotion) {
			s.Currency = domain.AllCurrencies[curIdx]
			s.SavePreference("ui.currency", string(s.Currency))
		}
	}, false, t)

	// 4. 涨跌配色: 红涨绿跌 / 绿涨红跌
	pnlIdx := 0
	if s.PnLStyle == theme.PnLGreenUp {
		pnlIdx = 1
	}
	settingsHairlineRow(c, i18n.T(s.Language, "涨跌配色", "P&L Colors"), "", "", func() {
		if components.SegmentedPillTrackMotion(c, "set-pnl", []string{
			i18n.T(s.Language, "红涨绿跌", "Red Up"),
			i18n.T(s.Language, "绿涨红跌", "Green Up"),
		}, &pnlIdx, 26, false, t, s.ReducedMotion) {
			if pnlIdx == 1 {
				s.PnLStyle = theme.PnLGreenUp
			} else {
				s.PnLStyle = theme.PnLRedUp
			}
			s.SavePreference("ui.pnl_style", string(s.PnLStyle))
		}
	}, false, t)

	// 5. 配色主题: 4 compact pills (ZH: 紫晶/纸墨/冰蓝/琥珀; EN: Amethyst/A24/Mercury/Dune)
	settingsHairlineRow(c, i18n.T(s.Language, "配色主题", "Theme"), "", "", func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			for _, pid := range theme.AllPalettes {
				on := s.Palette == pid
				bg, fg, bc := t.Card, t.Ink2, t.Hair
				if on {
					bg, fg, bc = t.Accent, t.AccentInk, ui.Transparent
				}
				b := ui.ButtonBase(c.Key("pal-"+string(pid))).Height(28).Padding(0, 12).Radius(999).
					Background(bg).BorderWidth(1).BorderColor(bc).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				if !on && b.Hovered() {
					b.BorderColor(t.Ink2)
				}
				b.Children(func() {
					ui.Text(c, i18n.PaletteLabel(s.Language, pid)).FontSize(12).FontWeight(500).TextColor(fg).SingleLine()
				})
				if b.Clicked() {
					s.Palette = pid
					s.SavePreference("ui.palette", string(pid))
				}
			}
		})
	}, false, t)

	// 6. 点阵纹理
	settingsHairlineRow(c, i18n.T(s.Language, "点阵纹理", "Dot-Matrix Texture"), "", "", func() {
		if components.ToggleSwitch(c, "set-tex", &s.Texture, t, s.ReducedMotion) {
			s.SavePreference("ui.texture", fmt.Sprintf("%v", s.Texture))
		}
	}, false, t)

	// 7. 交互动效: 标准 / 减少
	motionIdx := 0
	if s.ReducedMotion {
		motionIdx = 1
	}
	settingsHairlineRow(c, i18n.T(s.Language, "交互动效", "Motion"), "", "", func() {
		if components.SegmentedPillTrackMotion(c, "set-motion", []string{
			i18n.T(s.Language, "标准", "Standard"),
			i18n.T(s.Language, "减少", "Reduced"),
		}, &motionIdx, 26, false, t, s.ReducedMotion) {
			s.ReducedMotion = motionIdx == 1
			s.SavePreference("ui.reduced_motion", fmt.Sprintf("%v", s.ReducedMotion))
		}
	}, true, t)
}

func renderSettingsQuotes(c *ui.Context, s *app.State, t theme.Tokens) {
	settingsHeading(c, i18n.T(s.Language, "行情更新", "Market Quotes"), t)

	settingsHairlineRow(c, i18n.T(s.Language, "自动获取最新价格", "Automatic Price Updates"), "", "", func() {
		if components.ToggleSwitch(c, "set-autoq", &s.AutoQuote, t, s.ReducedMotion) {
			s.SavePreference(core.AutoUpdateEnabledSettingKey, fmt.Sprintf("%v", s.AutoQuote))
			if s.OnSyncLoginItem != nil {
				s.OnSyncLoginItem(s.AutoQuote)
			}
		}
	}, false, t)

	// Exact 7 frequencies from core.QuoteFrequencies (5 分钟 ~ 每日)
	settingsHairlineRow(c, i18n.T(s.Language, "更新频率", "Update Frequency"), "", "", func() {
		if components.DropdownSelect(c, "set-qfreq", core.QuoteFrequencies, &s.QuoteFreqIdx, &s.QuoteFreqOpen, 140, 30, t) {
			if s.QuoteFreqIdx >= 0 && s.QuoteFreqIdx < len(core.QuoteFrequencies) {
				s.SavePreference(core.AutoUpdateFrequencySettingKey, core.QuoteFrequencies[s.QuoteFreqIdx])
			}
		}
	}, true, t)
}

func renderSettingsAI(c *ui.Context, s *app.State, t theme.Tokens) {
	settingsHeading(c, i18n.T(s.Language, "AI 投研", "AI Research"), t)

	// 1. AI 资产分析总开关
	settingsHairlineRow(c, i18n.T(s.Language, "AI 资产分析", "AI Portfolio Analysis"), "",
		i18n.T(s.Language, "开启后，通过 DeepSeek 分析当前持仓、收益表现与风险约束。", "Enables portfolio analysis via DeepSeek."), func() {
			if components.ToggleSwitch(c, "set-ai-on", &s.AICfg.Enabled, t, s.ReducedMotion) {
				s.SavePreference("ai.enabled", fmt.Sprintf("%v", s.AICfg.Enabled))
			}
		}, false, t)

	// 2. 分析模式: 基础分析 / 联网研究
	modeIdx := 0
	if s.AICfg.Mode == ai.ModeWebResearch {
		modeIdx = 1
	}
	settingsHairlineRow(c, i18n.T(s.Language, "分析模式", "Analysis Mode"), "",
		i18n.T(s.Language, "基础分析仅使用本机组合数据；联网研究会按需调用已启用的搜索源检索公开市场信息。", "Basic uses local ledger only; Web Research queries enabled search providers."), func() {
			if components.SegmentedPillTrackMotion(c, "set-ai-mode", []string{
				string(ai.ModeBasic), string(ai.ModeWebResearch),
			}, &modeIdx, 26, false, t, s.ReducedMotion) {
				if modeIdx == 1 {
					s.AICfg.Mode = ai.ModeWebResearch
				} else {
					s.AICfg.Mode = ai.ModeBasic
				}
				s.SavePreference("ai.mode", string(s.AICfg.Mode))
			}
		}, false, t)

	// 3. 投研风格 + 自定义偏好…
	styles := ai.AllResearchStyles
	styleLabels := make([]string, len(styles))
	styleIdx := 0
	for i, st := range styles {
		styleLabels[i] = string(st)
		if st == s.AICfg.Style {
			styleIdx = i
		}
	}
	hasPersona := strings.TrimSpace(s.AICfg.CustomPersona) != ""
	settingsHairlineRow(c, i18n.T(s.Language, "投研风格", "Research Style"), "",
		i18n.T(s.Language, "选择默认投研风格，也可补充个性表达偏好（上限 300 字）。", "Pick a research persona or add custom instructions (max 300 chars)."), func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if components.DropdownSelect(c, "set-ai-style", styleLabels, &styleIdx, &s.StyleDropdownOpen, 136, 30, t) {
					s.AICfg.Style = styles[styleIdx]
					s.SavePreference("ai.style", string(s.AICfg.Style))
				}
				pLbl := i18n.T(s.Language, "自定义偏好…", "Custom…")
				if hasPersona {
					pLbl = i18n.T(s.Language, "编辑自定义偏好…", "Edit Custom…")
				}
				pBtn := ui.ButtonBase(c.Key("set-persona")).Height(30).Padding(0, 12).Radius(999).
					Background(t.Card).BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
				if pBtn.Hovered() {
					pBtn.BorderColor(t.Ink2)
				}
				pBtn.Children(func() {
					ui.Text(c, pLbl).FontSize(12).FontWeight(450).TextColor(t.Ink).SingleLine()
				})
				if pBtn.Clicked() {
					s.OpenSheet(app.SheetPersona)
				}
			})
		}, false, t)

	// 4. 投研记忆: 管理 + ToggleSwitch
	settingsHairlineRow(c, i18n.T(s.Language, "投研记忆", "Research Memory"), "",
		i18n.T(s.Language, "开启后自动汇总资金约束、投资周期与持仓逻辑（仅存本机）；关闭将清空已保存的记忆。", "Stores local research context; disabling clears saved memory."), func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				if components.CompactSecondaryButton(c, "set-mem-edit", i18n.T(s.Language, "管理", "Manage"), t, !s.AICfg.MemoryEnabled).Clicked() {
					s.OpenSheet(app.SheetMemory)
				}
				memOn := s.AICfg.MemoryEnabled
				if components.ToggleSwitch(c, "set-mem-sw", &memOn, t, s.ReducedMotion) {
					if !memOn {
						s.ActiveSheet = app.SheetDisableMemory
					} else {
						s.AICfg.MemoryEnabled = true
						s.SavePreference("ai.memory_enabled", "true")
					}
				}
			})
		}, false, t)

	// 5. 内容保留时长: 1 周 / 1 个月 / 3 个月
	retIdx := 1
	for i, opt := range ai.AllRetentionOptions {
		if opt == s.AICfg.Retention {
			retIdx = i
		}
	}
	settingsHairlineRow(c, i18n.T(s.Language, "内容保留时长", "Retention"), "", "", func() {
		if components.DropdownSelect(c, "set-ret", ai.AllRetentionOptions, &retIdx, &s.RetDropdownOpen, 120, 30, t) {
			s.AICfg.Retention = ai.AllRetentionOptions[retIdx]
			s.SavePreference("ai.retention", s.AICfg.Retention)
		}
	}, false, t)

	// 6. DeepSeek API
	settingsHairlineRow(c, "DeepSeek API", "", "", func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			if s.LLMConfigured() {
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					components.VectorIcon(c, components.IconCheck, 12, 2.2, t.Good)
					ui.Text(c, i18n.T(s.Language, "已验证", "Verified")).FontSize(12).FontWeight(450).TextColor(t.Good)
				})
			} else {
				ui.Text(c, i18n.T(s.Language, "未配置", "Not configured")).FontSize(12).TextColor(t.Mute)
			}
			if components.CompactSecondaryButton(c, "set-llm-cfg", i18n.T(s.Language, "配置", "Configure"), t, false).Clicked() {
				s.OpenSheet(app.SheetLLM)
			}
		})
	}, false, t)

	// 7. 搜索 API
	searchCnt := s.SearchReadyCount()
	settingsHairlineRow(c, i18n.T(s.Language, "搜索 API", "Search API"), "", "", func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			if searchCnt > 0 {
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					components.VectorIcon(c, components.IconCheck, 12, 2.2, t.Good)
					ui.Textf(c, i18n.T(s.Language, "已启用 %d 个", "%d enabled"), searchCnt).FontSize(12).FontWeight(450).TextColor(t.Good)
				})
			} else {
				ui.Text(c, i18n.T(s.Language, "未启用", "Disabled")).FontSize(12).TextColor(t.Mute)
			}
			if components.CompactSecondaryButton(c, "set-search-cfg", i18n.T(s.Language, "配置", "Configure"), t, false).Clicked() {
				s.OpenSheet(app.SheetSearch)
			}
		})
	}, true, t)
}

func renderSettingsMCP(c *ui.Context, s *app.State, t theme.Tokens) {
	settingsHeading(c, i18n.T(s.Language, "MCP 服务器", "MCP Server"), t)

	settingsHairlineRow(c, i18n.T(s.Language, "允许只读访问", "Allow Read-Only Access"), "",
		i18n.T(s.Language, "允许本机 AI 客户端只读查看持仓与收益，不开放 API Key 或对话记录，随时可撤销。", "Allows local AI clients read-only access to holdings & returns (excludes API keys & chats). Revocable anytime."),
		func() {
			on := s.MCPEnabled
			if components.ToggleSwitch(c, "set-mcp-sw", &on, t, s.ReducedMotion) {
				if on {
					s.ActiveSheet = app.SheetMCPConfirm
				} else {
					s.MCPEnabled = false
					s.SavePreference(core.MCPAccessSettingKey, "false")
				}
			}
		}, true, t)

	// Embedded 6-Client Configuration Snippet Generator
	clients := core.AllMCPClients
	if s.MCPClientIdx >= len(clients) {
		s.MCPClientIdx = 0
	}
	clientLabels := make([]string, len(clients))
	for i, cl := range clients {
		clientLabels[i] = cl.Title()
	}
	selectedClient := clients[s.MCPClientIdx]
	execPath := core.MCPExecutablePath("")
	cliCmd := core.MCPConnectionCommand(selectedClient, execPath)
	if cliCmd == "" && s.MCPRefKind == 1 {
		s.MCPRefKind = 0
	}
	snippet := cliCmd
	fmtLabel := "Shell"
	if s.MCPRefKind == 0 || snippet == "" {
		snippet, _ = core.MCPConfiguration(selectedClient, execPath)
		fmtLabel = selectedClient.ConfigFormat()
	}

	ui.Box(c).FillWidth().MinWidth(0).Padding(12, 0, 0, 0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(16).Radius(12).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).Gap(12).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T(s.Language, "Agent 客户端", "Agent Client")).FontSize(13).FontWeight(500).TextColor(t.Ink)
				components.DropdownSelect(c, "set-mcp-client", clientLabels, &s.MCPClientIdx, &s.MCPDropdownOpen, 220, 32, t)
			})

			ui.Column(c).Gap(2).FillWidth().MinWidth(0).Children(func() {
				ui.Text(c, i18n.T(s.Language, "配置位置", "Config Location")).FontSize(11.5).TextColor(t.Mute)
				ui.Text(c, selectedClient.ConfigLocation(s.Language == domain.LangEN)).Font("monospace").FontSize(12).TextColor(t.Ink).Selectable().Cursor(ui.CursorText)
			})

			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				if cliCmd != "" {
					components.SegmentedPillTrackMotion(c, "set-mcp-kind", []string{
						i18n.T(s.Language, "配置内容", "Config"),
						i18n.T(s.Language, "命令行", "CLI"),
					}, &s.MCPRefKind, 26, false, t, s.ReducedMotion)
				} else {
					ui.Text(c, i18n.T(s.Language, "配置内容", "Config")).FontSize(12).FontWeight(500).TextColor(t.Mute)
				}
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Padding(2, 8).Radius(999).Background(t.Surface2).Children(func() {
						ui.Text(c, fmtLabel).Font("monospace").FontSize(11).FontWeight(500).TextColor(t.Mute)
					})
					mcpCopied := s.IsCopied("mcp-snippet", c.Now())
					if mcpCopied {
						c.AnimationFrame()
					}
					cpBtn := ui.ButtonBase(c.Key("set-mcp-copy")).Height(28).Padding(0, 12).Radius(999).
						Background(t.Card).BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Center).Gap(4).Cursor(ui.CursorPointer)
					if cpBtn.Hovered() {
						cpBtn.BorderColor(t.Ink2)
					}
					cpBtn.Children(func() {
						if mcpCopied {
							components.VectorIcon(c, components.IconCheck, 12, 2.2, t.Good)
							ui.Text(c, i18n.T(s.Language, "已复制", "Copied")).FontSize(12).FontWeight(500).TextColor(t.Good).SingleLine()
						} else {
							ui.Text(c, i18n.T(s.Language, "复制", "Copy")).FontSize(12).FontWeight(500).TextColor(t.Ink).SingleLine()
						}
					})
					if cpBtn.Clicked() {
						if s.OnCopyClipboard != nil {
							s.OnCopyClipboard(snippet)
						}
						s.MarkCopied("mcp-snippet")
						s.ShowToast("已复制 " + selectedClient.Title() + " MCP 配置")
					}
				})
			})

			ui.Box(c).FillWidth().MinWidth(0).Padding(12).Radius(10).Background(t.Surface2).BorderWidth(1).BorderColor(t.Hair).Clip().Cursor(ui.CursorText).Children(func() {
				ui.Text(c, snippet).Font("monospace").FontSize(11.5).TextColor(t.Ink).Selectable().Cursor(ui.CursorText)
			})

			ui.Text(c, i18n.T(s.Language,
				"合并配置时请勿覆盖已有服务，保存后重启客户端即可生效。",
				"Merge only the Portfolix entry without overwriting existing servers, then restart the client.")).
				FontSize(11.5).LineHeight(1.55).TextColor(t.Mute)

			// Footer with official documentation external link
			ui.Row(c).FillWidth().Padding(10, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(t.Hair2).
				Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T(s.Language, "支持 6 款主流 AI 客户端 · 仅只读访问", "6 supported AI clients · Read-only")).
					FontSize(11.5).TextColor(t.Mute)
				docBtn := ui.ButtonBase(c.Key("set-mcp-doc")).Height(28).Padding(0, 12).Radius(999).
					Background(t.Surface2).BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Center).Gap(6).Cursor(ui.CursorPointer)
				if docBtn.Hovered() {
					docBtn.BorderColor(t.Ink2)
				}
				docBtn.Children(func() {
					ui.Text(c, i18n.T(s.Language, "官方文档", "Docs")).FontSize(12).FontWeight(450).TextColor(t.Ink)
					components.VectorIcon(c, components.IconExtLink, 11.5, 1.9, t.Ink2)
				})
				if docBtn.Clicked() && s.OnOpenExternalURL != nil {
					s.OnOpenExternalURL(selectedClient.DocURL())
				}
			})
		})
	})
}

func renderSettingsData(c *ui.Context, s *app.State, t theme.Tokens) {
	settingsHeading(c, i18n.T(s.Language, "数据管理", "Data"), t)

	settingsHairlineRow(c, i18n.T(s.Language, "数据存储", "Storage"), "", "", func() {
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			components.VectorIcon(c, components.IconLock, 12, 2.0, t.Good)
			ui.Text(c, i18n.T(s.Language, "仅本地存储", "Local Only")).FontSize(12).FontWeight(450).TextColor(t.Good)
		})
	}, false, t)

	settingsHairlineRow(c, i18n.T(s.Language, "演示模式", "Demo Mode"), "",
		i18n.T(s.Language, "使用内置模拟组合体验功能，不会影响你的真实账本。", "Explore with sample data without affecting your real ledger."),
		func() {
			on := s.DemoMode
			if components.ToggleSwitch(c, "set-demo-sw", &on, t, s.ReducedMotion) {
				s.ToggleDemoMode(on)
			}
		}, false, t)

	settingsHairlineRow(c, i18n.T(s.Language, "数据导出", "Export Backup"), "",
		i18n.T(s.Language, "导出持仓、历史净值与风险配置，不含 API Key 与 AI 对话。", "Exports holdings, history, and risk profile (excludes API keys & AI chat)."),
		func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				if s.DemoMode {
					ui.Text(c, i18n.T(s.Language, "演示模式下不可导出", "Disabled in Demo Mode")).FontSize(11.5).TextColor(t.Mute)
				}
				if components.CompactSecondaryButton(c, "set-exp", i18n.T(s.Language, "导出备份", "Export"), t, s.DemoMode).Clicked() {
					s.ExportBackup()
				}
			})
		}, false, t)

	settingsHairlineRow(c, i18n.T(s.Language, "恢复备份", "Restore Backup"), "", "", func() {
		if components.CompactSecondaryButton(c, "set-imp", i18n.T(s.Language, "选择文件", "Choose File"), t, false).Clicked() {
			s.BeginImportBackup()
		}
	}, true, t)
}

func renderSettingsAbout(c *ui.Context, s *app.State, t theme.Tokens) {
	// Single clean dot-matrix brand card (NO internal tech stack strings, uses official slanted geometric logo!)
	themeLabel := i18n.PaletteLabel(s.Language, s.Palette)
	ui.Column(c).FillWidth().Padding(24).Radius(12).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).Gap(14).
		Draw(func(p *ui.Painter, r ui.Rect) {
			components.DotBanner(p, r, t)
		}).Children(func() {
		components.PortfolixLogo(c, 52, false, t)
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "Portfolix").FontSize(24).FontWeight(700).LetterSpacing(-0.5).TextColor(t.Ink)
			ui.Textf(c, "Version 0.2.0 (Build 30) · %s", themeLabel).FontSize(12.5).FontFeatures("tnum").TextColor(t.Mute)
			if s.UpdateStatusLabel != "" {
				statusCol := t.Mute
				if s.UpdateAvailableVersion != "" || s.UpdateReadyToRelaunch {
					statusCol = t.AccentText
				}
				ui.Text(c, s.UpdateStatusLabel).FontSize(12).FontWeight(500).TextColor(statusCol)
			}
		})
		if s.UpdateInstalling {
			ui.Box(c).FillWidth().Height(6).Radius(3).Background(t.Surface2).Children(func() {
				pct := max(float32(0.04), min(float32(1), s.UpdateDownloadPct))
				ui.Box(c).FillHeight().WidthPercent(pct * 100).Radius(3).Background(t.Accent)
			})
		}
		if s.UpdateAvailableVersion != "" && s.UpdateAvailableNotes != "" && !s.UpdateReadyToRelaunch {
			notes := s.UpdateAvailableNotes
			if r := []rune(notes); len(r) > 220 {
				notes = string(r[:220]) + "…"
			}
			ui.Column(c).FillWidth().Padding(10, 12).Radius(8).Background(t.Surface2).BorderWidth(1).BorderColor(t.Hair2).Gap(4).Children(func() {
				ui.Textf(c, i18n.T(s.Language, "v%s 更新摘要", "What's New in v%s"), s.UpdateAvailableVersion).FontSize(11.5).FontWeight(600).TextColor(t.Ink)
				ui.Text(c, notes).FontSize(12).LineHeight(1.55).TextColor(t.Ink2)
			})
		}
		ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(4, 0, 0, 0).Children(func() {
			switch {
			case s.UpdateReadyToRelaunch:
				if components.PrimaryPillButton(c, "set-upd-relaunch", i18n.T(s.Language, "立即重启以完成更新", "Restart to Apply Update"), t, false).Clicked() {
					if s.OnRelaunchApp != nil {
						s.OnRelaunchApp()
					}
				}
			case s.UpdateAvailableVersion != "":
				installLbl := fmt.Sprintf(i18n.T(s.Language, "下载并安装 v%s", "Install v%s"), s.UpdateAvailableVersion)
				if s.UpdateInstalling {
					installLbl = fmt.Sprintf(i18n.T(s.Language, "正在下载 %.0f%%…", "Downloading %.0f%%…"), s.UpdateDownloadPct*100)
				}
				if components.PrimaryPillButton(c, "set-upd-install", installLbl, t, s.UpdateInstalling).Clicked() {
					if s.OnInstallUpdate != nil {
						s.OnInstallUpdate()
					}
				}
				if !s.UpdateInstalling {
					if components.SecondaryPillButton(c, "set-upd-later", i18n.T(s.Language, "稍后再说", "Later"), t, false).Clicked() {
						s.UpdateAvailableVersion = ""
						s.UpdateAvailableNotes = ""
						s.UpdateStatusLabel = ""
					}
				}
			default:
				chkLbl := i18n.T(s.Language, "检查更新", "Check Updates")
				if s.UpdateChecking {
					chkLbl = i18n.T(s.Language, "检查中…", "Checking…")
				}
				if components.PrimaryPillButton(c, "set-upd", chkLbl, t, s.UpdateChecking).Clicked() {
					if s.OnCheckUpdates != nil {
						s.OnCheckUpdates()
					} else {
						s.ShowToast(s.UpdateStatusLabel)
					}
				}
			}
			if components.SecondaryPillButton(c, "set-relnotes", i18n.T(s.Language, "发布说明", "Release Notes"), t, false).Clicked() {
				if s.OnOpenExternalURL != nil {
					s.OnOpenExternalURL(releaseNotesURL)
				}
			}
		})
	})
}
