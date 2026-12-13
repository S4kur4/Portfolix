package sheets

import (
	"fmt"
	"strings"
	"time"

	"github.com/S4kur4/Portfolix/internal/ai"
	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/egoist/mygo/ui"
	"github.com/shopspring/decimal"
)

// RenderActiveSheet renders whichever of the 15 Portfolix v0.2.0 modal sheets is currently active.
// Design Spec rule: zero custom top-right ✕ close button; close via bottom Cancel/Close, Esc, or translucent backdrop click.
func RenderActiveSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	if s.ActiveSheet == app.SheetNone {
		return
	}
	open := true
	sheetID := s.ActiveSheet
	width := float32(480)
	switch sheetID {
	case app.SheetEditor:
		width = 500
	case app.SheetSearch:
		width = 540
	case app.SheetMemory:
		width = 600
	case app.SheetPersona:
		width = 480
	}

	// Translucent soft scrim (alpha in 0..1 float32 range: 0.48 dark / 0.28 light)
	backdropAlpha := float32(0.48)
	if !t.Dark {
		backdropAlpha = 0.28
	}

	wasPickerOpen := s.EditorTimePicker.Open || s.TradeTimePicker.Open || s.CashOutTimePicker.Open
	wasCandOpen := s.ActiveSheet == app.SheetEditor && len(s.EditorCandidates) > 0

	ui.DialogBase(c.Key("sheet-dialog-"+string(sheetID)), &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, backdropAlpha))
		panel.Width(width).MaxHeight(700).Radius(16).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).Clip()
		// M-3: Smooth 180ms enter opacity + subtle scale (0.96 -> 1.0); pure opacity fade when ReducedMotion.
		if s.ReducedMotion {
			dp := panel.AnimateTo("sh-in", 1, ui.Animation{Duration: 120 * time.Millisecond, Ease: components.StandardEase})
			panel.Opacity(0.2 + 0.8*dp)
		} else {
			dp := panel.AnimateTo("sh-in", 1, ui.Animation{Duration: 180 * time.Millisecond, Ease: components.StandardEase})
			panel.Opacity(0.15 + 0.85*dp).Scale(0.96+0.04*dp, 0.96+0.04*dp)
		}
		panel.Children(func() {
			switch sheetID {
			case app.SheetEditor:
				renderEditorSheet(c, s, t)
			case app.SheetTrade:
				renderTradeSheet(c, s, t)
			case app.SheetReconcile:
				renderReconcileSheet(c, s, t)
			case app.SheetOpeningBalance:
				renderOpeningBalanceSheet(c, s, t)
			case app.SheetCashOut:
				renderCashOutSheet(c, s, t)
			case app.SheetDetail:
				renderDetailSheet(c, s, t)
			case app.SheetLLM:
				renderLLMSheet(c, s, t)
			case app.SheetSearch:
				renderSearchSheet(c, s, t)
			case app.SheetMemory:
				renderMemorySheet(c, s, t)
			case app.SheetPersona:
				renderPersonaSheet(c, s, t)
			case app.SheetMCPConfirm:
				renderMCPConfirmSheet(c, s, t)
			case app.SheetDisableMemory:
				renderDisableMemorySheet(c, s, t)
			case app.SheetDemoIntercept:
				renderDemoInterceptSheet(c, s, t)
			case app.SheetImportConfirm:
				renderImportConfirmSheet(c, s, t)
			case app.SheetUnsavedRisk:
				renderUnsavedRiskSheet(c, s, t)
			}
		})
	})

	if !open {
		if wasPickerOpen {
			// §10.11 NEW-1: Esc closes an open DateTimePicker popover first before closing the modal sheet.
			s.EditorTimePicker.Open = false
			s.TradeTimePicker.Open = false
			s.CashOutTimePicker.Open = false
			return
		}
		if wasCandOpen {
			s.EditorCandidates = nil
			return
		}
		s.ActiveSheet = app.SheetNone
		s.EditorCandidates = nil
		s.DetailUndoArmed = false
		s.ReconZeroArmed = false
		s.ClearSheetErrors()
	}
}

func sheetHeader(c *ui.Context, title, sub string, t theme.Tokens) {
	ui.Column(c).Gap(4).FillWidth().Padding(18, 24, 14, 24).BorderWidth(0, 0, 1, 0).BorderColor(t.Hair).Children(func() {
		ui.Text(c, title).FontSize(16).FontWeight(600).LetterSpacing(-0.2).TextColor(t.Ink)
		if sub != "" {
			ui.Text(c, sub).FontSize(12).TextColor(t.Mute)
		}
	})
}

func sheetFooterWithLeft(
	c *ui.Context,
	s *app.State,
	leftDangerLabel string,
	onLeftDanger func(),
	cancelLabel, primaryLabel string,
	primaryDanger, primaryDisabled bool,
	onPrimary func(),
	t theme.Tokens,
) {
	ui.Row(c).FillWidth().Padding(12, 24, 14, 24).Background(t.Surface2).
		Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Hair).Children(func() {
		if leftDangerLabel != "" {
			db := ui.ButtonBase(c.Key("sheet-left-danger")).Background(ui.Transparent).Padding(4, 6).Radius(8).Cursor(ui.CursorPointer)
			db.Children(func() {
				ui.Text(c, leftDangerLabel).FontSize(12.5).FontWeight(500).TextColor(t.Bad).SingleLine()
			})
			if db.Clicked() && onLeftDanger != nil {
				onLeftDanger()
			}
		} else {
			ui.Box(c).Size(1, 1)
		}

		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			if cancelLabel != "" {
				if components.SecondaryPillButton(c, "sheet-cancel", cancelLabel, t, false).Clicked() {
					s.ActiveSheet = app.SheetNone
					s.DetailUndoArmed = false
					s.ClearSheetErrors()
				}
			}
			if primaryLabel != "" {
				var btn ui.Element
				if primaryDanger {
					btn = components.DangerPillButton(c, "sheet-primary", primaryLabel, t)
				} else {
					btn = components.PrimaryPillButton(c, "sheet-primary", primaryLabel, t, primaryDisabled)
				}
				if btn.Clicked() && !primaryDisabled && onPrimary != nil {
					onPrimary()
				}
			}
		})
	})
}

func sheetFooter(c *ui.Context, s *app.State, cancelLabel, primaryLabel string, primaryDanger, primaryDisabled bool, onPrimary func(), t theme.Tokens) {
	sheetFooterWithLeft(c, s, "", nil, cancelLabel, primaryLabel, primaryDanger, primaryDisabled, onPrimary, t)
}

// 1. Add / Increase Holding Sheet (§10.12 NEW-3: 3-way mutex + §10.11 DateTimePicker; zero manual-valuation switch)
func renderEditorSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	now := time.Now()
	isEN := s.Language == domain.LangEN
	edPos := s.PositionByID(s.EditorTargetID)
	edLocked := edPos != nil
	edIsCash := s.EditorCat == domain.CategoryCash
	edAutoLocked := !edLocked && s.EditorAutoLocked
	edCur := s.EditorCurrency
	if edCur == "" {
		edCur = s.EditorCat.DefaultCurrency()
		s.EditorCurrency = edCur
	}
	edUnit := i18n.GetAssetUnitMeta(s.Language, s.EditorCat)

	title := i18n.T(s.Language, "添加资产", "Add Holding")
	subtitle := ""
	if edLocked {
		subtitle = fmt.Sprintf("%s (%s)", edPos.Name, edPos.Symbol)
	}

	editorOrder := []string{"ed-name", "ed-sym", "ed-qty", "ed-cost", "ed-fees"}
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, title, subtitle, t)
		components.SheetErrorBanner(c, s.SheetFieldErrors, editorOrder, s.SheetActiveErrorField, isEN, t)

		// R6-B3: Generous maxHeight + balanced vertical rhythm so default bottom summary bar never clips.
		ui.Scroll(c.Key("editor-scroll")).MaxHeight(570).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(14, 24, 14, 24).Gap(11).Children(func() {
				// Row 1: Asset selector ("新资产" or existing holding) + App DateTimePicker
				assetLabels := make([]string, 0, len(s.Positions)+1)
				assetIDs := make([]string, 0, len(s.Positions)+1)
				assetLabels = append(assetLabels, i18n.T(s.Language, "新资产", "New Holding"))
				assetIDs = append(assetIDs, "")
				selAssetIdx := 0
				for _, pos := range s.Positions {
					assetLabels = append(assetLabels, fmt.Sprintf("%s · %s", pos.Name, pos.Symbol))
					assetIDs = append(assetIDs, pos.ID)
					if pos.ID == s.EditorTargetID {
						selAssetIdx = len(assetIDs) - 1
					}
				}
				ui.Row(c).Gap(10).FillWidth().Children(func() {
					ui.Column(c).Grow(1).Gap(6).Children(func() {
						ui.Text(c, i18n.T(s.Language, "资产", "Asset")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
						if components.DropdownSelect(c, "ed-target", assetLabels, &selAssetIdx, &s.EditorTargetOpen, 222, 36, t) {
							s.SelectEditorTarget(assetIDs[selAssetIdx])
						}
					})
					ui.Box(c).Grow(1).Children(func() {
						components.DateTimePicker(c, "ed-time", i18n.T(s.Language, "成交时间", "Trade Time"),
							&s.EditorTime, &s.EditorTimePicker, isEN, now, t)
					})
				})

				// Row 2: Asset Category pills (locked when increasing existing or auto-matched via candidate)
				cats := []domain.AssetCategory{
					domain.CategoryUSStock, domain.CategoryCNStock, domain.CategoryBStock,
					domain.CategoryHKStock, domain.CategoryFund, domain.CategoryCrypto, domain.CategoryCash,
				}
				ui.Column(c).Gap(6).FillWidth().Children(func() {
					ui.Text(c, i18n.T(s.Language, "资产类别", "Category")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
					catDisabled := edLocked || edAutoLocked
					ui.Row(c).Gap(6).Wrap().Children(func() {
						for _, cat := range cats {
							on := s.EditorCat == cat
							if components.ToolPillButtonState(c, "ed-cat-"+string(cat), i18n.CategoryLabel(s.Language, cat), 28, on, catDisabled, t).Clicked() && !catDisabled {
								s.EditorCat = cat
								s.EditorCurrency = cat.DefaultCurrency()
								s.EditorFundingID = ""
								if cat == domain.CategoryCash {
									s.EditorCandidates = nil
									s.SetSheetFieldError("ed-name", "")
									s.SetSheetFieldError("ed-sym", "")
									s.SetSheetFieldError("ed-cost", "")
								} else if q := strings.TrimSpace(s.EditorName); q != "" {
									s.SearchEditorCandidates(q)
								} else if q := strings.TrimSpace(s.EditorSymbol); q != "" {
									s.SearchEditorCandidates(q)
								}
							}
						}
					})
				})

				// Mutex ① & ②: Non-cash new asset shows Name/Symbol + Live Candidates; existing shows read-only holding bar; cash hides both!
				if edLocked {
					ui.Row(c).FillWidth().Padding(10, 12).Radius(10).Background(t.Surface2).
						AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
						if edIsCash {
							ui.Textf(c, "%s：%s", i18n.T(s.Language, "当前余额", "Current Balance"), domain.FormatQuote(edPos.Quantity, edPos.QuoteCurrency, 2)).
								FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(t.Ink2)
							ui.Textf(c, "%s %s", i18n.T(s.Language, "币种", "Currency"), string(edPos.QuoteCurrency)).
								FontSize(11.5).TextColor(t.Mute)
						} else {
							ui.Textf(c, "%s：%s", i18n.T(s.Language, "当前持有", "Holding"), i18n.FormatQuantityWithUnit(s.Language, edPos.Quantity, edPos.Category, edPos.QuoteCurrency)).
								FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(t.Ink2)
							ui.Textf(c, "%s %s", i18n.T(s.Language, "当前成本价", "Avg Cost"), domain.FormatQuote(edPos.AverageCost, edPos.QuoteCurrency, 2)).
								FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
						}
					})
				} else if !edIsCash {
					nameSymRow := ui.Row(c.Key("ed-namesym-row")).Gap(10).FillWidth()
					nameSymRow.Children(func() {
						ui.Box(c).Grow(1).Children(func() {
							if components.FormFieldWithError(c, "ed-name", i18n.T(s.Language, "资产名称", "Asset Name"), &s.EditorName,
								i18n.T(s.Language, "输入名称搜索", "Search by name"), "",
								s.SheetFieldErrors["ed-name"], func() { s.SheetActiveErrorField = "ed-name" }, t) {
								s.ValidateSheetField("ed-name")
								s.SearchEditorCandidates(s.EditorName)
							}
						})
						ui.Box(c).Width(155).Children(func() {
							symHint := ""
							if edAutoLocked {
								symHint = i18n.T(s.Language, "已匹配", "Matched")
							}
							if components.FormFieldWithError(c, "ed-sym", i18n.T(s.Language, "资产代码", "Symbol"), &s.EditorSymbol,
								"AAPL / 510300", symHint,
								s.SheetFieldErrors["ed-sym"], func() { s.SheetActiveErrorField = "ed-sym" }, t) {
								s.ValidateSheetField("ed-sym")
								s.SearchEditorCandidates(s.EditorSymbol)
							}
						})
					})

					// Fixed-height single-line hint slot (never shifts modal height when candidates appear/disappear)
					ui.Row(c).FillWidth().Height(18).AlignItems(ui.Center).Children(func() {
						if edAutoLocked {
							ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
								components.VectorIcon(c, components.IconLock, 11.5, 1.8, t.Mute)
								ui.Text(c, i18n.T(s.Language, "已按行情源自动匹配类别与币种 ·", "Category & currency matched by quote ·")).FontSize(11.5).TextColor(t.Mute).SingleLine()
								unlock := ui.ButtonBase(c.Key("ed-unlock-manual")).Background(ui.Transparent).Cursor(ui.CursorPointer)
								unlock.Children(func() {
									ui.Text(c, i18n.T(s.Language, "改为手动填写", "Edit manually")).FontSize(11.5).FontWeight(600).TextColor(t.AccentText).SingleLine()
								})
								if unlock.Clicked() {
									s.UnlockEditorManual()
								}
							})
						} else {
							ui.Text(c, i18n.T(s.Language, "输入名称或代码可自动匹配行情；也可直接手动填写类别、代码与币种", "Type name or symbol to match quotes, or fill in manually")).
								FontSize(11.5).TextColor(t.Mute).SingleLine()
						}
					})

					// Render live search candidates as a floating overlay anchored beneath Name/Symbol so the dialog never jumps vertically.
					if cands := s.EditorCandidates; len(cands) > 0 {
						renderCandCard := func(panel ui.Element) {
							panel.Padding(6, 8).Radius(12).Background(t.Card).BorderWidth(1).BorderColor(t.Hair).Gap(3)
							panel.Children(func() {
								ui.Row(c).FillWidth().Padding(2, 4, 4, 4).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
									ui.Text(c, i18n.T(s.Language, "行情匹配候选 · 已持有将自动切换为增持", "Matches · Held items switch to Add")).FontSize(11).TextColor(t.Mute).SingleLine()
									cls := ui.ButtonBase(c.Key("ed-cand-close")).Background(ui.Transparent).Padding(0, 4).Cursor(ui.CursorPointer)
									cls.Children(func() {
										ui.Text(c, i18n.T(s.Language, "收起", "Close")).FontSize(11).FontWeight(500).TextColor(t.Mute).SingleLine()
									})
									if cls.Clicked() {
										s.EditorCandidates = nil
									}
								})
								maxC := min(5, len(cands))
								for i := 0; i < maxC; i++ {
									cand := cands[i]
									isHeld := s.FindMatchingPosition(cand.Symbol, cand.Category) != nil
									row := ui.ButtonBase(c.Key(fmt.Sprintf("ed-cand-%d", i))).Height(30).Padding(0, 8).Radius(8).
										Background(ui.Transparent).AlignItems(ui.Center).Justify(ui.SpaceBetween).FillWidth().Cursor(ui.CursorPointer)
									if row.Hovered() {
										row.Background(t.MenuHover)
									}
									row.Children(func() {
										ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
											ui.Text(c, cand.Name).FontSize(12.5).FontWeight(500).TextColor(t.Ink).SingleLine()
											if isHeld {
												ui.Row(c).Height(18).Padding(0, 6).Radius(999).Background(t.AccentSoft).
													AlignItems(ui.Center).Gap(3).Children(func() {
													components.VectorIcon(c, components.IconCheckCircle, 10, 2.0, t.AccentText)
													ui.Text(c, i18n.T(s.Language, "已持有", "Held")).FontSize(10).FontWeight(500).TextColor(t.AccentText).SingleLine()
												})
											}
										})
										ui.Text(c, cand.Symbol).FontSize(11.5).Font("monospace").TextColor(t.Mute).SingleLine()
									})
									if row.Clicked() {
										s.ApplyEditorCandidate(cand)
									}
								}
							})
						}

						nb := nameSymRow.Bounds()
						if nb.W > 0 {
							shadowA := float32(0.20)
							if t.Dark {
								shadowA = 0.44
							}
							ui.Overlay(c, func() {
								card := ui.Column(c.Key("ed-cand-float")).Absolute().
									Left(nb.X).Top(nb.Y + nb.H + 4).Width(nb.W).
									Shadow(0, 14, 34, -8, ui.RGBA(0, 0, 0, shadowA))
								renderCandCard(card)
							})
						} else {
							renderCandCard(ui.Column(c.Key("ed-cand-inline")).FillWidth())
						}
					}
				}

				// Currency 4-way segmented selector (CNY / HKD / USD / USDT; locked when existing or auto-matched)
				curIdx := 0
				curLabels := make([]string, len(domain.AllCurrencies))
				for i, cur := range domain.AllCurrencies {
					curLabels[i] = string(cur)
					if cur == edCur {
						curIdx = i
					}
				}
				curLbl := i18n.T(s.Language, "计价与成本币种", "Quote & Cost Currency")
				if edIsCash {
					curLbl = i18n.T(s.Language, "现金币种", "Cash Currency")
				}
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, curLbl).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
					if components.SegmentedPillTrackMotionDisabled(c, "ed-cur-seg", curLabels, &curIdx, 24, false, edLocked || edAutoLocked, t, s.ReducedMotion) {
						s.EditorCurrency = domain.AllCurrencies[curIdx]
						edCur = s.EditorCurrency
						s.EditorFundingID = ""
					}
				})

				// Cost Mode toggle (only shown for new non-cash assets; hidden for cash & existing 增持)
				if !edIsCash && !edLocked {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, i18n.T(s.Language, "成本录入方式", "Cost Mode")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
						prevMode := s.EditorCostMode
						nextMode := prevMode
						if components.SegmentedPillTrackMotion(c, "ed-cost-mode", []string{
							i18n.T(s.Language, "总成本", "Total Cost"),
							i18n.T(s.Language, "成本价", "Unit Cost"),
						}, &nextMode, 24, false, t, s.ReducedMotion) {
							s.SwitchEditorCostMode(prevMode, nextMode)
						}
					})
				}

				// Quantity + Cost inputs (R6-N4: category-aware labels & unit suffixes)
				if edIsCash {
					qtyLbl := edUnit.IncLabel
					if components.FormFieldWithError(c, "ed-qty", qtyLbl, &s.EditorQty, "0.00", string(edCur),
						s.SheetFieldErrors["ed-qty"], func() { s.SheetActiveErrorField = "ed-qty" }, t) {
						s.ValidateSheetField("ed-qty")
					}
				} else {
					qtyLabel := edUnit.AddLabel
					costLabel := i18n.T(s.Language, "总成本", "Total Cost")
					if edLocked {
						qtyLabel = edUnit.IncLabel
						costLabel = i18n.T(s.Language, "增持单价", "Unit Price")
					} else if s.EditorCostMode == 1 {
						costLabel = i18n.T(s.Language, "成本价", "Unit Cost")
					}
					ui.Row(c).Gap(10).FillWidth().Children(func() {
						ui.Box(c).Grow(1).Children(func() {
							if components.FormFieldWithError(c, "ed-qty", qtyLabel, &s.EditorQty, "0", edUnit.Unit,
								s.SheetFieldErrors["ed-qty"], func() { s.SheetActiveErrorField = "ed-qty" }, t) {
								s.InvalidateEditorCostCache()
								s.ValidateSheetField("ed-qty")
							}
						})
						ui.Box(c).Grow(1).Children(func() {
							if components.FormFieldWithError(c, "ed-cost", costLabel, &s.EditorCost, "0", string(edCur),
								s.SheetFieldErrors["ed-cost"], func() { s.SheetActiveErrorField = "ed-cost" }, t) {
								s.InvalidateEditorCostCache()
								s.ValidateSheetField("ed-cost")
							}
						})
					})

					// Fees + Same-Currency Funding Source dropdown
					sameCash := s.CashPositionsForCurrency(edCur)
					fundOpts := make([]string, 0, len(sameCash)+1)
					fundIDs := make([]string, 0, len(sameCash)+1)
					fundOpts = append(fundOpts, i18n.T(s.Language, "外部资金（不扣减现金）", "External funds"))
					fundIDs = append(fundIDs, "")
					selFundIdx := 0
					for _, cp := range sameCash {
						fundOpts = append(fundOpts, fmt.Sprintf("%s（%s）", cp.Name, domain.FormatQuote(cp.Quantity, cp.QuoteCurrency, 0)))
						fundIDs = append(fundIDs, cp.ID)
						if cp.ID == s.EditorFundingID {
							selFundIdx = len(fundIDs) - 1
						}
					}
					ui.Row(c).Gap(10).FillWidth().Children(func() {
						ui.Box(c).Width(145).Children(func() {
							if components.FormFieldWithError(c, "ed-fees", i18n.T(s.Language, "手续费", "Fees"), &s.EditorFees, "0", string(edCur),
								s.SheetFieldErrors["ed-fees"], func() { s.SheetActiveErrorField = "ed-fees" }, t) {
								s.ValidateSheetField("ed-fees")
							}
						})
						ui.Column(c).Grow(1).Gap(6).Children(func() {
							ui.Textf(c, i18n.T(s.Language, "资金来源（%s 同币种）", "Funding (%s only)"), string(edCur)).
								FontSize(11.5).FontWeight(450).TextColor(t.Mute)
							if components.DropdownSelect(c, "ed-funding", fundOpts, &selFundIdx, &s.EditorFundingOpen, 297, 36, t) {
								s.EditorFundingID = fundIDs[selFundIdx]
							}
						})
					})
				}

				// Bottom live summary bar
				qtyD, okQ := domain.ParseDecimal(s.EditorQty)
				if !okQ || qtyD.IsNegative() {
					qtyD = decimal.Zero
				}
				ui.Row(c).FillWidth().Padding(10, 12).Radius(10).Background(t.Surface2).
					Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					if edIsCash {
						afterBal := qtyD
						if edLocked {
							afterBal = edPos.Quantity.Add(qtyD)
						} else if same := s.CashPositionsForCurrency(edCur); len(same) > 0 {
							afterBal = same[0].Quantity.Add(qtyD)
						}
						lbl := i18n.T(s.Language, "存入后余额", "Balance After")
						ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
							ui.Text(c, lbl+"：").FontSize(12).TextColor(t.Mute)
							ui.Text(c, domain.FormatQuote(afterBal, edCur, 2)).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
						})
						ui.Text(c, i18n.T(s.Language, "按面值 1:1 记账", "1:1 face value")).FontSize(11.5).TextColor(t.Mute)
					} else {
						afterQty := qtyD
						if edLocked {
							afterQty = edPos.Quantity.Add(qtyD)
						}
						costD, _ := domain.ParseDecimal(s.EditorCost)
						feeD, _ := domain.ParseDecimal(s.EditorFees)
						if feeD.IsNegative() {
							feeD = decimal.Zero
						}
						var addTotal decimal.Decimal
						if edLocked || s.EditorCostMode == 1 {
							addTotal = costD.Mul(qtyD).Add(feeD)
						} else {
							addTotal = costD.Add(feeD)
						}
						lbl := i18n.T(s.Language, "添加后"+edUnit.Noun, "Total "+edUnit.Noun)
						if edLocked {
							lbl = i18n.T(s.Language, "增持后"+edUnit.Noun, "New "+edUnit.Noun)
						}
						ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
							ui.Text(c, lbl+"：").FontSize(12).TextColor(t.Mute)
							ui.Text(c, i18n.FormatQuantityWithUnit(s.Language, afterQty, s.EditorCat, edCur)).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
						})
						ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
							ui.Text(c, i18n.T(s.Language, "含手续费成本", "Cost + Fees")).FontSize(12).TextColor(t.Mute)
							ui.Text(c, domain.FormatQuote(addTotal, edCur, 2)).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
						})
					}
				})
			})
		})

		cta := i18n.T(s.Language, "添加资产", "Add Holding")
		if edLocked {
			cta = i18n.T(s.Language, "记录增持", "Record Add")
		} else if edIsCash {
			cta = i18n.T(s.Language, "存入现金", "Deposit Cash")
		}
		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), cta, false, false, func() {
			s.SubmitEditor()
		}, t)
	})
}

// 2. Sell Holding Sheet (§10.12 NEW-3: asset dropdown, Sell All button, 2-way Net Proceeds, strictly same-currency deposit, DateTimePicker)
func renderTradeSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	p := s.TradeTargetPosition()
	if p == nil {
		s.ActiveSheet = app.SheetNone
		return
	}
	now := time.Now()
	isEN := s.Language == domain.LangEN
	curCode := string(p.QuoteCurrency)
	trUnit := i18n.GetAssetUnitMeta(s.Language, p.Category)
	tradeOrder := []string{"tr-qty", "tr-price", "tr-fees", "tr-net"}

	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "卖出资产", "Sell Holding"),
			fmt.Sprintf("%s (%s) · %s %s", p.Name, p.Symbol,
				trUnit.CurLabel, i18n.FormatQuantityWithUnit(s.Language, p.Quantity, p.Category, p.QuoteCurrency)), t)
		components.SheetErrorBanner(c, s.SheetFieldErrors, tradeOrder, s.SheetActiveErrorField, isEN, t)

		ui.Column(c).FillWidth().Padding(16, 24, 16, 24).Gap(13).Children(func() {
			// Row 1: Non-cash asset selector + DateTimePicker
			nonCash := s.NonCashPositions()
			ncLabels := make([]string, len(nonCash))
			selIdx := 0
			for i, np := range nonCash {
				ncLabels[i] = fmt.Sprintf("%s · %s", np.Name, np.Symbol)
				if np.ID == p.ID {
					selIdx = i
				}
			}
			ui.Row(c).Gap(10).FillWidth().Children(func() {
				ui.Column(c).Grow(1).Gap(6).Children(func() {
					ui.Text(c, i18n.T(s.Language, "卖出资产（不含现金）", "Asset (Non-Cash)")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
					if components.DropdownSelect(c, "tr-asset", ncLabels, &selIdx, &s.TradeAssetOpen, 212, 36, t) {
						s.SelectTradePosition(nonCash[selIdx].ID)
					}
				})
				ui.Box(c).Grow(1).Children(func() {
					components.DateTimePicker(c, "tr-time", i18n.T(s.Language, "成交时间", "Trade Time"),
						&s.TradeTime, &s.TradeTimePicker, isEN, now, t)
				})
			})

			// Row 2: Sell Qty (category-aware label/unit + clickable "全部卖出") + Execution Price
			ui.Row(c).Gap(10).FillWidth().Children(func() {
				ui.Box(c).Grow(1).Children(func() {
					changed, sellAll := components.FormFieldWithAction(c, "tr-qty",
						trUnit.SellLabel,
						&s.TradeQty, domain.FormatNumber(p.Quantity, -1), trUnit.Unit,
						i18n.T(s.Language, "全部卖出", "Sell All"),
						s.SheetFieldErrors["tr-qty"], func() { s.SheetActiveErrorField = "tr-qty" }, t)
					if sellAll {
						s.TradeQty = p.Quantity.String()
						s.SyncTradeNetFromInputs()
						s.ValidateSheetField("tr-qty")
					} else if changed {
						s.SyncTradeNetFromInputs()
						s.ValidateSheetField("tr-qty")
					}
				})
				ui.Box(c).Grow(1).Children(func() {
					if components.FormFieldWithError(c, "tr-price", i18n.T(s.Language, "成交均价", "Execution Price"),
						&s.TradePrice, p.LatestPrice.String(), curCode,
						s.SheetFieldErrors["tr-price"], func() { s.SheetActiveErrorField = "tr-price" }, t) {
						s.SyncTradeNetFromInputs()
						s.ValidateSheetField("tr-price")
					}
				})
			})

			// Row 3: Fees + 2-way synced Net Proceeds (实际到账 = 份额 × 均价 − 手续费)
			ui.Row(c).Gap(10).FillWidth().Children(func() {
				ui.Box(c).Grow(1).Children(func() {
					if components.FormFieldWithError(c, "tr-fees", i18n.T(s.Language, "手续费", "Fees"),
						&s.TradeFees, "0", curCode,
						s.SheetFieldErrors["tr-fees"], func() { s.SheetActiveErrorField = "tr-fees" }, t) {
						s.SyncTradeNetFromInputs()
						s.ValidateSheetField("tr-fees")
					}
				})
				ui.Box(c).Grow(1).Children(func() {
					if components.FormFieldWithError(c, "tr-net", i18n.T(s.Language, "实际到账", "Net Proceeds"),
						&s.TradeNetProceeds, "0.00", curCode,
						s.SheetFieldErrors["tr-net"], func() { s.SheetActiveErrorField = "tr-net" }, t) {
						s.SyncTradePriceFromNet()
						s.ValidateSheetField("tr-net")
					}
				})
			})

			// Row 4: Deposit account (STRICTLY filtered to same QuoteCurrency!)
			sameCash := s.CashPositionsForCurrency(p.QuoteCurrency)
			depLabels := make([]string, 0, len(sameCash)+2)
			depIDs := make([]string, 0, len(sameCash)+2)
			depLabels = append(depLabels, i18n.T(s.Language, "外部账户（不入现金）", "External account (no cash credit)"))
			depIDs = append(depIDs, "")
			for _, cp := range sameCash {
				depLabels = append(depLabels, fmt.Sprintf("%s（%s）", cp.Name, domain.FormatQuote(cp.Quantity, cp.QuoteCurrency, 0)))
				depIDs = append(depIDs, cp.ID)
			}
			if len(sameCash) == 0 {
				depLabels = append(depLabels, fmt.Sprintf(i18n.T(s.Language, "自动新建 %s 现金账户并入账", "Create & credit %s Cash"), curCode))
				depIDs = append(depIDs, "__create__")
			}
			selDepIdx := 0
			for i, id := range depIDs {
				if id == s.TradeDepositID {
					selDepIdx = i
					break
				}
			}
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Textf(c, i18n.T(s.Language, "收款账户（严格匹配 %s 同币种）", "Deposit Account (%s only)"), curCode).
					FontSize(11.5).FontWeight(450).TextColor(t.Mute)
				if components.DropdownSelect(c, "tr-dest", depLabels, &selDepIdx, &s.TradeDestOpen, 432, 36, t) {
					s.TradeDepositID = depIDs[selDepIdx]
					if s.TradeDepositID != "" {
						s.TradeDestIdx = 1
					} else {
						s.TradeDestIdx = 0
					}
				}
			})

			// Bottom live summary bar: Remaining Qty + Est. Realized P&L
			qtyD, okQ := domain.ParseDecimal(s.TradeQty)
			priceD, okP := domain.ParseDecimal(s.TradePrice)
			feesD, _ := domain.ParseDecimal(s.TradeFees)
			if feesD.IsNegative() {
				feesD = decimal.Zero
			}
			remQty := p.Quantity
			if okQ && qtyD.IsPositive() {
				remQty = p.Quantity.Sub(qtyD)
				if remQty.IsNegative() {
					remQty = decimal.Zero
				}
			}
			ui.Row(c).FillWidth().Padding(10, 12).Radius(10).Background(t.Surface2).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.T(s.Language, "卖出后剩余"+trUnit.Noun+"：", "Remaining "+trUnit.Noun+": ")).FontSize(12).TextColor(t.Mute)
					ui.Text(c, i18n.FormatQuantityWithUnit(s.Language, remQty, p.Category, p.QuoteCurrency)).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
				})
				if okQ && qtyD.IsPositive() && okP && !priceD.IsNegative() {
					proceeds := qtyD.Mul(priceD).Sub(feesD)
					realized := proceeds.Sub(p.AverageCost.Mul(qtyD))
					col := t.Mute
					sign := ""
					if realized.IsPositive() {
						col = t.Up
						sign = "+"
					} else if realized.IsNegative() {
						col = t.Down
					}
					ui.Textf(c, "%s %s%s", i18n.T(s.Language, "预计已实现盈亏", "Est. Realized"), sign, domain.FormatQuote(realized, p.QuoteCurrency, 2)).
						FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(col)
				} else {
					ui.Text(c, i18n.T(s.Language, "输入"+trUnit.Noun+"查看预计盈亏", "Enter qty for est. P&L")).FontSize(11.5).TextColor(t.Mute)
				}
			})
		})

		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), i18n.T(s.Language, "记录卖出", "Record Sell"), false, false, func() {
			s.SubmitSell()
		}, t)
	})
}

// 3. Reconcile / Update Balance Sheet (§10.12 NEW-3: dynamic title, binary 已核对/暂不确定, 2-step zero confirm, immediate calibration)
func renderReconcileSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	p := s.ReconcileTargetPosition()
	if p == nil {
		s.ActiveSheet = app.SheetNone
		return
	}
	isEN := s.Language == domain.LangEN
	isCash := p.Category == domain.CategoryCash
	curCode := string(p.QuoteCurrency)
	rcUnit := i18n.GetAssetUnitMeta(s.Language, p.Category)
	// R6-B1 & R6-N4: Quantity fields show category unit (股 / 份 / 枚) for non-cash, and currency code ONLY for cash!
	qtySuffix := rcUnit.Unit
	if isCash {
		qtySuffix = curCode
	}
	reconOrder := []string{"rc-qty", "rc-cost", "rc-note"}

	title := i18n.T(s.Language, "更新持仓", "Reconcile Holding")
	sub := fmt.Sprintf("%s (%s)", p.Name, p.Symbol)
	if isCash {
		title = i18n.T(s.Language, "更新余额", "Update Balance")
		sub = fmt.Sprintf("%s · %s %s", p.Name, rcUnit.CurLabel, domain.FormatQuote(p.Quantity, p.QuoteCurrency, 2))
	}

	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, title, sub, t)
		components.SheetErrorBanner(c, s.SheetFieldErrors, reconOrder, s.SheetActiveErrorField, isEN, t)

		ui.Scroll(c.Key("recon-scroll")).MaxHeight(500).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(16, 24, 16, 24).Gap(13).Children(func() {
				// Row 1: Asset selector (all holdings) + Current Qty / Balance read-only
				posLabels := make([]string, len(s.Positions))
				selIdx := 0
				for i, pos := range s.Positions {
					posLabels[i] = fmt.Sprintf("%s · %s", pos.Name, pos.Symbol)
					if pos.ID == p.ID {
						selIdx = i
					}
				}
				ui.Row(c).Gap(10).FillWidth().Children(func() {
					ui.Column(c).Grow(1).Gap(6).Children(func() {
						ui.Text(c, i18n.T(s.Language, "资产", "Asset")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
						if components.DropdownSelect(c, "rc-asset", posLabels, &selIdx, &s.ReconAssetOpen, 212, 36, t) {
							s.SelectReconcilePosition(s.Positions[selIdx].ID)
						}
					})
					ui.Box(c).Grow(1).Children(func() {
						components.ReadOnlyField(c, rcUnit.CurLabel, domain.FormatNumber(p.Quantity, -1), qtySuffix, t)
					})
				})

				// Row 2: Actual Qty / Actual Balance
				if components.FormFieldWithError(c, "rc-qty", rcUnit.ActLabel, &s.ReconActualQty, p.Quantity.String(), qtySuffix,
					s.SheetFieldErrors["rc-qty"], func() { s.SheetActiveErrorField = "rc-qty" }, t) {
					s.ReconZeroArmed = false
					s.ValidateSheetField("rc-qty")
				}

				// Row 3 (Non-Cash only): Binary Cost Status ("已核对" / "暂不确定") + conditional Cost Mode & Cost Input
				if !isCash {
					knownIdx := 0
					if !s.ReconCostKnown {
						knownIdx = 1
					}
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, i18n.T(s.Language, "成本状态", "Cost Status")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
						if components.SegmentedPillTrackMotion(c, "rc-cost-known", []string{
							i18n.T(s.Language, "已核对", "Verified"),
							i18n.T(s.Language, "暂不确定", "Unknown"),
						}, &knownIdx, 24, false, t, s.ReducedMotion) {
							s.ReconCostKnown = knownIdx == 0
							if !s.ReconCostKnown {
								s.SetSheetFieldError("rc-cost", "")
							}
						}
					})

					if s.ReconCostKnown {
						ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
							ui.Text(c, i18n.T(s.Language, "成本录入方式", "Cost Mode")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
							prevM := s.ReconCostMode
							nextM := prevM
							if components.SegmentedPillTrackMotion(c, "rc-cost-mode", []string{
								i18n.T(s.Language, "总成本", "Total Cost"),
								i18n.T(s.Language, "成本价", "Unit Cost"),
							}, &nextM, 24, false, t, s.ReducedMotion) {
								s.SwitchReconcileCostMode(prevM, nextM)
							}
						})
						costLbl := i18n.T(s.Language, "实际总成本", "Actual Total Cost")
						if s.ReconCostMode == 1 {
							costLbl = i18n.T(s.Language, "实际成本价", "Actual Unit Cost")
						}
						if components.FormFieldWithError(c, "rc-cost", costLbl, &s.ReconCost, "0.00", curCode,
							s.SheetFieldErrors["rc-cost"], func() { s.SheetActiveErrorField = "rc-cost" }, t) {
							s.ValidateSheetField("rc-cost")
						}
					} else {
						ui.Box(c).FillWidth().Padding(9, 12).Radius(10).Background(t.Surface2).Children(func() {
							ui.Text(c, i18n.T(s.Language, "成本不确定时，持仓收益和收益率将显示为 —。", "Unrealized P&L and return will display as — while cost is unknown.")).
								FontSize(11.5).TextColor(t.Mute)
						})
					}
				}

				// Row 4: Reason (4 v0.1.15 reasons) + Optional Note
				ui.Row(c).Gap(10).FillWidth().Children(func() {
					ui.Column(c).Grow(1).Gap(6).Children(func() {
						ui.Text(c, i18n.T(s.Language, "更新原因", "Reason")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
						components.DropdownSelect(c, "rc-reason", []string{
							i18n.T(s.Language, "与平台核对", "Broker reconciliation"),
							i18n.T(s.Language, "长期未记账", "Catch-up adjustment"),
							i18n.T(s.Language, "更正录入", "Correct entry"),
							i18n.T(s.Language, "其他", "Other"),
						}, &s.ReconReasonIdx, &s.ReconReasonOpen, 212, 36, t)
					})
					ui.Box(c).Grow(1).Children(func() {
						components.FormFieldWithError(c, "rc-note", i18n.T(s.Language, "备注", "Note"), &s.ReconNote,
							i18n.T(s.Language, "核对备注（选填）", "Optional note"), "",
							s.SheetFieldErrors["rc-note"], func() { s.SheetActiveErrorField = "rc-note" }, t)
					})
				})

				// Zero-quantity 2-step confirmation warning card
				if s.ReconZeroArmed {
					ui.Column(c).FillWidth().Padding(10, 12).Radius(10).Background(t.BadWash).
						BorderWidth(1).BorderColor(t.Bad).Gap(4).Children(func() {
						ui.Text(c, i18n.T(s.Language, "确认清零该持仓？", "Confirm closing this position?")).FontSize(12.5).FontWeight(600).TextColor(t.Bad)
						ui.Textf(c, i18n.T(s.Language, "将把 %s "+rcUnit.Noun+"校准为 0 并移出当前持有列表，不计入现金流与已实现盈亏。",
							"Sets %s to 0 and removes it from current holdings without recording cash flow or realized P&L."), p.Name).
							FontSize(11.5).TextColor(t.Ink2)
					})
				}

				ui.Box(c).FillWidth().Padding(9, 12).Radius(10).Background(t.Surface2).Children(func() {
					ui.Text(c, i18n.T(s.Language, "仅校准当前持仓，不影响现金余额与已实现收益。",
						"Updates current holding only; does not affect cash or realized P&L.")).
						FontSize(11.5).TextColor(t.Mute)
				})
			})
		})

		primaryLbl := i18n.T(s.Language, "保存更新", "Save Update")
		primaryDanger := false
		if s.ReconZeroArmed {
			primaryLbl = i18n.T(s.Language, "确认清零", "Confirm Clear")
			primaryDanger = true
		}
		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), primaryLbl, primaryDanger, false, func() {
			s.SubmitReconcile()
		}, t)
	})
}

// 4. Opening Balance Review Sheet (§10.12 NEW-3: qty + total cost + live unit cost preview only; no editable recorded-at time)
func renderOpeningBalanceSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	p := s.SelectedPosition()
	if p == nil {
		s.ActiveSheet = app.SheetNone
		return
	}
	curCode := string(p.QuoteCurrency)
	obUnit := i18n.GetAssetUnitMeta(s.Language, p.Category)
	obQtySuffix := obUnit.Unit
	if p.Category == domain.CategoryCash {
		obQtySuffix = curCode
	}
	obOrder := []string{"ob-qty", "ob-cost"}
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "核对期初持仓", "Review Opening Balance"),
			fmt.Sprintf("%s (%s)", p.Name, p.Symbol), t)
		components.SheetErrorBanner(c, s.SheetFieldErrors, obOrder, s.SheetActiveErrorField, s.Language == domain.LangEN, t)

		ui.Column(c).FillWidth().Padding(16, 24, 16, 24).Gap(13).Children(func() {
			ui.Row(c).Gap(10).FillWidth().Children(func() {
				ui.Box(c).Grow(1).Children(func() {
					components.ReadOnlyField(c, i18n.T(s.Language, "资产", "Asset"), p.Name, p.Symbol, t)
				})
				ui.Box(c).Width(140).Children(func() {
					components.ReadOnlyField(c, i18n.T(s.Language, "计价币种", "Currency"), curCode, "", t)
				})
			})
			ui.Row(c).Gap(10).FillWidth().Children(func() {
				ui.Box(c).Grow(1).Children(func() {
					if components.FormFieldWithError(c, "ob-qty", obUnit.ObLabel, &s.OpeningQty, p.Quantity.String(), obQtySuffix,
						s.SheetFieldErrors["ob-qty"], func() { s.SheetActiveErrorField = "ob-qty" }, t) {
						s.ValidateSheetField("ob-qty")
					}
				})
				ui.Box(c).Grow(1).Children(func() {
					if components.FormFieldWithError(c, "ob-cost", i18n.T(s.Language, "期初总成本", "Opening Total Cost"), &s.OpeningCost, p.TotalCost.String(), curCode,
						s.SheetFieldErrors["ob-cost"], func() { s.SheetActiveErrorField = "ob-cost" }, t) {
						s.ValidateSheetField("ob-cost")
					}
				})
			})

			// Live computed opening unit cost preview (R6-N4: category-aware / 股, / 份, / 枚)
			unitTxt := "—"
			if qD, ok1 := domain.ParseDecimal(s.OpeningQty); ok1 && qD.IsPositive() {
				if cD, ok2 := domain.ParseDecimal(s.OpeningCost); ok2 && !cD.IsNegative() {
					unitTxt = domain.FormatQuote(cD.Div(qD), p.QuoteCurrency, 4)
					if obUnit.UnitPriceSuffix != "" {
						unitTxt += " " + obUnit.UnitPriceSuffix
					}
				}
			}
			ui.Row(c).FillWidth().Padding(10, 12).Radius(10).Background(t.Surface2).
				Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T(s.Language, "折合成本单价", "Implied Unit Cost")).FontSize(12).TextColor(t.Ink2)
				ui.Text(c, unitTxt).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
			})

			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T(s.Language, "核对状态", "Review Status")).FontSize(12).TextColor(t.Mute)
				components.DropdownSelect(c, "ob-status", []string{
					i18n.T(s.Language, "已核对确认", "Reviewed & Confirmed"),
					i18n.T(s.Language, "保持待核对", "Keep Pending Review"),
				}, &s.OpeningStatusIdx, &s.OpeningStatusOpen, 210, 32, t)
			})
		})

		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), i18n.T(s.Language, "保存期初", "Save Opening"), false, false, func() {
			s.SubmitOpeningReview()
		}, t)
	})
}

// 5. Cash Withdrawal Sheet (§10.12 NEW-3: cash selector, clickable "全部转出", live remaining preview, §10.11 DateTimePicker)
func renderCashOutSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	p := s.CashOutTargetPosition()
	if p == nil {
		s.ActiveSheet = app.SheetNone
		return
	}
	now := time.Now()
	isEN := s.Language == domain.LangEN
	curCode := string(p.QuoteCurrency)
	coOrder := []string{"co-amt"}
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "转出现金", "Withdraw Cash"),
			fmt.Sprintf("%s · %s %s", p.Name, i18n.T(s.Language, "当前余额", "Available"), domain.FormatQuote(p.Quantity, p.QuoteCurrency, 2)), t)
		components.SheetErrorBanner(c, s.SheetFieldErrors, coOrder, s.SheetActiveErrorField, isEN, t)

		ui.Column(c).FillWidth().Padding(16, 24, 16, 24).Gap(13).Children(func() {
			// Row 1: Cash Account selector + DateTimePicker
			cashList := s.CashPositions()
			cashLabels := make([]string, len(cashList))
			selIdx := 0
			for i, cp := range cashList {
				cashLabels[i] = fmt.Sprintf("%s · %s", cp.Name, string(cp.QuoteCurrency))
				if cp.ID == p.ID {
					selIdx = i
				}
			}
			ui.Row(c).Gap(10).FillWidth().Children(func() {
				ui.Column(c).Grow(1).Gap(6).Children(func() {
					ui.Text(c, i18n.T(s.Language, "现金资产", "Cash Account")).FontSize(11.5).FontWeight(450).TextColor(t.Mute)
					if components.DropdownSelect(c, "co-asset", cashLabels, &selIdx, &s.CashOutAssetOpen, 212, 36, t) {
						s.SelectCashOutPosition(cashList[selIdx].ID)
					}
				})
				ui.Box(c).Grow(1).Children(func() {
					components.DateTimePicker(c, "co-time", i18n.T(s.Language, "转出时间", "Withdrawal Time"),
						&s.CashOutTime, &s.CashOutTimePicker, isEN, now, t)
				})
			})

			// Row 2: Amount with clickable "全部转出" pill button
			changed, withdrawAll := components.FormFieldWithAction(c, "co-amt",
				i18n.T(s.Language, "转出金额", "Withdrawal Amount"),
				&s.CashOutAmount, "0.00", curCode,
				i18n.T(s.Language, "全部转出", "Withdraw All"),
				s.SheetFieldErrors["co-amt"], func() { s.SheetActiveErrorField = "co-amt" }, t)
			if withdrawAll {
				s.CashOutAmount = p.Quantity.String()
				s.ValidateSheetField("co-amt")
			} else if changed {
				s.ValidateSheetField("co-amt")
			}

			// Row 3: Live remaining balance preview
			rem := p.Quantity
			if amtD, ok := domain.ParseDecimal(s.CashOutAmount); ok && amtD.IsPositive() {
				rem = p.Quantity.Sub(amtD)
				if rem.IsNegative() {
					rem = decimal.Zero
				}
			}
			ui.Row(c).FillWidth().Padding(10, 12).Radius(10).Background(t.Surface2).
				Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T(s.Language, "转出后余额", "Remaining Balance")).FontSize(12).TextColor(t.Mute)
				ui.Text(c, domain.FormatQuote(rem, p.QuoteCurrency, 2)).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
			})
		})

		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), i18n.T(s.Language, "记录转出", "Record Withdrawal"), false, false, func() {
			s.SubmitCashOut()
		}, t)
	})
}

// 6. Activity Record Detail Sheet (1:1 Design Spec: clean divide-y rows + red-bordered "撤销这条记录？" warning card + left footer "撤销记录" -> "确认撤销记录")
func renderDetailSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	item := s.DetailItem
	title := i18n.T(s.Language, "交易记录", "Trade Detail")
	switch item.DetailType {
	case "reconcile":
		title = i18n.T(s.Language, "持仓校准详情", "Reconciliation Detail")
	case "closure":
		title = i18n.T(s.Language, "清仓记录详情", "Closure Detail")
	case "opening":
		title = i18n.T(s.Language, "期初持仓详情", "Opening Balance Detail")
	}

	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, title, item.AssetName, t)

		ui.Column(c).FillWidth().Padding(14, 24, 18, 24).Gap(12).Children(func() {
			// Clean divide-y detail rows matching Design Spec (h=38px, hairline divider, 13px font)
			ui.Column(c).FillWidth().Children(func() {
				for i, kv := range item.Rows {
					bw := float32(1)
					if i == len(item.Rows)-1 {
						bw = 0
					}
					ui.Row(c).Height(38).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).
						BorderWidth(0, 0, bw, 0).BorderColor(t.Hair2).Children(func() {
						ui.Text(c, kv[0]).FontSize(13).TextColor(t.Mute)
						ui.Text(c, kv[1]).FontSize(13).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
					})
				}
			})

			// 1:1 Design Spec #detail-undo-confirm: red-bordered BadWash box with bold "撤销这条记录？" title + undoHint (no duplicate buttons inside)
			if s.DetailUndoArmed {
				ui.Column(c).FillWidth().Padding(12).Radius(10).Background(t.BadWash).
					BorderWidth(1).BorderColor(t.Bad).Gap(6).Children(func() {
					ui.Text(c, i18n.T(s.Language, "撤销这条记录？", "Undo this record?")).FontSize(12).FontWeight(600).TextColor(t.Bad)
					ui.Text(c, item.UndoHint).FontSize(12).TextColor(t.Ink2)
				})
			}
		})

		leftLbl := i18n.T(s.Language, "撤销记录", "Undo Record")
		if s.DetailUndoArmed {
			leftLbl = i18n.T(s.Language, "确认撤销记录", "Confirm Undo")
		}
		sheetFooterWithLeft(c, s, leftLbl, func() {
			if !s.DetailUndoArmed {
				s.DetailUndoArmed = true
				return
			}
			s.UndoActivityItem()
		}, "", i18n.T(s.Language, "完成", "Done"), false, false, func() {
			s.ActiveSheet = app.SheetNone
			s.DetailUndoArmed = false
		}, t)
	})
}

// 7. DeepSeek LLM API Configuration Sheet
func renderLLMSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, "DeepSeek API", "", t)

		ui.Column(c).FillWidth().Padding(18, 24, 18, 24).Gap(12).Children(func() {
			modelOpts := s.LLMModelOptions()
			if s.LLMModelIdx < 0 || s.LLMModelIdx >= len(modelOpts) {
				s.LLMModelIdx = 0
			}
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T(s.Language, "默认推理模型", "Default Model")).FontSize(12).TextColor(t.Mute)
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					components.DropdownSelect(c, "llm-model-dd", modelOpts, &s.LLMModelIdx, &s.LLMModelOpen, 210, 32, t)
					refBtn := ui.ButtonBase(c.Key("llm-model-ref")).Size(32, 32).Radius(999).Background(t.Card).
						BorderWidth(1).BorderColor(t.Hair).AlignItems(ui.Center).Justify(ui.Center).
						Label(i18n.T(s.Language, "刷新模型列表", "Refresh models")).Cursor(ui.CursorPointer)
					if refBtn.Hovered() {
						refBtn.BorderColor(t.Ink2)
					}
					components.ThemedTooltip(c, refBtn, i18n.T(s.Language, "自动检查并拉取最新模型列表", "Fetch latest available models"), 200, t)
					refBtn.Children(func() {
						components.VectorIconSpin(c, "llm-ref-spin", components.IconRefresh, 13, 2.0, t.Ink2, s.LLMModelsLoading, s.ReducedMotion)
					})
					if refBtn.Clicked() {
						s.RefreshLLMModels(false)
					}
				})
			})

			components.APIKeyField(c, "llm-key", "DeepSeek API Key", &s.LLMKeyDraft, &s.LLMKeyRevealed, "sk-...", t)

			if s.LLMStatusMsg != "" {
				stCol := t.AccentText
				if strings.HasPrefix(s.LLMStatusMsg, "验证失败") {
					stCol = t.Bad
				}
				ui.Text(c, s.LLMStatusMsg).FontSize(12).FontWeight(500).TextColor(stCol)
			}
		})

		ui.Row(c).FillWidth().Padding(12, 24, 14, 24).Background(t.Surface2).Justify(ui.End).AlignItems(ui.Center).Gap(8).
			BorderWidth(1, 0, 0, 0).BorderColor(t.Hair).Children(func() {
			if components.SecondaryPillButton(c, "llm-cancel", i18n.T(s.Language, "取消", "Cancel"), t, false).Clicked() {
				s.ActiveSheet = app.SheetNone
			}
			if components.SecondaryPillButton(c, "llm-save", i18n.T(s.Language, "保存", "Save"), t, false).Clicked() {
				s.SaveLLMConfig(false)
			}
			if components.PrimaryPillButton(c, "llm-verify", i18n.T(s.Language, "验证并保存", "Verify & Save"), t, strings.TrimSpace(s.LLMKeyDraft) == "").Clicked() {
				s.SaveLLMConfig(true)
			}
		})
	})
}

// 8. Web Search Providers Sheet (all 6 providers)
func renderSearchSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "搜索 API", "Search API"), "", t)

		ui.Scroll(c.Key("search-cfg-scroll")).MaxHeight(390).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(16, 24, 16, 24).Gap(10).Children(func() {
				for i := range s.SearchProviders {
					sp := &s.SearchProviders[i]
					enabled := sp.Enabled
					if v, ok := s.SearchEnabledDrafts[sp.ID]; ok {
						enabled = v
					}
					val := s.SearchKeyDrafts[sp.ID]
					bc := t.Hair
					if enabled {
						bc = t.AccentText
					}
					ui.Column(c).FillWidth().Padding(10, 12).Radius(10).Background(t.Card).BorderWidth(1).BorderColor(bc).Gap(8).Children(func() {
						ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
							ui.Column(c).Gap(2).Children(func() {
								ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
									ui.Text(c, sp.Name).FontSize(13).FontWeight(500).TextColor(t.Ink)
									stTxt := i18n.T(s.Language, "未启用", "Off")
									stCol := t.Mute
									if enabled {
										if !sp.Shared && strings.TrimSpace(val) == "" {
											stTxt = i18n.T(s.Language, "待填 Key", "Key needed")
											stCol = t.Warn
										} else if sp.ID == ai.SearchDeepSeek && !s.LLMConfigured() {
											stTxt = i18n.T(s.Language, "待配 DeepSeek Key", "Needs DeepSeek Key")
											stCol = t.Warn
										} else {
											stTxt = i18n.T(s.Language, "已启用", "Active")
											stCol = t.Good
										}
									}
									ui.Text(c, stTxt).FontSize(11).FontWeight(450).TextColor(stCol)
								})
								ui.Text(c, i18n.T(s.Language, sp.HintZH, sp.HintEN)).FontSize(11).TextColor(t.Mute)
							})
							if components.ToggleSwitchLabeled(c, "sp-en-"+string(sp.ID), "启用 "+sp.Name, &enabled, t, s.ReducedMotion) {
								if s.SearchEnabledDrafts == nil {
									s.SearchEnabledDrafts = make(map[ai.SearchProviderID]bool)
								}
								s.SearchEnabledDrafts[sp.ID] = enabled
							}
						})
						if !sp.Shared && enabled {
							rev := s.SearchKeyRevealed[sp.ID]
							if components.APIKeyField(c, "sp-key-"+string(sp.ID), "", &val, &rev, "填写 "+sp.Name+" API Key", t) {
								s.SearchKeyDrafts[sp.ID] = val
							}
							s.SearchKeyRevealed[sp.ID] = rev
						}
					})
				}
			})
		})

		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), i18n.T(s.Language, "保存", "Save"), false, false, func() {
			s.SaveSearchConfig()
		}, t)
	})
}

// 9. Unified AI Research Memory Sheet (600×540, single continuous document, 2,000-char limit + Clear Memory button)
func renderMemorySheet(c *ui.Context, s *app.State, t theme.Tokens) {
	charCount := len([]rune(s.MemoryDraft))
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "投研记忆", "Research Memory"), "", t)

		ui.Column(c).FillWidth().Padding(16, 24, 16, 24).Gap(10).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T(s.Language, "记忆摘要（上限 2,000 字）", "Memory Summary (max 2,000 chars)")).FontSize(11.5).TextColor(t.Mute)
				upd := ""
				if s.MemoryUpdatedAt != "" {
					upd = " · " + i18n.T(s.Language, "更新于 ", "Updated ") + s.MemoryUpdatedAt
				}
				cntCol := t.Ink2
				if charCount >= 1900 {
					cntCol = t.Warn
				}
				ui.Textf(c, "%d / 2,000%s", charCount, upd).FontSize(11.5).FontWeight(500).FontFeatures("tnum").TextColor(cntCol)
			})

			ui.Box(c).FillWidth().Height(330).Padding(12).Radius(10).Background(t.Surface2).BorderWidth(1).BorderColor(t.Hair).Children(func() {
				ta := ui.TextAreaBase(c.Key("mem-textarea"), &s.MemoryDraft).Fill().FontSize(13).TextColor(t.Ink).Cursor(ui.CursorText).
					Placeholder(i18n.T(s.Language, "记录你的长期投资偏好、流动性约束、行业关注点与回撤容忍底线…", "Describe your investment style, liquidity needs, and constraints...")).
					Label("投研记忆")
				if ta.Changed() {
					if r := []rune(s.MemoryDraft); len(r) > 2000 {
						s.MemoryDraft = string(r[:2000])
					}
				}
			})
		})

		sheetFooterWithLeft(
			c, s,
			i18n.T(s.Language, "清空记忆", "Clear Memory"),
			func() {
				s.MemoryDraft = ""
				s.SaveMemory()
			},
			i18n.T(s.Language, "取消", "Cancel"),
			i18n.T(s.Language, "保存", "Save"),
			false, false,
			func() { s.SaveMemory() },
			t,
		)
	})
}

// 10. Custom AI Persona Sheet (300-char limit + Clear button)
func renderPersonaSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	charCount := len([]rune(s.PersonaDraft))
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "自定义投研偏好", "Custom Research Preferences"), "", t)

		ui.Column(c).FillWidth().Padding(16, 24, 16, 24).Gap(10).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, i18n.T(s.Language, "补充偏好（上限 300 字）", "Preferences (max 300 chars)")).FontSize(11.5).TextColor(t.Mute)
				ui.Textf(c, "%d / 300", charCount).FontSize(11.5).FontFeatures("tnum").TextColor(t.Mute)
			})
			ui.Box(c).FillWidth().Height(150).Padding(12).Radius(10).Background(t.Surface2).BorderWidth(1).BorderColor(t.Hair).Children(func() {
				ta := ui.TextAreaBase(c.Key("persona-textarea"), &s.PersonaDraft).Fill().FontSize(13).TextColor(t.Ink).Cursor(ui.CursorText).
					Placeholder(i18n.T(s.Language, "例如：优先从现金流与估值安全边际出发，结论尽量精简并给出可量化门槛。", "e.g. Focus on valuation safety margins and concise actionable metrics.")).
					Label("自定义投研偏好")
				if ta.Changed() {
					if r := []rune(s.PersonaDraft); len(r) > 300 {
						s.PersonaDraft = string(r[:300])
					}
				}
			})
		})

		sheetFooterWithLeft(
			c, s,
			i18n.T(s.Language, "清空", "Clear"),
			func() {
				s.PersonaDraft = ""
				s.SavePersona()
			},
			i18n.T(s.Language, "取消", "Cancel"),
			i18n.T(s.Language, "保存", "Save"),
			false, false,
			func() { s.SavePersona() },
			t,
		)
	})
}

// 11. Enable Local Read-Only MCP Confirmation Sheet
func renderMCPConfirmSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "允许 MCP 读取资产数据？", "Allow MCP Read-Only Access?"), "", t)

		ui.Column(c).FillWidth().Padding(18, 24, 18, 24).Gap(8).Children(func() {
			ui.Text(c, i18n.T(s.Language, "授权后，本机 AI 客户端可只读查看持仓与收益数据（不含 API Key 与对话记录），随时可在设置中撤销。", "Once authorized, local AI clients can read holdings and performance (excludes API keys & chats). Revocable anytime in Settings.")).
				FontSize(13).TextColor(t.Ink2)
		})

		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), i18n.T(s.Language, "允许只读访问", "Allow Read-Only"), false, false, func() {
			s.ConfirmEnableMCP()
		}, t)
	})
}

// 12. Disable AI Memory Confirmation Sheet
func renderDisableMemorySheet(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "关闭投研记忆？", "Disable Research Memory?"), "", t)

		ui.Column(c).FillWidth().Padding(18, 24, 18, 24).Children(func() {
			ui.Text(c, i18n.T(s.Language, "关闭后将清空已保存的投研记忆并停止自动记录，不影响持仓与历史对话。", "Disabling clears saved memory and stops auto-updates without affecting holdings or chats.")).
				FontSize(13).TextColor(t.Ink2)
		})

		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), i18n.T(s.Language, "关闭并清空", "Disable & Clear"), true, false, func() {
			s.ConfirmDisableMemory(true)
		}, t)
	})
}

// 13. Demo Mode Write Intercept Sheet
func renderDemoInterceptSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "当前处于演示模式", "Currently in Demo Mode"), "", t)

		ui.Column(c).FillWidth().Padding(18, 24, 18, 24).Children(func() {
			ui.Column(c).FillWidth().Padding(14).Radius(10).Background(t.Surface2).Gap(6).Children(func() {
				ui.Text(c, i18n.T(s.Language, "记录真实持仓或修改配置前，请先退出演示模式。", "Exit Demo Mode to record real holdings or save changes.")).
					FontSize(13).TextColor(t.Ink2)
				ui.Text(c, i18n.T(s.Language, "后续可随时在「设置 → 数据管理」重新开启。", "You can re-enable Demo Mode anytime in Settings → Data.")).
					FontSize(12).TextColor(t.Mute)
			})
		})

		sheetFooter(c, s, i18n.T(s.Language, "继续浏览", "Keep Browsing"), i18n.T(s.Language, "关闭演示并开始记录", "Exit Demo & Start"), false, false, func() {
			s.ExitDemoMode()
		}, t)
	})
}

// 14. Backup Import Confirmation Sheet
func renderImportConfirmSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	sum := s.PendingImportSummary
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "确认恢复备份数据？", "Restore Backup?"), "", t)

		ui.Column(c).FillWidth().Padding(18, 24, 18, 24).Gap(10).Children(func() {
			ui.Column(c).FillWidth().Padding(12, 14).Radius(10).Background(t.Surface2).Gap(6).Children(func() {
				row := func(k, v string) {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, k).FontSize(12.5).TextColor(t.Mute)
						ui.Text(c, v).FontSize(12.5).FontWeight(600).FontFeatures("tnum").TextColor(t.Ink)
					})
				}
				row(i18n.T(s.Language, "包含持仓与余额", "Holdings"), fmt.Sprintf("%d 项", sum.HoldingCount))
				row(i18n.T(s.Language, "组合历史与行情快照", "Snapshots"), fmt.Sprintf("%d 天 / %d 条", sum.PortfolioSnapshotCount, sum.AssetPriceSnapshotCount))
				riskStr := i18n.T(s.Language, "未包含", "None")
				if sum.RiskProfileIncluded {
					riskStr = i18n.T(s.Language, "1 份", "1 profile")
				}
				row(i18n.T(s.Language, "风险偏好配置", "Risk Profile"), riskStr)
			})
			ui.Row(c).FillWidth().Padding(10, 12).Radius(10).Background(t.WarnWash).Gap(8).AlignItems(ui.Center).Children(func() {
				components.VectorIcon(c, components.IconWarn, 14, 2.0, t.Warn)
				ui.Text(c, i18n.T(s.Language, "恢复后将覆盖当前账本并退出演示模式，不影响 API Key 与 AI 对话。", "Restoring replaces current holdings and exits Demo Mode; API keys and AI chats stay intact.")).
					FontSize(12).TextColor(t.Warn).Grow(1)
			})
		})

		sheetFooter(c, s, i18n.T(s.Language, "取消", "Cancel"), i18n.T(s.Language, "确认导入", "Confirm Import"), false, false, func() {
			s.ConfirmImportBackup()
		}, t)
	})
}

// 15. Unsaved Risk Profile Leave Guard Sheet
func renderUnsavedRiskSheet(c *ui.Context, s *app.State, t theme.Tokens) {
	ui.Column(c).FillWidth().Children(func() {
		sheetHeader(c, i18n.T(s.Language, "有未保存的风险偏好修改", "Unsaved Risk Profile Changes"), "", t)

		ui.Column(c).FillWidth().Padding(18, 24, 18, 24).Children(func() {
			ui.Text(c, i18n.T(s.Language, "离开前是否保存刚才调整的风险偏好？", "Save your risk profile changes before leaving?")).
				FontSize(13).TextColor(t.Ink2)
		})

		sheetFooterWithLeft(
			c, s,
			i18n.T(s.Language, "放弃修改", "Discard"),
			func() {
				s.DiscardRiskDraft()
				s.ActiveSheet = app.SheetNone
				s.SwitchMainTab(s.PendingTabAfterSave, true)
			},
			i18n.T(s.Language, "继续编辑", "Keep Editing"),
			i18n.T(s.Language, "保存并离开", "Save & Leave"),
			false, false,
			func() {
				s.SaveRiskDraft()
				if s.ActiveSheet == app.SheetUnsavedRisk {
					s.ActiveSheet = app.SheetNone
					s.SwitchMainTab(s.PendingTabAfterSave, true)
				}
			},
			t,
		)
	})
}
