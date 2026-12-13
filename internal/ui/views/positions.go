package views

import (
	"fmt"
	"sort"
	"strings"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/egoist/mygo/ui"
)

// PositionsView renders the Portfolix v0.2.0 Holdings & Activity page.
func PositionsView(c *ui.Context, s *app.State, t theme.Tokens) {
	sum := analytics.ComputePortfolioSummary(s.Positions, s.Trades, s.Closures)
	isActivity := s.PosSub == "activity"
	sel := s.SelectedPosition()
	isCashSel := sel != nil && sel.Category == domain.CategoryCash

	ui.Scroll(c.Key("pos-scroll")).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(16, 28, 28, 28).Gap(14).Children(func() {
			// Header: Title + Meta (count · total value · today P&L) + Sliding Sub-tabs (持有中 / 操作记录)
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.End).Children(func() {
				ui.Row(c).Gap(12).AlignItems(ui.End).Children(func() {
					ui.Text(c, i18n.T(s.Language, "持仓明细", "Holdings")).FontSize(28).FontWeight(700).LetterSpacing(-0.5).TextColor(t.Ink)
					if len(s.Positions) == 0 {
						ui.Text(c, i18n.T(s.Language, "0 项 · 暂无持仓", "0 items · Empty")).FontSize(13).TextColor(t.Mute)
					} else {
						tdCol := t.Mute
						if sum.TodayProfitCNY.IsPositive() {
							tdCol = t.Up
						} else if sum.TodayProfitCNY.IsNegative() {
							tdCol = t.Down
						}
						ui.Row(c).Gap(5).AlignItems(ui.Center).Padding(0, 0, 2, 0).Children(func() {
							ui.Textf(c, i18n.T(s.Language, "%d 项 · 总市值", "%d items · Value"), len(s.Positions)).FontSize(13).TextColor(t.Mute)
							ui.Text(c, domain.FormatCNY(sum.TotalValueCNY, s.Currency, false, 2, false)).FontSize(13).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
							ui.Text(c, i18n.T(s.Language, "· 今日", "· Today")).FontSize(13).TextColor(t.Mute)
							ui.Text(c, domain.FormatCNY(sum.TodayProfitCNY, s.Currency, true, 2, false)).FontSize(13).FontWeight(600).FontFeatures("tnum").TextColor(tdCol)
						})
					}
				})

				subIdx := 0
				if isActivity {
					subIdx = 1
				}
				if components.UnderlineTextTabsMotion(c, "pos-sub-tabs", []string{
					i18n.T(s.Language, "持有中", "Holdings"),
					i18n.T(s.Language, "操作记录", "Activity"),
				}, &subIdx, 13, 24, t, s.ReducedMotion) {
					s.PosCtxMenuPosID = ""
					if subIdx == 1 {
						s.PosSub = "activity"
					} else {
						s.PosSub = "list"
					}
				}
			})

			// Search Bar + Dynamic 3-Button Mutually-Exclusive Action Toolbar (§10.12 NEW-3: hidden on Activity tab)
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Grow(1).Height(34).Padding(0, 14).Radius(999).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).
					AlignItems(ui.Center).Gap(8).Cursor(ui.CursorText).Children(func() {
					components.VectorIcon(c, components.IconSearch, 14, 2.0, t.Mute)
					ui.TextInputBase(c.Key("pos-search"), &s.PosQuery).Grow(1).FillHeight().AlignItems(ui.Center).
						Placeholder(i18n.T(s.Language, "搜索资产代码或名称…", "Search symbol or name…")).
						FontSize(12.5).TextColor(t.Ink).Label("搜索资产").Cursor(ui.CursorText)
					if s.PosQuery != "" {
						clr := ui.ButtonBase(c.Key("pos-clr")).Background(ui.Transparent).Cursor(ui.CursorPointer)
						clr.Children(func() { ui.Text(c, i18n.T(s.Language, "清除", "Clear")).FontSize(11).TextColor(t.Mute) })
						if clr.Clicked() {
							s.PosQuery = ""
						}
					}
				})

				if !isActivity {
					reconLabel := i18n.T(s.Language, "更新持仓", "Reconcile")
					reduceLabel := i18n.T(s.Language, "卖出资产", "Sell")
					if isCashSel {
						reconLabel = i18n.T(s.Language, "更新余额", "Update Balance")
						reduceLabel = i18n.T(s.Language, "转出现金", "Withdraw")
					}
					if components.SecondaryPillButton(c, "pos-recon", reconLabel, t, sel == nil).Clicked() {
						s.OpenSheet(app.SheetReconcile)
					}
					if components.SecondaryPillButton(c, "pos-reduce", reduceLabel, t, sel == nil).Clicked() {
						if isCashSel {
							s.OpenSheet(app.SheetCashOut)
						} else {
							s.OpenSheet(app.SheetTrade)
						}
					}
					if components.PrimaryPillButton(c, "pos-add", i18n.T(s.Language, "添加资产", "Add Holding"), t, false).Clicked() {
						s.OpenSheet(app.SheetEditor)
					}
				}
			})

			if isActivity {
				renderActivityTable(c, s, t)
				return
			}

			// P2-4: Clean borderless Filter Chips with asset class color dot + per-category count
			countByCat := func(key string) int {
				if key == "all" {
					return len(s.Positions)
				}
				n := 0
				for _, p := range s.Positions {
					if matchesCategoryFilter(p.Category, key) {
						n++
					}
				}
				return n
			}

			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				type filterSpec struct {
					id, label string
					cls       theme.AssetClass
					hasDot    bool
				}
				filters := []filterSpec{
					{"all", i18n.T(s.Language, "全部", "All"), "", false},
					{"cn", i18n.T(s.Language, "A 股", "CN"), theme.ClassStock, true},
					{"b", i18n.T(s.Language, "B 股", "B-Sh"), theme.ClassStock, true},
					{"hk", i18n.T(s.Language, "港股", "HK"), theme.ClassStock, true},
					{"us", i18n.T(s.Language, "美股", "US"), theme.ClassStock, true},
					{"fund", i18n.T(s.Language, "公募基金", "Funds"), theme.ClassFund, true},
					{"crypto", i18n.T(s.Language, "加密资产", "Crypto"), theme.ClassCrypto, true},
					{"cash", i18n.T(s.Language, "现金", "Cash"), theme.ClassCash, true},
				}
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					for _, fl := range filters {
						on := s.PosFilter == fl.id
						bg := ui.Transparent
						fg := t.Ink2
						cntCol := t.Mute
						if on {
							bg = t.AccentSoft
							fg = t.AccentText
							cntCol = t.AccentText
						}
						b := ui.ButtonBase(c.Key("pos-flt-" + fl.id)).Height(26).Padding(0, 10).Radius(999).
							AlignItems(ui.Center).Gap(5).Cursor(ui.CursorPointer)
						if !on && b.Hovered() {
							bg = t.Hover
						}
						b.Background(bg)
						b.Children(func() {
							if fl.hasDot {
								ui.Box(c).Size(7, 7).Radius(2).Background(t.Classes[fl.cls].Main)
							}
							ui.Text(c, fl.label).FontSize(12).FontWeight(500).TextColor(fg).SingleLine()
							ui.Textf(c, "%d", countByCat(fl.id)).FontSize(11).FontFeatures("tnum").TextColor(cntCol).SingleLine()
						})
						if b.Clicked() {
							s.PosFilter = fl.id
						}
					}
				})

				hint := i18n.T(s.Language, "点击任意持仓行启用更新持仓 / 卖出资产（现金自动切换为更新余额 / 转出现金）", "Select a row to enable Reconcile / Sell (Cash switches to Update Balance / Withdraw)")
				if sel != nil {
					hint = fmt.Sprintf(i18n.T(s.Language, "已选中：%s（双击增持 · 再次点击取消）", "Selected: %s (double-click to add · click again to deselect)"), sel.Name)
				}
				ui.Text(c, hint).FontSize(11.5).TextColor(t.Mute)
			})

			// Filter & Sort rows
			q := strings.ToLower(strings.TrimSpace(s.PosQuery))
			var filtered []domain.Position
			for _, p := range s.Positions {
				if !matchesCategoryFilter(p.Category, s.PosFilter) {
					continue
				}
				if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.Symbol), q) {
					continue
				}
				filtered = append(filtered, p)
			}
			sort.Slice(filtered, func(i, j int) bool {
				var less bool
				switch s.PosSortKey {
				case "name":
					less = filtered[i].Name < filtered[j].Name
				case "return":
					less = filtered[i].ProfitRate().LessThan(filtered[j].ProfitRate())
				case "today":
					less = filtered[i].TodayProfitCNY().LessThan(filtered[j].TodayProfitCNY())
				default:
					less = filtered[i].MarketValueCNY().LessThan(filtered[j].MarketValueCNY())
				}
				if s.PosSortDesc {
					return !less
				}
				return less
			})

			// Holdings Table (46px rows, P1-7 left-aligned "资产" header + 3px selected left bar, P1-8 Quote Source + Single Refresh)
			totalCNY := sum.TotalValueCNY.InexactFloat64()
			ui.Column(c).FillWidth().BorderWidth(1, 0, 0, 0).BorderColor(t.Hair).Children(func() {
				// Table Header
				ui.Row(c).Height(36).FillWidth().Padding(0, 10).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
					sortCol := func(key, title string, width float32, grow bool, alignEnd bool) {
						b := ui.ButtonBase(c.Key("th-" + key)).Background(ui.Transparent).AlignItems(ui.Center).Cursor(ui.CursorPointer)
						if grow {
							b.Grow(1)
						} else {
							b.Width(width)
						}
						if alignEnd {
							b.Justify(ui.End)
						} else {
							b.Justify(ui.Start)
						}
						lbl := title
						col := t.Mute
						if s.PosSortKey == key {
							col = t.AccentText
							if s.PosSortDesc {
								lbl += " ↓"
							} else {
								lbl += " ↑"
							}
						}
						b.Children(func() {
							ui.Text(c, lbl).FontSize(11.5).FontWeight(450).TextColor(col).SingleLine()
						})
						if b.Clicked() {
							if s.PosSortKey == key {
								s.PosSortDesc = !s.PosSortDesc
							} else {
								s.PosSortKey = key
								s.PosSortDesc = true
							}
						}
					}
					sortCol("name", i18n.T(s.Language, "资产", "Asset"), 0, true, false)
					ui.Row(c).Width(84).Justify(ui.Start).Children(func() { ui.Text(c, i18n.T(s.Language, "类别", "Type")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
					ui.Row(c).Width(104).Justify(ui.End).Children(func() { ui.Text(c, i18n.T(s.Language, "持有数量", "Qty")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
					ui.Row(c).Width(92).Justify(ui.End).Children(func() { ui.Text(c, i18n.T(s.Language, "成本价", "Avg Cost")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
					sortCol("valCNY", i18n.T(s.Language, "当前市值", "Market Value"), 128, false, true)
					sortCol("return", i18n.T(s.Language, "收益率", "Return"), 88, false, true)
					sortCol("today", i18n.T(s.Language, "今日盈亏", "Today"), 96, false, true)
					ui.Row(c).Width(104).Justify(ui.End).Children(func() { ui.Text(c, i18n.T(s.Language, "行情来源", "Source")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
				})

				if len(filtered) == 0 {
					ui.Column(c).Height(150).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(10).Children(func() {
						if len(s.Positions) == 0 {
							ui.Text(c, i18n.T(s.Language, "暂无持仓资产", "No holdings yet")).FontSize(14).FontWeight(500).TextColor(t.Ink2)
							ui.Text(c, i18n.T(s.Language, "点击「添加资产」录入第一笔股票、基金、加密资产或现金", "Click Add Holding to record your first position")).FontSize(12).TextColor(t.Mute)
							if components.PrimaryPillButton(c, "pos-empty-add", i18n.T(s.Language, "添加资产", "Add Holding"), t, false).Clicked() {
								s.OpenSheet(app.SheetEditor)
							}
						} else {
							ui.Text(c, i18n.T(s.Language, "未找到匹配的资产", "No matching holdings")).FontSize(13).TextColor(t.Mute)
						}
					})
					return
				}

				for _, p := range filtered {
					selected := p.ID == s.SelectedPosID
					rowBg := ui.Transparent
					if selected {
						rowBg = t.AccentSoft
					}
					row := ui.ButtonBase(c.Key("pos-row-"+p.ID)).Height(46).FillWidth().Padding(0, 10, 0, 10).
						Background(rowBg).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair2).AlignItems(ui.Center).Cursor(ui.CursorPointer)
					if !selected && row.Hovered() {
						row.Background(t.Hover)
					}
					row.Children(func() {
						// P1-7: Crisp 3px left accent indicator bar on selected row
						if selected {
							ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(3).Background(t.Accent).IgnoreInput(true)
						}

						// Asset name + monospace symbol + clickable "期初待核对" badge
						ui.Row(c).Grow(1).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Text(c, p.Name).FontSize(13).FontWeight(500).TextColor(t.Ink).SingleLine()
							ui.Text(c, p.Symbol).Font("monospace").FontSize(11).TextColor(t.Mute).SingleLine()
							if p.NeedsOpeningReview {
								revBtn := ui.ButtonBase(c.Key("pos-ob-" + p.ID)).Height(18).Padding(0, 7).Radius(999).
									Background(t.WarnWash).AlignItems(ui.Center).Cursor(ui.CursorPointer)
								revBtn.Children(func() {
									ui.Text(c, i18n.T(s.Language, "期初待核对", "Check Opening")).FontSize(10).FontWeight(500).TextColor(t.Warn).SingleLine()
								})
								if revBtn.Clicked() {
									s.SelectedPosID = p.ID
									s.OpenSheet(app.SheetOpeningBalance)
								}
							}
						})

						// Category with colored class square
						ui.Row(c).Width(84).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Size(7, 7).Radius(2).Background(t.Classes[p.Category.AssetClass()].Main)
							ui.Text(c, p.Category.Title(s.Language)).FontSize(12).TextColor(t.Ink2).SingleLine()
						})

						// Qty (R6-N4: category-aware unit: 股 / 份 / 枚 / cash face value)
						ui.Row(c).Width(104).Justify(ui.End).Children(func() {
							ui.Text(c, i18n.FormatQuantityWithUnit(s.Language, p.Quantity, p.Category, p.QuoteCurrency)).FontSize(12.5).FontFeatures("tnum").TextColor(t.Ink2).SingleLine()
						})

						// Avg Cost
						ui.Row(c).Width(92).Justify(ui.End).Children(func() {
							costStr := "—"
							if p.CostKnown {
								costStr = domain.FormatQuote(p.AverageCost, p.QuoteCurrency, 2)
							}
							ui.Text(c, costStr).FontSize(12.5).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
						})

						// Market Value + Share %
						mv := p.MarketValueCNY()
						share := 0.0
						if totalCNY > 0 {
							share = (mv.InexactFloat64() / totalCNY) * 100
						}
						ui.Row(c).Width(128).Justify(ui.End).AlignItems(ui.End).Gap(4).Children(func() {
							ui.Text(c, domain.FormatCNY(mv, s.Currency, false, 0, false)).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink).SingleLine()
							ui.Textf(c, "%.0f%%", share).FontSize(10.5).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
						})

						// Total Return %
						ret := p.ProfitRate()
						retCol := t.Mute
						retTxt := "—"
						if p.CostKnown && p.Category != domain.CategoryCash {
							retTxt = domain.FormatPercent(ret, true, 2)
							if ret.IsPositive() {
								retCol = t.Up
							} else if ret.IsNegative() {
								retCol = t.Down
							}
						}
						ui.Row(c).Width(88).Justify(ui.End).Children(func() {
							ui.Text(c, retTxt).FontSize(12.5).FontWeight(500).FontFeatures("tnum").TextColor(retCol).SingleLine()
						})

						// Today P&L
						td := p.TodayProfitCNY()
						tdCol := t.Mute
						tdTxt := "—"
						if !td.IsZero() {
							tdTxt = domain.FormatCNY(td, s.Currency, true, 0, false)
							if td.IsPositive() {
								tdCol = t.Up
							} else if td.IsNegative() {
								tdCol = t.Down
							}
						}
						ui.Row(c).Width(96).Justify(ui.End).Children(func() {
							ui.Text(c, tdTxt).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(tdCol).SingleLine()
						})

						// P1-8: Quote Source + Per-row Refresh icon button (Cash = 面值账户, Manual = 手动估值 pill, Auto = 自动行情 + ↻)
						ui.Row(c).Width(104).Justify(ui.End).AlignItems(ui.Center).Gap(5).Children(func() {
							if p.Category == domain.CategoryCash {
								ui.Text(c, i18n.T(s.Language, "面值账户", "Face Value")).FontSize(11.5).TextColor(t.Mute).SingleLine()
							} else if p.Freshness == domain.FreshnessManual {
								ui.Row(c).Height(20).Padding(0, 7).Radius(999).Background(t.Surface2).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
									ui.Text(c, i18n.T(s.Language, "手动估值", "Manual")).FontSize(11).FontWeight(450).TextColor(t.Ink2).SingleLine()
								})
							} else {
								ui.Text(c, i18n.T(s.Language, "自动行情", "Auto Quote")).FontSize(11.5).TextColor(t.Mute).SingleLine()
								rBtn := ui.ButtonBase(c.Key("pos-ref-" + p.ID)).Size(20, 20).Radius(10).Background(ui.Transparent).
									AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
								components.ThemedTooltip(c, rBtn, i18n.T(s.Language, "更新单条价格", "Refresh price"), 160, t)
								if rBtn.Hovered() {
									rBtn.Background(t.Surface2)
								}
								rBtn.Children(func() {
									components.VectorIcon(c, components.IconRefresh, 11.5, 2.0, t.Mute)
								})
								if rBtn.Clicked() {
									s.RefreshSinglePosition(p.ID)
								}
							}
						})
					})
					if row.RightClicked() {
						s.SelectedPosID = p.ID
						s.PosCtxMenuPosID = p.ID
						rb := row.Bounds()
						if px, py, ok := row.PointerPosition(); ok {
							s.PosCtxMenuX = rb.X + px
							s.PosCtxMenuY = rb.Y + py
						} else {
							s.PosCtxMenuX = rb.X + rb.W*0.35
							s.PosCtxMenuY = rb.Y + rb.H*0.6
						}
					} else if row.DoubleClicked() {
						s.PosCtxMenuPosID = ""
						s.SelectedPosID = p.ID
						s.OpenAddToHoldingSheet(p)
					} else if row.Clicked() {
						s.PosCtxMenuPosID = ""
						if s.SelectedPosID == p.ID {
							s.SelectedPosID = ""
						} else {
							s.SelectedPosID = p.ID
						}
					}
				}
			})
		})
	})

	// R6-N3: Floating App-styled right-click context menu on Holdings rows
	if s.PosCtxMenuPosID != "" && s.ActiveSheet == app.SheetNone && !isActivity {
		renderPositionContextMenu(c, s, t)
	}
}

func renderPositionContextMenu(c *ui.Context, s *app.State, t theme.Tokens) {
	var target *domain.Position
	for i := range s.Positions {
		if s.Positions[i].ID == s.PosCtxMenuPosID {
			target = &s.Positions[i]
			break
		}
	}
	if target == nil {
		s.PosCtxMenuPosID = ""
		return
	}

	isCash := target.Category == domain.CategoryCash
	type ctxAction struct {
		id    string
		icon  *ui.Path
		label string
	}
	var primary []ctxAction
	if isCash {
		primary = []ctxAction{
			{"deposit", components.IconPlus, i18n.T(s.Language, "存入现金", "Deposit Cash")},
			{"cashout", components.IconArrowOut, i18n.T(s.Language, "转出现金", "Withdraw Cash")},
			{"reconcile", components.IconSliders, i18n.T(s.Language, "更新余额", "Update Balance")},
		}
	} else {
		primary = []ctxAction{
			{"increase", components.IconPlus, i18n.T(s.Language, "增持该资产", "Buy More")},
			{"sell", components.IconArrowOut, i18n.T(s.Language, "卖出资产", "Sell Asset")},
			{"reconcile", components.IconSliders, i18n.T(s.Language, "更新持仓", "Reconcile")},
		}
	}
	var extra []ctxAction
	if !isCash && target.NeedsOpeningReview {
		extra = append(extra, ctxAction{"opening", components.IconCheckCircle, i18n.T(s.Language, "核对期初持仓", "Check Opening")})
	}
	if !isCash && target.Freshness != domain.FreshnessManual {
		extra = append(extra, ctxAction{"refresh", components.IconRefresh, i18n.T(s.Language, "刷新单条行情", "Refresh Quote")})
	}

	const menuW float32 = 196
	const pad float32 = 10
	menuH := float32(10 + 30 + len(primary)*30)
	if len(extra) > 0 {
		menuH += float32(9 + len(extra)*30)
	}
	winW, winH := c.Size()
	if winW <= 0 {
		winW = 1280
	}
	if winH <= 0 {
		winH = 820
	}
	left := s.PosCtxMenuX + 2
	if left > winW-menuW-pad {
		left = winW - menuW - pad
	}
	if left < pad {
		left = pad
	}
	top := s.PosCtxMenuY + 2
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

	ui.Overlay(c, func() {
		backdrop := ui.ButtonBase(c.Key("pos-ctx-backdrop")).Fill().Background(ui.Transparent).Cursor(ui.CursorDefault)
		if backdrop.Clicked() || backdrop.RightClicked() || backdrop.OverlayShortcut(0, ui.KeyEscape) {
			s.PosCtxMenuPosID = ""
		}

		panel := ui.Column(c.Key("pos-ctx-menu")).Absolute().Left(left).Top(top).Width(menuW).
			Padding(5).Radius(12).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).
			Shadow(0, 14, 36, -10, ui.RGBA(0, 0, 0, shadowA))
		panel.Children(func() {
			// Header: asset name + monospace code
			ui.Row(c).FillWidth().Padding(5, 10, 6, 10).Margin(0, 0, 4, 0).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Hair2).
				Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Clip().Children(func() {
					ui.Text(c, target.Name).FontSize(11).FontWeight(600).TextColor(t.Ink2).SingleLine().Ellipsis("…")
				})
				ui.Text(c, target.Symbol).Font("monospace").FontSize(10.5).TextColor(t.Mute).SingleLine()
			})

			renderItem := func(act ctxAction) {
				b := ui.ButtonBase(c.Key("pos-ctx-"+act.id)).Height(30).FillWidth().Padding(0, 10).Radius(8).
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
					pos := *target
					s.PosCtxMenuPosID = ""
					s.SelectedPosID = pos.ID
					switch act.id {
					case "increase", "deposit":
						s.OpenAddToHoldingSheet(pos)
					case "sell":
						s.OpenSheet(app.SheetTrade)
					case "cashout":
						s.OpenSheet(app.SheetCashOut)
					case "reconcile":
						s.OpenSheet(app.SheetReconcile)
					case "opening":
						s.OpenSheet(app.SheetOpeningBalance)
					case "refresh":
						s.RefreshSinglePosition(pos.ID)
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

func renderActivityTable(c *ui.Context, s *app.State, t theme.Tokens) {
	items := s.ActivityItems()
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		subTxt := i18n.T(s.Language, "暂无操作记录", "No activity yet")
		if len(items) > 0 {
			subTxt = fmt.Sprintf(i18n.T(s.Language, "共 %d 条成交与校准记录 · 点击任意行查看详情", "%d records · Click any row for details"), len(items))
		}
		ui.Text(c, subTxt).FontSize(12).TextColor(t.Mute)

		ui.Column(c).FillWidth().BorderWidth(1, 0, 0, 0).BorderColor(t.Hair).Children(func() {
			// P1-9 + R6-B5 + R6-N4 Activity Header: 成交时间 / 类型 / 资产 / 数量 / 成交均价 / 记录金额 / 资金来源 / 操作
			ui.Row(c).Height(36).FillWidth().Padding(0, 10).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
				ui.Row(c).Width(124).Children(func() { ui.Text(c, i18n.T(s.Language, "成交时间", "Time")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
				ui.Row(c).Width(68).Children(func() { ui.Text(c, i18n.T(s.Language, "类型", "Type")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
				ui.Row(c).Grow(1).Children(func() { ui.Text(c, i18n.T(s.Language, "资产", "Asset")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
				ui.Row(c).Width(104).Justify(ui.End).Children(func() { ui.Text(c, i18n.T(s.Language, "数量", "Qty")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
				ui.Row(c).Width(94).Justify(ui.End).Children(func() { ui.Text(c, i18n.T(s.Language, "成交均价", "Price")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
				ui.Row(c).Width(114).Justify(ui.End).Children(func() { ui.Text(c, i18n.T(s.Language, "记录金额", "Amount")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
				ui.Row(c).Width(134).Padding(0, 0, 0, 14).Children(func() { ui.Text(c, i18n.T(s.Language, "资金来源 / 去向", "Source")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
				ui.Row(c).Width(56).Justify(ui.End).Children(func() { ui.Text(c, i18n.T(s.Language, "操作", "Action")).FontSize(11.5).FontWeight(450).TextColor(t.Mute) })
			})

			if len(items) == 0 {
				ui.Box(c).Height(120).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, i18n.T(s.Language, "暂无操作记录", "No activity yet")).FontSize(13).TextColor(t.Mute)
				})
				return
			}

			for _, it := range items {
				row := ui.ButtonBase(c.Key("act-row-"+it.ID)).Height(46).FillWidth().Padding(0, 10).
					Background(ui.Transparent).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair2).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				if row.Hovered() {
					row.Background(t.Hover)
				}
				row.Children(func() {
					ui.Row(c).Width(124).Children(func() {
						ui.Text(c, it.Time).Font("monospace").FontSize(11.5).TextColor(t.Mute).SingleLine()
					})
					// Compact hug-content type pill (never stretched!)
					ui.Row(c).Width(68).AlignItems(ui.Center).Justify(ui.Start).Children(func() {
						ui.Row(c).Height(22).Padding(0, 10).Radius(999).Background(t.Surface2).AlignItems(ui.Center).Children(func() {
							ui.Text(c, it.TypeLabel).FontSize(11).FontWeight(500).TextColor(t.Ink).SingleLine()
						})
					})
					ui.Row(c).Grow(1).Children(func() {
						ui.Text(c, it.AssetName).FontSize(13).FontWeight(500).TextColor(t.Ink).SingleLine()
					})
					ui.Row(c).Width(104).Justify(ui.End).Children(func() {
						ui.Text(c, it.Quantity).FontSize(12.5).FontFeatures("tnum").TextColor(t.Ink2).SingleLine()
					})
					ui.Row(c).Width(94).Justify(ui.End).Children(func() {
						ui.Text(c, it.Price).FontSize(12.5).FontFeatures("tnum").TextColor(t.Mute).SingleLine()
					})
					ui.Row(c).Width(114).Justify(ui.End).Children(func() {
						ui.Text(c, it.Amount).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink).SingleLine()
					})
					ui.Row(c).Width(134).Padding(0, 0, 0, 14).Children(func() {
						ui.Text(c, it.Source).FontSize(12).TextColor(t.Mute).SingleLine()
					})
					ui.Row(c).Width(56).Justify(ui.End).Children(func() {
						ui.Text(c, i18n.T(s.Language, "详情", "Detail")).FontSize(12).FontWeight(500).TextColor(t.AccentText).SingleLine()
					})
				})
				if row.Clicked() {
					s.DetailItem = it
					s.DetailUndoArmed = false
					s.ActiveSheet = app.SheetDetail
				}
			}
		})
	})
}

func matchesCategoryFilter(cat domain.AssetCategory, filter string) bool {
	switch filter {
	case "all", "":
		return true
	case "us":
		return cat == domain.CategoryUSStock
	case "cn":
		return cat == domain.CategoryCNStock
	case "b":
		return cat == domain.CategoryBStock
	case "hk":
		return cat == domain.CategoryHKStock
	case "fund":
		return cat == domain.CategoryFund
	case "crypto":
		return cat == domain.CategoryCrypto
	case "cash":
		return cat == domain.CategoryCash
	default:
		return true
	}
}
