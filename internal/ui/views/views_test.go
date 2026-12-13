package views_test

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/S4kur4/Portfolix/internal/ai"
	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/market"
	"github.com/S4kur4/Portfolix/internal/storage"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/views"
	"github.com/egoist/mygo/ui"
	"github.com/shopspring/decimal"
)

func saveSnap(t *testing.T, tt *ui.Tester, dir, name string) {
	t.Helper()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir snap dir: %v", err)
	}
	img := tt.Image()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("create snap %s: %v", name, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode snap %s: %v", name, err)
	}
}

func TestMainWindowAllPagesAndResponsiveSizes(t *testing.T) {
	snapDir := os.Getenv("PORTFOLIX_SNAP_DIR")
	st := app.NewState(nil, false)
	st.ReducedMotion = true

	tt := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, st)
	}, 1120, 760)
	tt.Frame()
	if !tt.HasText("组合总值") {
		t.Fatalf("missing Overview hero label")
	}
	saveSnap(t, tt, snapDir, "01-overview-amethyst-dark-1120x760.png")

	// Responsive sizes on Overview: narrow (920×680) and wide (1320×820)
	tt.SetSize(920, 680)
	tt.Frame()
	saveSnap(t, tt, snapDir, "01b-overview-narrow-920x680.png")

	tt.SetSize(1320, 820)
	tt.Frame()
	saveSnap(t, tt, snapDir, "01c-overview-wide-1320x820.png")

	// Back to golden 1120×760 for remaining pages
	tt.SetSize(1120, 760)

	// Switch to Holdings (Positions)
	st.SwitchMainTab(app.TabPositions, true)
	tt.Frame()
	saveSnap(t, tt, snapDir, "02-positions-list-1120x760.png")

	st.PosSub = "activity"
	tt.Frame()
	saveSnap(t, tt, snapDir, "02b-positions-activity-1120x760.png")
	st.PosSub = "list"

	// Switch to AI Insights (active conversation)
	st.SwitchMainTab(app.TabAI, true)
	tt.Frame()
	saveSnap(t, tt, snapDir, "03-ai-insights-thread-1120x760.png")

	// Switch to Risk Profile
	st.SwitchMainTab(app.TabRisk, true)
	tt.Frame()
	saveSnap(t, tt, snapDir, "04-risk-profile-1120x760.png")

	// Test Unsaved Risk Profile Leave Guard
	st.RiskDirty = true
	st.SwitchMainTab(app.TabOverview, false)
	if st.ActiveSheet != app.SheetUnsavedRisk {
		t.Fatalf("expected SheetUnsavedRisk guard when leaving dirty risk profile, got %q", st.ActiveSheet)
	}
	tt.Frame()
	saveSnap(t, tt, snapDir, "04b-sheet-unsaved-risk.png")
	st.ActiveSheet = app.SheetNone
	st.DiscardRiskDraft()

	// Theme check: A24 Light & Mercury Dark on Overview
	st.SwitchMainTab(app.TabOverview, true)
	st.Palette = theme.PaletteA24
	st.Appearance = domain.AppearanceLight
	tt.Frame()
	saveSnap(t, tt, snapDir, "05-overview-a24-light-1120x760.png")

	st.Palette = theme.PaletteMercury
	st.Appearance = domain.AppearanceDark
	tt.Frame()
	saveSnap(t, tt, snapDir, "06-overview-mercury-dark-1120x760.png")
}

func TestSettingsWindowViews(t *testing.T) {
	snapDir := os.Getenv("PORTFOLIX_SNAP_DIR")
	st := app.NewState(nil, false)
	st.ReducedMotion = true

	// Standalone 820×600 Settings Window across all 6 panes
	ttSet := ui.NewTester(func(c *ui.Context) {
		views.SettingsWindowView(c, st)
	}, 820, 600)

	panes := []app.SettingsPane{
		app.SettingsDisplay, app.SettingsQuotes, app.SettingsAI,
		app.SettingsMCP, app.SettingsData, app.SettingsAbout,
	}
	for _, p := range panes {
		st.SettingsPane = p
		ttSet.Frame()
		if p == app.SettingsDisplay {
			saveSnap(t, ttSet, snapDir, "07-settings-display-820x600.png")
		}
		if p == app.SettingsMCP {
			saveSnap(t, ttSet, snapDir, "07b-settings-mcp-820x600.png")
		}
	}
}

func TestAll15ModalSheetsAndRealSQLiteCRUD(t *testing.T) {
	snapDir := os.Getenv("PORTFOLIX_SNAP_DIR")
	dbPath := filepath.Join(t.TempDir(), "test-ui.sqlite3")
	repo, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer repo.Close()

	st := app.NewState(repo, false)
	st.ReducedMotion = true

	// Fresh DB starts in Demo Mode; attempting write shows non-intrusive bottom-center Demo Toast (P1-E).
	if !st.DemoMode {
		t.Fatalf("expected fresh empty DB to start in DemoMode")
	}
	st.OpenSheet(app.SheetEditor)
	if st.ActiveSheet != app.SheetNone || st.DemoToastMsg == "" {
		t.Fatalf("expected non-intrusive DemoToast in demo mode, got sheet=%q toast=%q", st.ActiveSheet, st.DemoToastMsg)
	}

	// Exit Demo Mode into real SQLite ledger
	st.ExitDemoMode()
	if st.DemoMode {
		t.Fatalf("expected DemoMode=false after ExitDemoMode")
	}

	// Add a real holding via SheetEditor
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryUSStock
	st.EditorName = "Apple"
	st.EditorSymbol = "AAPL"
	st.EditorQty = "10"
	st.EditorCost = "2000"
	if !st.SubmitEditor() {
		t.Fatalf("SubmitEditor failed: %s", st.EditorError)
	}
	if len(st.Positions) != 1 || st.Positions[0].Symbol != "AAPL" {
		t.Fatalf("expected 1 persisted AAPL position, got %+v", st.Positions)
	}

	// Add a real cash position so SheetCashOut can render too
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryCash
	st.EditorName = "人民币现金"
	st.EditorSymbol = "CNY"
	st.EditorQty = "50000"
	st.EditorCost = "50000"
	if !st.SubmitEditor() {
		t.Fatalf("SubmitEditor cash failed: %s", st.EditorError)
	}

	// Render every one of the 15 sheets cleanly without panics
	tt := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, st)
	}, 1120, 760)

	allSheets := []app.SheetID{
		app.SheetEditor, app.SheetTrade, app.SheetReconcile,
		app.SheetOpeningBalance, app.SheetCashOut, app.SheetDetail,
		app.SheetLLM, app.SheetSearch, app.SheetMemory, app.SheetPersona,
		app.SheetMCPConfirm, app.SheetDisableMemory, app.SheetDemoIntercept,
		app.SheetImportConfirm, app.SheetUnsavedRisk,
	}
	for _, sh := range allSheets {
		if sh == app.SheetCashOut {
			for _, p := range st.Positions {
				if p.Category == domain.CategoryCash {
					st.SelectedPosID = p.ID
				}
			}
		} else {
			for _, p := range st.Positions {
				if p.Category != domain.CategoryCash {
					st.SelectedPosID = p.ID
				}
			}
		}
		if sh == app.SheetDetail {
			acts := st.ActivityItems()
			if len(acts) > 0 {
				st.DetailItem = acts[0]
			}
		}
		if sh == app.SheetImportConfirm {
			st.PendingImportSummary = storage.BackupSummary{
				SchemaVersion:          7,
				HoldingCount:           2,
				PortfolioSnapshotCount: 5,
			}
		}
		st.ActiveSheet = sh
		tt.Frame()
		if sh == app.SheetMemory {
			saveSnap(t, tt, snapDir, "09-sheet-memory-600x540.png")
		}
	}

	// Test partial sell persists to SQLite
	for _, p := range st.Positions {
		if p.Symbol == "AAPL" {
			st.SelectedPosID = p.ID
		}
	}
	st.OpenSheet(app.SheetTrade)
	st.TradeQty = "4"
	st.TradePrice = "230"
	st.TradeFees = "1"
	if !st.SubmitSell() {
		t.Fatalf("SubmitSell failed: %s", st.TradeError)
	}
	st.ReloadLedger(time.Now())
	for _, p := range st.Positions {
		if p.Symbol == "AAPL" && p.Quantity.String() != "6" {
			t.Fatalf("expected remaining AAPL qty=6, got %s", p.Quantity.String())
		}
	}
}

func TestRound2DesignRefinements(t *testing.T) {
	// R1-3: Compact thousands separator >= 1000K
	got := domain.FormatCNY(decimal.RequireFromString("1031133.99"), domain.CurrencyCNY, false, 0, true)
	if got != "¥1,031.1K" {
		t.Fatalf("expected ¥1,031.1K, got %q", got)
	}

	// P1-A: Verify semantic cursors across Overview controls & charts
	st := app.NewState(nil, false)
	st.ReducedMotion = true
	tt := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, st)
	}, 1120, 760)
	tt.Frame()

	// HeroChart curve canvas (right half of Row 1) -> CursorCrosshair
	tt.Move(760, 180)
	tt.Frame()
	if tt.Cursor() != ui.CursorCrosshair {
		t.Fatalf("expected CursorCrosshair over HeroChart, got %v", tt.Cursor())
	}

	// Treemap (bottom-right Row 3) -> CursorPointer + click jumps to Holdings (改造 4)
	tt.Move(920, 620)
	tt.Frame()
	if tt.Cursor() != ui.CursorPointer {
		t.Fatalf("expected CursorPointer over Treemap, got %v", tt.Cursor())
	}
	tt.ClickAt(920, 620)
	tt.Frame()
	if st.ActiveTab != app.TabPositions || st.SelectedPosID == "" {
		t.Fatalf("expected clicking Treemap in today mode to jump to Holdings with selected asset, got tab=%v sel=%q", st.ActiveTab, st.SelectedPosID)
	}
	// Verify dist mode click filters by category
	st.ActiveTab = app.TabOverview
	st.CloudMode = "dist"
	st.PosFilter = "all"
	tt.Frame()
	tt.Move(820, 620)
	tt.Frame()
	tt.ClickAt(820, 620)
	tt.Frame()
	if st.ActiveTab != app.TabPositions || st.PosFilter == "all" {
		t.Fatalf("expected clicking Treemap in dist mode to filter Holdings by category, got tab=%v filter=%q", st.ActiveTab, st.PosFilter)
	}
	st.ActiveTab = app.TabOverview
	st.CloudMode = "today"
	st.PosFilter = "all"

	// 改造 5: RefreshAllQuotes in Demo Mode triggers DemoToast (not generic ToastMessage)
	st.DemoToastMsg = ""
	st.ToastMessage = ""
	st.RefreshAllQuotes()
	if st.DemoToastMsg == "" || st.ToastMessage != "" {
		t.Fatalf("expected DemoToastMsg on Demo refresh, got demo=%q toast=%q", st.DemoToastMsg, st.ToastMessage)
	}

	// 改造 2: Tall 1320×880 window expands Risk Guardrails to all 6 items & Top Holdings beyond 5 items
	ttTall := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, st)
	}, 1320, 880)
	ttTall.Frame()
	if !ttTall.HasText("阶段性最大回撤") || !ttTall.HasText("加密资产上限") {
		t.Fatalf("expected tall window (1320×880) to reveal all 6 risk guardrails")
	}

	// §10.9 S-3: Restrained Modal Sheet Validation (pinned top banner + per-field error map, zero bottom text clutter)
	dir := t.TempDir()
	repo, err := storage.Open(filepath.Join(dir, "r4.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer repo.Close()
	stReal := app.NewState(repo, false)
	stReal.ToggleDemoMode(false)
	stReal.OpenSheet(app.SheetEditor)
	stReal.EditorName = ""
	stReal.EditorSymbol = "bad sym!"
	stReal.EditorQty = "abc"
	stReal.EditorCost = "-10"
	if stReal.SubmitEditor() {
		t.Fatalf("expected invalid editor submission to fail")
	}
	if len(stReal.SheetFieldErrors) != 4 {
		t.Fatalf("expected 4 field errors, got %d (%+v)", len(stReal.SheetFieldErrors), stReal.SheetFieldErrors)
	}
	ttSheet := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, stReal)
	}, 1120, 760)
	ttSheet.Frame()
	if !ttSheet.HasText("有 4 项输入有误") {
		t.Fatalf("expected pinned multi-error banner '有 4 项输入有误'")
	}
	// Live fix of one field immediately clears its error
	stReal.EditorName = "Apple"
	stReal.ValidateSheetField("ed-name")
	if stReal.SheetFieldErrors["ed-name"] != "" || len(stReal.SheetFieldErrors) != 3 {
		t.Fatalf("expected live validation to clear ed-name error, remaining=%+v", stReal.SheetFieldErrors)
	}

	// Regression: switching tabs in empty state must have ZERO vertical layout shift on first mouse move
	stEmpty := app.NewState(repo, false)
	stEmpty.ToggleDemoMode(false)
	stEmpty.ReducedMotion = true
	ttEmpty := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, stEmpty)
	}, 1120, 760)
	ttEmpty.Frame()

	// Switch Overview -> Positions and verify "持有中" does not jump vertically after first mouse move
	stEmpty.SwitchMainTab(app.TabPositions, true)
	ttEmpty.Frame()
	rPos1, ok1 := ttEmpty.Find("持有中")
	ttEmpty.Move(300, 300)
	ttEmpty.Frame()
	rPos2, ok2 := ttEmpty.Find("持有中")
	if !ok1 || !ok2 || rPos1.Y != rPos2.Y {
		t.Fatalf("Positions sub-tab jumped on first mouse move: frame1=%+v frame2=%+v", rPos1, rPos2)
	}

	// Switch Positions -> Overview (empty state) and verify "收益与回撤" / "盈亏日历" do not jump vertically
	stEmpty.SwitchMainTab(app.TabOverview, true)
	ttEmpty.Frame()
	rOv1, ok3 := ttEmpty.Find("1月")
	rCal1, ok4 := ttEmpty.Find("柱状图")
	ttEmpty.Move(300, 300)
	ttEmpty.Frame()
	rOv2, ok5 := ttEmpty.Find("1月")
	rCal2, ok6 := ttEmpty.Find("柱状图")
	if !ok3 || !ok4 || !ok5 || !ok6 || rOv1.Y != rOv2.Y || rCal1.Y != rCal2.Y {
		t.Fatalf("Overview tabs jumped on first mouse move: range=%v->%v cal=%v->%v", rOv1.Y, rOv2.Y, rCal1.Y, rCal2.Y)
	}
}

func TestEndToEndLedgerLifecycle(t *testing.T) {
	dir := t.TempDir()
	repo, err := storage.Open(filepath.Join(dir, "e2e.sqlite3"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer repo.Close()

	st := app.NewState(repo, false)
	st.ToggleDemoMode(false)

	// 1. Add US stock with repeating-decimal cost (2000/3) -> zero "-0.00%" / "-¥0" dust!
	st.OpenSheet(app.SheetEditor)
	// Regression: clicking candidate #0 when 4 EditorCandidates exist must NOT panic on remaining loop iterations!
	st.EditorCandidates = []market.AssetCandidate{
		{Name: "贵州茅台", Symbol: "600519", Category: domain.CategoryCNStock},
		{Name: "招商银行", Symbol: "600036", Category: domain.CategoryCNStock},
		{Name: "平安银行", Symbol: "000001", Category: domain.CategoryCNStock},
		{Name: "宁德时代", Symbol: "300750", Category: domain.CategoryCNStock},
	}
	ttCand := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, st)
	}, 1120, 760)
	ttCand.Frame()
	if err := ttCand.Click("贵州茅台"); err != nil {
		t.Fatalf("clicking candidate 0 failed: %v", err)
	}
	ttCand.Frame()
	if st.EditorSymbol != "600519" || st.EditorCandidates != nil {
		t.Fatalf("expected candidate click to fill 600519 and clear candidates, got sym=%q len=%d", st.EditorSymbol, len(st.EditorCandidates))
	}

	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryUSStock
	st.EditorName = "Apple"
	st.EditorSymbol = "AAPL"
	st.EditorQty = "3"
	st.EditorCost = "2000"
	st.EditorFees = "1.5"
	if !st.SubmitEditor() {
		t.Fatalf("SubmitEditor AAPL failed: %v", st.SheetFieldErrors)
	}
	if len(st.Positions) != 1 {
		t.Fatalf("expected 1 position, got %d", len(st.Positions))
	}
	// Verify no negative-zero formatting on newly added holding
	tt := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, st)
	}, 1120, 760)
	tt.Frame()
	if tt.HasText("-0.00%") || tt.HasText("-¥0") {
		t.Fatalf("expected zero negative-zero artifacts on freshly added holding")
	}
	// Single-day holding MUST render flat baseline dot-matrix chart (NOT blank empty-state message)
	if tt.HasText("暂无收益与回撤数据") {
		t.Fatalf("expected single-day holding to render flat baseline chart instead of empty message")
	}

	// Verify Cost Mode toggle ("总成本" <-> "成本价") converts EditorCost accurately and losslessly via UI click
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryHKStock
	st.EditorName = "腾讯控股"
	st.EditorSymbol = "00700.HK"
	st.EditorQty = "3"
	st.EditorCost = "100"
	st.EditorCostMode = 0
	ttCost := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, st)
	}, 1120, 760)
	ttCost.Frame()
	if err := ttCost.Click("成本价"); err != nil {
		t.Fatalf("expected to click 成本价 mode pill: %v", err)
	}
	if st.EditorCostMode != 1 || st.EditorCost != "33.3333" {
		t.Fatalf("expected 100/3 -> 33.3333 in unit cost mode, got mode=%d cost=%q", st.EditorCostMode, st.EditorCost)
	}
	if err := ttCost.Click("总成本"); err != nil {
		t.Fatalf("expected to click 总成本 mode pill: %v", err)
	}
	if st.EditorCostMode != 0 || st.EditorCost != "100" {
		t.Fatalf("expected lossless round-trip back to 100, got mode=%d cost=%q", st.EditorCostMode, st.EditorCost)
	}
	// User manually edits unit cost -> toggling to Total Cost recomputes Qty * UnitCost
	st.SwitchEditorCostMode(0, 1)
	st.EditorCost = "200"
	st.InvalidateEditorCostCache()
	st.SwitchEditorCostMode(1, 0)
	if st.EditorCost != "600" {
		t.Fatalf("expected 3 * 200 = 600 after editing unit cost, got %q", st.EditorCost)
	}
	st.ActiveSheet = app.SheetNone

	// Simulate fetched live price ($700) then add to existing holding (增持: +7 @ $200) ->
	// LatestPrice MUST be preserved, identity MUST stay locked, and qty/cost accumulate cleanly!
	aapl := st.Positions[0]
	aapl.LatestPrice = decimal.NewFromInt(700)
	aapl.Source = "东方财富"
	_ = repo.UpsertPosition(aapl, time.Now())
	st.ReloadLedger(time.Now())

	st.OpenAddToHoldingSheet(st.Positions[0])
	ttEdit := ui.NewTester(func(c *ui.Context) {
		views.MainWindowView(c, st)
	}, 1120, 760)
	ttEdit.Frame()
	if !ttEdit.HasText("增持股数") || !ttEdit.HasText("增持单价") {
		t.Fatalf("expected existing-holding add sheet to switch to 增持股数 / 增持单价 (R6-N4)")
	}
	if ttEdit.HasText("资产名称") || ttEdit.HasText("手动估值") || ttEdit.HasText("成本录入方式") {
		t.Fatalf("expected existing-holding add sheet to hide editable name, cost mode toggle, and manual valuation")
	}
	// Even if mutated programmatically, SubmitEditor must enforce existing identity immutability
	st.EditorCat = domain.CategoryCNStock
	st.EditorName = "篡改名称"
	st.EditorSymbol = "600519"
	st.EditorQty = "7"
	st.EditorCost = "200"
	st.EditorFees = "0"
	if !st.SubmitEditor() {
		t.Fatalf("Add-to AAPL failed: %v", st.SheetFieldErrors)
	}
	if !st.Positions[0].LatestPrice.Equal(decimal.NewFromInt(700)) {
		t.Fatalf("expected add-to holding to preserve LatestPrice=700, got %s", st.Positions[0].LatestPrice.String())
	}
	if st.Positions[0].Name != "Apple" || st.Positions[0].Symbol != "AAPL" || st.Positions[0].Category != domain.CategoryUSStock {
		t.Fatalf("expected add-to holding to keep identity locked (Apple/AAPL/usStock), got %s/%s/%s", st.Positions[0].Name, st.Positions[0].Symbol, st.Positions[0].Category)
	}
	if !st.Positions[0].Quantity.Equal(decimal.NewFromInt(10)) {
		t.Fatalf("expected accumulated AAPL qty=10 (3+7), got %s", st.Positions[0].Quantity.String())
	}

	// 2. Add USD Cash with mutex ② (currency segmented + single 存入金额 field; no name/symbol/fees needed)
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryCash
	st.EditorCurrency = domain.CurrencyUSD
	st.EditorQty = "1000"
	st.EditorCost = ""
	if !st.SubmitEditor() {
		t.Fatalf("SubmitEditor USD cash failed: %v", st.SheetFieldErrors)
	}
	var usdCashID string
	for _, p := range st.Positions {
		if p.Category == domain.CategoryCash {
			usdCashID = p.ID
			if p.QuoteCurrency != domain.CurrencyUSD {
				t.Fatalf("expected USD cash currency=USD, got %s", p.QuoteCurrency)
			}
		}
	}
	if usdCashID == "" {
		t.Fatalf("expected USD cash position to be created")
	}

	// 3. Partial Sell AAPL (4 @ $240, fee $2 -> proceeds $958) crediting same-currency USD cash
	st.SelectedPosID = aapl.ID
	st.OpenSheet(app.SheetTrade)
	st.TradeQty = "4"
	st.TradePrice = "240"
	st.TradeFees = "2"
	st.SyncTradeNetFromInputs()
	if st.TradeNetProceeds != "958" {
		t.Fatalf("expected SyncTradeNetFromInputs=958, got %q", st.TradeNetProceeds)
	}
	st.TradeDepositID = usdCashID
	if !st.SubmitSell() {
		t.Fatalf("SubmitSell failed: %v", st.SheetFieldErrors)
	}
	var remAAPL, newCash decimal.Decimal
	for _, p := range st.Positions {
		if p.ID == aapl.ID {
			remAAPL = p.Quantity
		}
		if p.ID == usdCashID {
			newCash = p.Quantity
		}
	}
	if !remAAPL.Equal(decimal.NewFromInt(6)) {
		t.Fatalf("expected remaining AAPL=6, got %s", remAAPL.String())
	}
	if !newCash.Equal(decimal.NewFromInt(1958)) {
		t.Fatalf("expected USD cash credited to 1958 (1000+958), got %s", newCash.String())
	}

	// 4. Undo the Sell trade via UndoActivityItem -> AAPL must restore from 6 back to 10!
	acts := st.ActivityItems()
	var sellItem *app.ActivityItem
	for i := range acts {
		if acts[i].DetailType == "trade" && acts[i].TypeLabel == "卖出" {
			sellItem = &acts[i]
			break
		}
	}
	if sellItem == nil {
		t.Fatalf("expected Sell activity record")
	}
	st.DetailItem = *sellItem
	st.UndoActivityItem()
	for _, p := range st.Positions {
		if p.ID == aapl.ID && !p.Quantity.Equal(decimal.NewFromInt(10)) {
			t.Fatalf("expected Undo Sell to restore AAPL quantity to 10, got %s", p.Quantity.String())
		}
	}

	// 5. Reconcile AAPL (10 -> 12 shares, keeping cost 3401.5) -> AverageCost must recalculate, then Undo restores 10!
	st.SelectedPosID = aapl.ID
	st.OpenSheet(app.SheetReconcile)
	st.ReconActualQty = "12"
	st.ReconCostKnown = true
	st.ReconCostMode = 0
	st.ReconCost = "2000"
	st.ReconReasonIdx = 1
	if !st.SubmitReconcile() {
		t.Fatalf("SubmitReconcile failed: %v", st.SheetFieldErrors)
	}
	for _, p := range st.Positions {
		if p.ID == aapl.ID {
			if !p.Quantity.Equal(decimal.NewFromInt(12)) {
				t.Fatalf("expected reconciled AAPL=12, got %s", p.Quantity.String())
			}
			expAvg := decimal.NewFromInt(2000).Div(decimal.NewFromInt(12))
			if !p.AverageCost.Round(4).Equal(expAvg.Round(4)) {
				t.Fatalf("expected recalculated AverageCost=%s, got %s", expAvg.Round(4), p.AverageCost.Round(4))
			}
		}
	}
	acts = st.ActivityItems()
	for _, act := range acts {
		if act.DetailType == "reconcile" {
			st.DetailItem = act
			st.UndoActivityItem()
			break
		}
	}
	for _, p := range st.Positions {
		if p.ID == aapl.ID && !p.Quantity.Equal(decimal.NewFromInt(10)) {
			t.Fatalf("expected Undo Reconcile to restore AAPL=10, got %s", p.Quantity.String())
		}
	}
}

func TestRound5PositionsToolbarAndFiveWriteSheets(t *testing.T) {
	dir := t.TempDir()
	repo, err := storage.Open(filepath.Join(dir, "r5.sqlite"))
	if err != nil {
		t.Fatalf("storage.Open failed: %v", err)
	}
	defer repo.Close()

	st := app.NewState(repo, false)
	st.ReducedMotion = true
	st.ExitDemoMode()

	// Seed 1 US stock (AAPL, USD), 1 USD Cash ($5000), 1 CNY Cash (¥10000)
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryCash
	st.EditorCurrency = domain.CurrencyCNY
	st.EditorQty = "10000"
	if !st.SubmitEditor() {
		t.Fatalf("seed CNY cash failed: %v", st.SheetFieldErrors)
	}
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryCash
	st.EditorCurrency = domain.CurrencyUSD
	st.EditorQty = "5000"
	if !st.SubmitEditor() {
		t.Fatalf("seed USD cash failed: %v", st.SheetFieldErrors)
	}
	var usdCashID, cnyCashID string
	for _, p := range st.Positions {
		if p.Category == domain.CategoryCash && p.QuoteCurrency == domain.CurrencyUSD {
			usdCashID = p.ID
		}
		if p.Category == domain.CategoryCash && p.QuoteCurrency == domain.CurrencyCNY {
			cnyCashID = p.ID
		}
	}

	// Test Editor Mutex ③: Market candidate locks category+currency, "改为手动填写" unlocks, zero "手动估值" switch
	st.OpenSheet(app.SheetEditor)
	st.ApplyEditorCandidate(market.AssetCandidate{Name: "Apple", Symbol: "AAPL", Category: domain.CategoryUSStock})
	if !st.EditorAutoLocked || st.EditorCat != domain.CategoryUSStock || st.EditorCurrency != domain.CurrencyUSD {
		t.Fatalf("expected candidate apply to lock category+currency, got locked=%v cat=%s cur=%s", st.EditorAutoLocked, st.EditorCat, st.EditorCurrency)
	}
	ttEd := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttEd.Frame()
	if ttEd.HasText("手动估值") {
		t.Fatalf("SheetEditor must NOT contain 手动估值 switch")
	}
	// Verify DateTimePicker opens cleanly inside SheetEditor DialogBase on trigger click
	if err := ttEd.Click(st.EditorTime); err != nil {
		t.Fatalf("failed clicking DateTimePicker inside SheetEditor: %v", err)
	}
	ttEd.Frame()
	if !st.EditorTimePicker.Open || !ttEd.HasText("此刻") || !ttEd.HasText("确定") {
		t.Fatalf("expected DateTimePicker popover to open inside SheetEditor (open=%v)", st.EditorTimePicker.Open)
	}
	if err := ttEd.Click("确定"); err != nil {
		t.Fatalf("failed closing DateTimePicker popover inside SheetEditor: %v", err)
	}
	ttEd.Frame()
	if st.EditorTimePicker.Open {
		t.Fatalf("expected DateTimePicker popover to close on 确定")
	}
	if !ttEd.HasText("改为手动填写") {
		t.Fatalf("expected 改为手动填写 unlock button when EditorAutoLocked=true")
	}
	if err := ttEd.Click("改为手动填写"); err != nil {
		t.Fatalf("failed clicking 改为手动填写: %v", err)
	}
	ttEd.Frame()
	if st.EditorAutoLocked {
		t.Fatalf("expected 改为手动填写 to unlock EditorAutoLocked")
	}

	// Test same-currency funding cash deduction when adding AAPL (10 @ $100 + $5 fee = $1005 from USD cash)
	st.EditorQty = "10"
	st.EditorCostMode = 1
	st.EditorCost = "100"
	st.EditorFees = "5"
	st.EditorFundingID = usdCashID
	if !st.SubmitEditor() {
		t.Fatalf("add AAPL funded by USD cash failed: %v", st.SheetFieldErrors)
	}
	var aaplID string
	for _, p := range st.Positions {
		if p.Symbol == "AAPL" {
			aaplID = p.ID
			if !p.TotalCost.Equal(decimal.NewFromInt(1005)) {
				t.Fatalf("expected AAPL totalCost including fees=1005, got %s", p.TotalCost.String())
			}
		}
		if p.ID == usdCashID && !p.Quantity.Equal(decimal.NewFromInt(3995)) {
			t.Fatalf("expected USD cash deducted from 5000 to 3995, got %s", p.Quantity.String())
		}
	}

	// Test Editor Mutex ②: Cash category hides name/symbol/fees/funding and auto-merges into existing USD cash
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryCash
	st.EditorCurrency = domain.CurrencyUSD
	ttCashEd := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttCashEd.Frame()
	if ttCashEd.HasText("资产名称") || ttCashEd.HasText("资产代码") || ttCashEd.HasText("含手续费成本") || ttCashEd.HasText("资金来源（") || !ttCashEd.HasText("存入金额") {
		t.Fatalf("Cash mode in SheetEditor must hide name/symbol/fees/funding fields and show 存入金额")
	}
	st.EditorQty = "5"
	if !st.SubmitEditor() {
		t.Fatalf("deposit $5 USD cash failed: %v", st.SheetFieldErrors)
	}
	if !st.PositionByID(usdCashID).Quantity.Equal(decimal.NewFromInt(4000)) {
		t.Fatalf("expected USD cash deposit to auto-merge to 4000, got %s", st.PositionByID(usdCashID).Quantity.String())
	}

	// Test Positions 3-button dynamic mutually-exclusive toolbar
	st.ActiveTab = app.TabPositions
	st.PosSub = "list"
	st.SelectedPosID = aaplID
	ttPos := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttPos.Frame()
	if !ttPos.HasText("更新持仓") || !ttPos.HasText("卖出资产") || !ttPos.HasText("添加资产") {
		t.Fatalf("expected non-cash selection toolbar: 更新持仓 / 卖出资产 / 添加资产")
	}
	if ttPos.HasText("更新余额") || ttPos.HasText("转出现金") {
		t.Fatalf("non-cash selection must NOT show 更新余额 or 转出现金")
	}
	// Select cash row -> switches to 更新余额 / 转出现金 / 添加资产
	st.SelectedPosID = usdCashID
	ttPos.Frame()
	if !ttPos.HasText("更新余额") || !ttPos.HasText("转出现金") || !ttPos.HasText("添加资产") {
		t.Fatalf("expected cash selection toolbar: 更新余额 / 转出现金 / 添加资产")
	}
	if ttPos.HasText("更新持仓") || ttPos.HasText("卖出资产") {
		t.Fatalf("cash selection must NOT show 更新持仓 or 卖出资产")
	}
	// Switch to Activity tab -> hides ALL write buttons
	st.PosSub = "activity"
	ttPos.Frame()
	if ttPos.HasText("添加资产") || ttPos.HasText("卖出资产") || ttPos.HasText("更新持仓") || ttPos.HasText("更新余额") || ttPos.HasText("转出现金") {
		t.Fatalf("Activity tab must hide all write toolbar buttons")
	}

	// Test Sell Holding sheet: Sell All pill, 2-way Net Proceeds sync, strict same-currency deposit filter
	st.PosSub = "list"
	st.SelectedPosID = aaplID
	st.OpenSheet(app.SheetTrade)
	ttSell := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttSell.Frame()
	if err := ttSell.Click("全部卖出"); err != nil {
		t.Fatalf("failed clicking 全部卖出: %v", err)
	}
	ttSell.Frame()
	if st.TradeQty != "10" {
		t.Fatalf("expected 全部卖出 to set TradeQty=10, got %q", st.TradeQty)
	}
	// 2-way reverse sync: editing Net Proceeds to 1200 with 10 shares & fee 10 -> price = (1200+10)/10 = 121
	st.TradeFees = "10"
	st.TradeNetProceeds = "1200"
	st.SyncTradePriceFromNet()
	if st.TradePrice != "121" {
		t.Fatalf("expected reverse net->price sync = 121, got %q", st.TradePrice)
	}
	// Strict same-currency filter: USD holding must only see USD cash, NOT CNY cash
	usdOpts := st.CashPositionsForCurrency(domain.CurrencyUSD)
	if len(usdOpts) != 1 || usdOpts[0].ID != usdCashID {
		t.Fatalf("expected strict USD cash filter, got %+v", usdOpts)
	}
	st.ActiveSheet = app.SheetNone

	// Test Reconcile / Update Balance: Cash title="更新余额" + hides cost; Non-cash binary 已核对/暂不确定 + 2-step zero confirm
	st.SelectedPosID = cnyCashID
	st.OpenSheet(app.SheetReconcile)
	ttRcCash := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttRcCash.Frame()
	if !ttRcCash.HasText("更新余额") || ttRcCash.HasText("成本状态") {
		t.Fatalf("Reconcile on cash must show title 更新余额 and hide 成本状态")
	}
	st.ActiveSheet = app.SheetNone

	st.SelectedPosID = aaplID
	st.OpenSheet(app.SheetReconcile)
	ttRc := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttRc.Frame()
	if !ttRc.HasText("已核对") || !ttRc.HasText("暂不确定") {
		t.Fatalf("expected binary cost status segmented control 已核对 / 暂不确定")
	}
	if err := ttRc.Click("暂不确定"); err != nil {
		t.Fatalf("failed clicking 暂不确定: %v", err)
	}
	ttRc.Frame()
	if st.ReconCostKnown || ttRc.HasText("实际总成本") {
		t.Fatalf("expected 暂不确定 to hide cost input and set ReconCostKnown=false")
	}
	// Setting qty to 0 requires 2-step confirmation
	st.ReconActualQty = "0"
	if st.SubmitReconcile() {
		t.Fatalf("first submit with qty=0 must arm ReconZeroArmed instead of deleting immediately")
	}
	if !st.ReconZeroArmed || st.PositionByID(aaplID) == nil {
		t.Fatalf("expected ReconZeroArmed=true and AAPL still present after 1st click")
	}
	ttRc.Frame()
	if !ttRc.HasText("确认清零该持仓？") || !ttRc.HasText("确认清零") {
		t.Fatalf("expected zero-confirm warning banner and 确认清零 danger CTA")
	}
	if !st.SubmitReconcile() {
		t.Fatalf("second submit with ReconZeroArmed=true should close position")
	}
	if st.PositionByID(aaplID) != nil {
		t.Fatalf("expected AAPL to be removed after 2nd zero-confirm submit")
	}

	// Test Opening Balance sheet: NO 建账时间 field, shows implied unit cost
	st.SelectedPosID = usdCashID
	st.OpenSheet(app.SheetOpeningBalance)
	ttOb := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttOb.Frame()
	if ttOb.HasText("建账时间") || !ttOb.HasText("折合成本单价") {
		t.Fatalf("Opening Balance sheet must omit 建账时间 and display 折合成本单价")
	}
	st.ActiveSheet = app.SheetNone

	// Test Withdraw Cash sheet: clickable 全部转出 pill sets full balance
	st.SelectedPosID = cnyCashID
	st.OpenSheet(app.SheetCashOut)
	ttCo := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttCo.Frame()
	if err := ttCo.Click("全部转出"); err != nil {
		t.Fatalf("failed clicking 全部转出: %v", err)
	}
	ttCo.Frame()
	if st.CashOutAmount != "10000" {
		t.Fatalf("expected 全部转出 to set CashOutAmount=10000, got %q", st.CashOutAmount)
	}
	if !st.SubmitCashOut() {
		t.Fatalf("SubmitCashOut failed: %v", st.SheetFieldErrors)
	}
	if st.PositionByID(cnyCashID) != nil {
		t.Fatalf("expected full withdrawal to remove CNY cash holding")
	}

	// Test Overview dynamic 浮亏 hover readout on Demo Mode negative P&L day (via real pointer move over Day 13)
	st.ToggleDemoMode(true)
	st.ActiveTab = app.TabOverview
	ttOv := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	ttOv.Frame()
	ttOv.Move(725, 160)
	ttOv.Frame()
	ttOv.Frame()
	if !ttOv.HasText("浮亏") {
		t.Fatalf("expected Overview Hero hover readout to display 浮亏 on negative P&L day (hoverIdx=%d)", st.HeroChartState.HoverIndex)
	}
}

func TestRound6FixesAndDesignSpecUndoAlignment(t *testing.T) {
	// 1. R6-N4: Category-aware unit mapping & quantity formatting across all 4 asset classes
	stockMeta := i18n.GetAssetUnitMeta(domain.LangZH, domain.CategoryUSStock)
	fundMeta := i18n.GetAssetUnitMeta(domain.LangZH, domain.CategoryFund)
	cryptoMeta := i18n.GetAssetUnitMeta(domain.LangZH, domain.CategoryCrypto)
	cashMeta := i18n.GetAssetUnitMeta(domain.LangZH, domain.CategoryCash)
	if stockMeta.Unit != "股" || stockMeta.Noun != "股数" || stockMeta.IncLabel != "增持股数" || stockMeta.SellLabel != "卖出股数" {
		t.Fatalf("unexpected stock unit meta: %+v", stockMeta)
	}
	if fundMeta.Unit != "份" || fundMeta.Noun != "份额" || fundMeta.IncLabel != "增持份额" || fundMeta.SellLabel != "卖出份额" {
		t.Fatalf("unexpected fund unit meta: %+v", fundMeta)
	}
	if cryptoMeta.Unit != "枚" || cryptoMeta.Noun != "数量" || cryptoMeta.IncLabel != "增持数量" || cryptoMeta.SellLabel != "卖出数量" {
		t.Fatalf("unexpected crypto unit meta: %+v", cryptoMeta)
	}
	if cashMeta.Unit != "" || cashMeta.Noun != "余额" {
		t.Fatalf("unexpected cash unit meta: %+v", cashMeta)
	}
	if got := i18n.FormatQuantityWithUnit(domain.LangZH, decimal.NewFromInt(90), domain.CategoryUSStock, domain.CurrencyUSD); got != "90 股" {
		t.Fatalf("expected '90 股', got %q", got)
	}
	if got := i18n.FormatQuantityWithUnit(domain.LangZH, decimal.NewFromInt(55000), domain.CategoryFund, domain.CurrencyCNY); got != "55,000 份" {
		t.Fatalf("expected '55,000 份', got %q", got)
	}
	if got := i18n.FormatQuantityWithUnit(domain.LangZH, decimal.RequireFromString("0.11"), domain.CategoryCrypto, domain.CurrencyUSDT); got != "0.11 枚" {
		t.Fatalf("expected '0.11 枚', got %q", got)
	}
	if got := i18n.FormatQuantityWithUnit(domain.LangZH, decimal.NewFromInt(150000), domain.CategoryCash, domain.CurrencyCNY); got != "¥150,000.00" {
		t.Fatalf("expected '¥150,000.00', got %q", got)
	}

	// 2. R6-B4: Risk Profile display labels align with §6 保守型 / 平衡型 / 进取型 while preserving raw SQLite enum values
	if string(domain.RiskTierConservative) != "保守稳健" || string(domain.RiskTierBalanced) != "稳健平衡" || string(domain.RiskTierGrowth) != "积极成长" {
		t.Fatalf("SQLite raw risk enum constants must stay backward-compatible")
	}
	if domain.RiskTierConservative.FullTitle(domain.LangZH) != "保守型" || domain.RiskTierBalanced.FullTitle(domain.LangZH) != "平衡型" || domain.RiskTierGrowth.FullTitle(domain.LangZH) != "进取型" {
		t.Fatalf("expected §6 standard risk titles 保守型/平衡型/进取型, got %q/%q/%q",
			domain.RiskTierConservative.FullTitle(domain.LangZH), domain.RiskTierBalanced.FullTitle(domain.LangZH), domain.RiskTierGrowth.FullTitle(domain.LangZH))
	}

	// Setup isolated real ledger for end-to-end R6-B1, R6-N1, R6-N3, R6-B5, and 1:1 Design Spec Undo UI checks
	dir := t.TempDir()
	repo, err := storage.Open(filepath.Join(dir, "r6.sqlite"))
	if err != nil {
		t.Fatalf("storage.Open failed: %v", err)
	}
	defer repo.Close()

	st := app.NewState(repo, false)
	st.ReducedMotion = true
	st.ExitDemoMode()

	// Seed: USD Cash ($5,000), USDT Cash (₮60,000), US Stock AAPL (10 shares @ $200), Crypto BTC (0.5 @ ₮60,000)
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryCash
	st.EditorCurrency = domain.CurrencyUSD
	st.EditorQty = "5000"
	if !st.SubmitEditor() {
		t.Fatalf("seed USD cash failed: %v", st.SheetFieldErrors)
	}
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryCash
	st.EditorCurrency = domain.CurrencyUSDT
	st.EditorQty = "60000"
	if !st.SubmitEditor() {
		t.Fatalf("seed USDT cash failed: %v", st.SheetFieldErrors)
	}
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryUSStock
	st.EditorCurrency = domain.CurrencyUSD
	st.EditorName = "Apple"
	st.EditorSymbol = "AAPL"
	st.EditorQty = "10"
	st.EditorCostMode = 1
	st.EditorCost = "200"
	if !st.SubmitEditor() {
		t.Fatalf("seed AAPL failed: %v", st.SheetFieldErrors)
	}
	st.OpenSheet(app.SheetEditor)
	st.EditorCat = domain.CategoryCrypto
	st.EditorCurrency = domain.CurrencyUSDT
	st.EditorName = "Bitcoin"
	st.EditorSymbol = "BTC/USDT"
	st.EditorQty = "0.5"
	st.EditorCostMode = 1
	st.EditorCost = "60000"
	if !st.SubmitEditor() {
		t.Fatalf("seed BTC failed: %v", st.SheetFieldErrors)
	}

	var usdCashID, usdtCashID, aaplID, btcID string
	for _, p := range st.Positions {
		switch {
		case p.Category == domain.CategoryCash && p.QuoteCurrency == domain.CurrencyUSD:
			usdCashID = p.ID
		case p.Category == domain.CategoryCash && p.QuoteCurrency == domain.CurrencyUSDT:
			usdtCashID = p.ID
		case p.Symbol == "AAPL":
			aaplID = p.ID
		case p.Symbol == "BTC/USDT":
			btcID = p.ID
		}
	}

	// 3. R6-N1 & R6-B4: Overview shows 平衡型 (not 稳健平衡) and underline sort tabs 市值 / 收益率 / 今日
	st.ActiveTab = app.TabOverview
	ttOv := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1200, 820)
	ttOv.Frame()
	if !ttOv.HasText("平衡型") || ttOv.HasText("稳健平衡") {
		t.Fatalf("Overview must display §6 standard risk title 平衡型 (not 稳健平衡)")
	}
	if err := ttOv.Click("收益率"); err != nil {
		t.Fatalf("failed clicking Overview Row 3 sort tab 收益率: %v", err)
	}
	ttOv.Frame()
	if st.OvPosSort != "totalPct" {
		t.Fatalf("expected OvPosSort='totalPct' after clicking 收益率 tab, got %q", st.OvPosSort)
	}

	// 4. R6-B1: Reconcile on BTC/USDT must display 枚 (and 数量), NEVER USDT on quantity fields
	st.ActiveTab = app.TabPositions
	st.PosSub = "list"
	st.SelectedPosID = btcID
	st.OpenSheet(app.SheetReconcile)
	ttBtcRc := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1200, 820)
	ttBtcRc.Frame()
	if !ttBtcRc.HasText("当前数量") || !ttBtcRc.HasText("实际数量") || !ttBtcRc.HasText("0.5 枚") || !ttBtcRc.HasText("枚") {
		t.Fatalf("R6-B1: Reconcile on BTC/USDT must show 当前数量 / 实际数量 / 0.5 枚")
	}
	if ttBtcRc.HasText("0.5 USDT") {
		t.Fatalf("R6-B1 regression: BTC/USDT reconcile must NEVER render '0.5 USDT' as quantity")
	}
	st.ActiveSheet = app.SheetNone

	// 5. R6-B5 (CashOut thousands commas): Withdraw USDT cash displays ₮60,000.00 (not ₮60000.00)
	st.SelectedPosID = usdtCashID
	st.OpenSheet(app.SheetCashOut)
	ttCo := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1200, 820)
	ttCo.Frame()
	if !ttCo.HasText("₮60,000.00") {
		t.Fatalf("R6-B5: Withdraw Cash sheet must format balance with thousands commas (₮60,000.00)")
	}
	st.ActiveSheet = app.SheetNone

	// 6. R6-B5 (Sell default same-currency deposit): Opening Sell on AAPL with USD cash present defaults TradeDepositID = usdCashID
	st.SelectedPosID = aaplID
	st.OpenSheet(app.SheetTrade)
	if st.TradeDepositID != usdCashID || st.TradeDestIdx != 1 {
		t.Fatalf("R6-B5: Sell AAPL with matching USD cash must default TradeDepositID=%q (dest=1), got %q (dest=%d)", usdCashID, st.TradeDepositID, st.TradeDestIdx)
	}
	st.TradeQty = "4"
	st.TradePrice = "240"
	st.TradeFees = "2"
	st.SyncTradeNetFromInputs()
	if !st.SubmitSell() {
		t.Fatalf("SubmitSell AAPL failed: %v", st.SheetFieldErrors)
	}

	// 7. R6-N3: Holdings right-click context menu (Non-cash & Cash sets + click action)
	st.PosSub = "list"
	st.PosCtxMenuPosID = aaplID
	st.PosCtxMenuX, st.PosCtxMenuY = 420, 310
	ttCtx := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1200, 820)
	ttCtx.Frame()
	if !ttCtx.HasText("持有数量") || !ttCtx.HasText("6 股") || !ttCtx.HasText("0.5 枚") {
		t.Fatalf("R6-N4: Holdings table must show 持有数量 header and category-unit quantities (6 股, 0.5 枚)")
	}
	if !ttCtx.HasText("增持该资产") || !ttCtx.HasText("卖出资产") || !ttCtx.HasText("更新持仓") {
		t.Fatalf("R6-N3: Non-cash right-click context menu must render 增持该资产 / 卖出资产 / 更新持仓")
	}
	if ttCtx.HasText("存入现金") || ttCtx.HasText("转出现金") {
		t.Fatalf("R6-N3: Non-cash context menu must NOT show cash actions")
	}
	// Click "增持该资产" from context menu -> opens add-to-holding editor and dismisses context menu
	if err := ttCtx.Click("增持该资产"); err != nil {
		t.Fatalf("failed clicking 增持该资产 in context menu: %v", err)
	}
	ttCtx.Frame()
	if st.PosCtxMenuPosID != "" || st.ActiveSheet != app.SheetEditor || st.EditorTargetID != aaplID {
		t.Fatalf("expected clicking context menu 增持该资产 to dismiss menu and open locked Editor for AAPL")
	}
	st.ActiveSheet = app.SheetNone

	// Cash context menu shows 存入现金 / 转出现金 / 更新余额
	st.PosCtxMenuPosID = usdCashID
	ttCtx.Frame()
	if !ttCtx.HasText("存入现金") || !ttCtx.HasText("转出现金") || !ttCtx.HasText("更新余额") {
		t.Fatalf("R6-N3: Cash right-click context menu must render 存入现金 / 转出现金 / 更新余额")
	}
	if ttCtx.HasText("增持该资产") || ttCtx.HasText("刷新单条行情") {
		t.Fatalf("R6-N3: Cash context menu must NOT show non-cash items")
	}
	st.PosCtxMenuPosID = ""

	// 8. R6-B5 (Activity formatting) + 1:1 Design Spec Undo UI & copywriting
	st.PosSub = "activity"
	acts := st.ActivityItems()
	var sellAct *app.ActivityItem
	for i := range acts {
		if acts[i].DetailType == "trade" && acts[i].TypeLabel == "卖出" {
			sellAct = &acts[i]
			break
		}
	}
	if sellAct == nil {
		t.Fatalf("expected Sell activity record in real ledger")
	}
	if !strings.Contains(sellAct.Time, ":") || len(sellAct.Time) != 16 {
		t.Fatalf("R6-B5: Activity Time must be YYYY-MM-DD HH:mm (16 chars), got %q", sellAct.Time)
	}
	if sellAct.Quantity != "-4 股" || sellAct.Price != "$240.00" || sellAct.Amount != "$958.00" {
		t.Fatalf("R6-B5: expected formatted Sell activity qty='-4 股' price='$240.00' amount='$958.00', got qty=%q price=%q amount=%q",
			sellAct.Quantity, sellAct.Price, sellAct.Amount)
	}
	if sellAct.UndoHint != "撤销后将恢复 Apple 4 股持仓，并回退本次已实现盈亏及 美元现金 入账。" {
		t.Fatalf("expected Design Spec UndoHint copywriting with linked cash, got %q", sellAct.UndoHint)
	}

	// Open Activity Detail sheet and verify 1:1 Design Spec 2-step in-place Undo UI
	st.DetailItem = *sellAct
	st.DetailUndoArmed = false
	st.ActiveSheet = app.SheetDetail
	ttDet := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1200, 820)
	ttDet.Frame()
	if !ttDet.HasText("撤销记录") || !ttDet.HasText("完成") || ttDet.HasText("撤销这条记录？") {
		t.Fatalf("Detail sheet initial state must show 撤销记录 + 完成 without confirm banner")
	}
	// 1st click: arms confirmation banner in-place, changes footer CTA to 确认撤销记录, NO 暂不撤销 button
	if err := ttDet.Click("撤销记录"); err != nil {
		t.Fatalf("failed clicking 撤销记录: %v", err)
	}
	ttDet.Frame()
	if !st.DetailUndoArmed || !ttDet.HasText("撤销这条记录？") || !ttDet.HasText("确认撤销记录") || !ttDet.HasText("完成") {
		t.Fatalf("Detail sheet armed state must show 撤销这条记录？ banner + 确认撤销记录 + 完成")
	}
	if ttDet.HasText("暂不撤销") {
		t.Fatalf("Detail sheet armed state must match Design Spec (no 暂不撤销 button inside card)")
	}
	// 2nd click: executes undo and restores AAPL quantity from 6 back to 10
	if err := ttDet.Click("确认撤销记录"); err != nil {
		t.Fatalf("failed clicking 确认撤销记录: %v", err)
	}
	ttDet.Frame()
	if st.ActiveSheet != app.SheetNone {
		t.Fatalf("expected Detail sheet to close after 确认撤销记录")
	}
	if !st.PositionByID(aaplID).Quantity.Equal(decimal.NewFromInt(10)) {
		t.Fatalf("expected AAPL quantity restored to 10 after 2-step Detail Undo, got %s", st.PositionByID(aaplID).Quantity.String())
	}

	// 9. Clean Add Asset slot (no static preset pills, manual hint in slot) + "已持有" badge & auto-switch + debounce
	st.OpenSheet(app.SheetEditor)
	// First verify debounce holds back per-keystroke candidate jitter until typing pauses
	st.EditorSearchDebounce = 40 * time.Millisecond
	st.SearchEditorCandidates("B")
	st.SearchEditorCandidates("BT")
	st.SearchEditorCandidates("BTC")
	if len(st.EditorCandidates) != 0 {
		t.Fatalf("expected SearchEditorCandidates debounce to withhold immediate candidate redraw during rapid typing")
	}
	time.Sleep(80 * time.Millisecond)
	if len(st.EditorCandidates) == 0 || st.EditorCandidates[0].Symbol != "BTC/USDT" {
		t.Fatalf("expected debounced search to populate held Bitcoin candidate after pause, got %+v", st.EditorCandidates)
	}
	st.EditorCandidates = nil
	st.EditorSearchDebounce = 0

	ttClean := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1200, 820)
	ttClean.Frame()
	if ttClean.HasText("Apple AAPL") || ttClean.HasText("NVIDIA NVDA") || ttClean.HasText("Bitcoin BTC/USDT") {
		t.Fatalf("Add Asset sheet must NOT show static preset recommendation pills")
	}
	if !ttClean.HasText("输入名称或代码可自动匹配行情；也可直接手动填写类别、代码与币种") {
		t.Fatalf("Add Asset sheet must display clean manual-entry hint below name/symbol fields")
	}
	// Searching an already-held asset (even from default US Stock tab) surfaces it immediately with "已持有" badge
	st.SearchEditorCandidates("BTC")
	ttClean.Frame()
	if !ttClean.HasText("Bitcoin") || !ttClean.HasText("已持有") {
		t.Fatalf("expected already-held Bitcoin candidate to display 已持有 badge immediately")
	}
	// Symbol normalization also matches variant formats (e.g. BTCUSDT -> BTC/USDT)
	if m := st.FindMatchingPosition("BTCUSDT", domain.CategoryCrypto); m == nil || m.ID != btcID {
		t.Fatalf("expected FindMatchingPosition('BTCUSDT') to match existing BTC/USDT holding")
	}
	// Clicking the already-held candidate switches the form directly into existing-holding (增持) mode
	st.EditorQty = "0.25"
	if err := ttClean.Click("已持有"); err != nil {
		t.Fatalf("failed clicking held candidate row: %v", err)
	}
	ttClean.Frame()
	if st.EditorTargetID != btcID || st.EditorCat != domain.CategoryCrypto || st.EditorQty != "0.25" {
		t.Fatalf("expected selecting held candidate to switch EditorTargetID=%q (cat=crypto) while preserving qty=0.25, got id=%q cat=%s qty=%q",
			btcID, st.EditorTargetID, st.EditorCat, st.EditorQty)
	}
	if !ttClean.HasText("增持数量") || !ttClean.HasText("当前持有") {
		t.Fatalf("expected switched form to show existing-holding 增持数量 and 当前持有 summary")
	}
}

func TestAllSevenAssetCategoriesFullLifecycleAndUndo(t *testing.T) {
	dir := t.TempDir()
	repo, err := storage.Open(filepath.Join(dir, "e2e_21_assets.sqlite"))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer repo.Close()

	st := app.NewState(repo, false)
	st.ReducedMotion = true
	st.EditorSearchDebounce = 0
	st.ExitDemoMode()

	liveNetwork := os.Getenv("PORTFOLIX_LIVE_E2E") == "1"

	// 1. Seed 3 Cash Accounts (CNY, USD, HKD)
	cashSeeds := []struct {
		cur domain.DisplayCurrency
		amt string
	}{
		{domain.CurrencyCNY, "500000"},
		{domain.CurrencyUSD, "100000"},
		{domain.CurrencyHKD, "200000"},
	}
	cashIDs := map[domain.DisplayCurrency]string{}
	for _, cs := range cashSeeds {
		st.OpenSheet(app.SheetEditor)
		st.EditorCat = domain.CategoryCash
		st.EditorCurrency = cs.cur
		st.EditorQty = cs.amt
		if !st.SubmitEditor() {
			t.Fatalf("seed cash %s failed: %v", cs.cur, st.SheetFieldErrors)
		}
		for _, p := range st.Positions {
			if p.Category == domain.CategoryCash && p.QuoteCurrency == cs.cur {
				cashIDs[cs.cur] = p.ID
			}
		}
		if cashIDs[cs.cur] == "" {
			t.Fatalf("cash %s not found after add", cs.cur)
		}
	}

	// 2. Define 3 real assets for each of the 6 non-cash categories (18 non-cash + 3 cash = 21 total assets)
	type assetSpec struct {
		cat   domain.AssetCategory
		cur   domain.DisplayCurrency
		name  string
		sym   string
		qty   string
		price string
	}
	specs := []assetSpec{
		// 美股 (3)
		{domain.CategoryUSStock, domain.CurrencyUSD, "苹果", "AAPL", "10", "200"},
		{domain.CategoryUSStock, domain.CurrencyUSD, "英伟达", "NVDA", "20", "130"},
		{domain.CategoryUSStock, domain.CurrencyUSD, "哔哩哔哩", "BILI", "100", "12"},
		// A 股 (3)
		{domain.CategoryCNStock, domain.CurrencyCNY, "贵州茅台", "600519", "100", "1500"},
		{domain.CategoryCNStock, domain.CurrencyCNY, "中际旭创", "300308", "100", "380"},
		{domain.CategoryCNStock, domain.CurrencyCNY, "招商银行", "600036", "500", "40"},
		// B 股 (3)
		{domain.CategoryBStock, domain.CurrencyUSD, "云赛B股", "900901", "1000", "0.5"},
		{domain.CategoryBStock, domain.CurrencyUSD, "市北B股", "900902", "1000", "0.2"},
		{domain.CategoryBStock, domain.CurrencyHKD, "万科B", "200002", "1000", "12"},
		// 港股 (3)
		{domain.CategoryHKStock, domain.CurrencyHKD, "腾讯控股", "00700.HK", "100", "330"},
		{domain.CategoryHKStock, domain.CurrencyHKD, "阿里巴巴-W", "09988.HK", "200", "85"},
		{domain.CategoryHKStock, domain.CurrencyHKD, "美团-W", "03690.HK", "100", "150"},
		// 公募基金 (3)
		{domain.CategoryFund, domain.CurrencyCNY, "中证短债A", "004672", "10000", "1.05"},
		{domain.CategoryFund, domain.CurrencyCNY, "沪深300 ETF", "510300", "5000", "4.0"},
		{domain.CategoryFund, domain.CurrencyCNY, "易方达优质精选", "110011", "1000", "4.5"},
		// 加密资产 (3)
		{domain.CategoryCrypto, domain.CurrencyUSDT, "Bitcoin", "BTC/USDT", "0.2", "85000"},
		{domain.CategoryCrypto, domain.CurrencyUSDT, "Ethereum", "ETH/USDT", "2", "3000"},
		{domain.CategoryCrypto, domain.CurrencyUSDT, "BNB", "BNB/USDT", "10", "450"},
	}

	posIDs := map[string]string{}
	for idx, sp := range specs {
		st.OpenSheet(app.SheetEditor)
		st.EditorCat = sp.cat
		st.EditorCurrency = sp.cur
		st.EditorName = sp.name
		st.EditorSymbol = sp.sym
		st.EditorCostMode = 1 // Unit Cost
		st.EditorQty = sp.qty
		st.EditorCost = sp.price
		st.EditorFees = "0"
		// Fund the first asset of each USD/CNY/HKD category from same-currency cash to exercise cash deduction + rollback
		if idx%3 == 0 && cashIDs[sp.cur] != "" {
			st.EditorFundingID = cashIDs[sp.cur]
		}
		if !st.SubmitEditor() {
			t.Fatalf("add %s (%s/%s) failed: %v", sp.name, sp.cat, sp.sym, st.SheetFieldErrors)
		}
		matched := st.FindMatchingPosition(sp.sym, sp.cat)
		if matched == nil {
			t.Fatalf("added asset %s (%s) not found in ledger", sp.name, sp.sym)
		}
		posIDs[sp.sym] = matched.ID

		// In live-network mode, verify REAL upstream search & live quote refresh for EVERY single asset (18/18)
		if liveNetwork {
			upd, rErr := st.Market.RefreshPosition(t.Context(), *matched, time.Now())
			if rErr != nil || !upd.LatestPrice.IsPositive() {
				t.Fatalf("LIVE quote refresh FAILED for %s (%s/%s): err=%v price=%s", sp.name, sp.cat, sp.sym, rErr, upd.LatestPrice)
			}
			_ = repo.UpsertPosition(upd, time.Now())
			t.Logf("LIVE QUOTE OK: %-12s %-10s (%-7s) -> %s [%s]", sp.name, sp.sym, sp.cat, upd.LatestPrice.String(), upd.Source)
		}
	}
	st.ReloadLedger(time.Now())
	if len(st.Positions) != 21 {
		t.Fatalf("expected 21 positions across 7 categories, got %d", len(st.Positions))
	}

	// Verify cash was deducted accurately for funded buys:
	// USD funded: AAPL (10*200=2000) + 900901 (1000*0.5=500) = 2500 -> 100000 - 2500 = 97500
	if got := st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity; !got.Equal(decimal.NewFromInt(97500)) {
		t.Fatalf("expected USD cash=97500 after AAPL+900901 funded buys, got %s", got)
	}
	// CNY funded: 600519 (100*1500=150000) + 004672 (10000*1.05=10500) = 160500 -> 500000 - 160500 = 339500
	if got := st.PositionByID(cashIDs[domain.CurrencyCNY]).Quantity; !got.Equal(decimal.NewFromInt(339500)) {
		t.Fatalf("expected CNY cash=339500 after 600519+004672 funded buys, got %s", got)
	}
	// HKD funded: 00700.HK (100*330=33000) -> 200000 - 33000 = 167000
	if got := st.PositionByID(cashIDs[domain.CurrencyHKD]).Quantity; !got.Equal(decimal.NewFromInt(167000)) {
		t.Fatalf("expected HKD cash=167000 after 00700.HK funded buy, got %s", got)
	}

	// 3. Test "已持有" auto-switch & Increase Holding (+5 AAPL @ $220 funded by USD cash -> $1100 deducted)
	st.OpenSheet(app.SheetEditor)
	st.ApplyEditorCandidate(market.AssetCandidate{Name: "苹果", Symbol: "AAPL", Category: domain.CategoryUSStock})
	if st.EditorTargetID != posIDs["AAPL"] {
		t.Fatalf("expected ApplyEditorCandidate on held AAPL to auto-switch to existing ID")
	}
	st.EditorQty = "5"
	st.EditorCost = "220"
	st.EditorFees = "0"
	st.EditorFundingID = cashIDs[domain.CurrencyUSD]
	if !st.SubmitEditor() {
		t.Fatalf("increase AAPL failed: %v", st.SheetFieldErrors)
	}
	if !st.PositionByID(posIDs["AAPL"]).Quantity.Equal(decimal.NewFromInt(15)) {
		t.Fatalf("expected AAPL qty=15 after increase, got %s", st.PositionByID(posIDs["AAPL"]).Quantity)
	}
	if !st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity.Equal(decimal.NewFromInt(96400)) {
		t.Fatalf("expected USD cash=96400 after $1100 funded increase, got %s", st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity)
	}

	// 4. Undo the cash-funded AAPL increase -> AAPL must return to 10 AND USD cash MUST restore to 97500!
	acts := st.ActivityItems()
	var incAct *app.ActivityItem
	for i := len(acts) - 1; i >= 0; i-- {
		if acts[i].DetailType == "trade" && strings.Contains(acts[i].AssetName, "AAPL") && acts[i].Quantity == "+5 股" {
			incAct = &acts[i]
			break
		}
	}
	if incAct == nil {
		t.Fatalf("expected +5 股 AAPL increase activity record")
	}
	st.DetailItem = *incAct
	st.UndoActivityItem()
	if !st.PositionByID(posIDs["AAPL"]).Quantity.Equal(decimal.NewFromInt(10)) {
		t.Fatalf("Undo increase must restore AAPL qty=10, got %s", st.PositionByID(posIDs["AAPL"]).Quantity)
	}
	if !st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity.Equal(decimal.NewFromInt(97500)) {
		t.Fatalf("Undo cash-funded increase must restore USD cash=97500, got %s", st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity)
	}

	// 5. Partial Sell AAPL (4 @ $250, fee $5 -> $995 credited to USD cash -> 98495), then Undo Sell -> AAPL=10 AND USD cash=97500!
	st.SelectedPosID = posIDs["AAPL"]
	st.OpenSheet(app.SheetTrade)
	st.TradeQty = "4"
	st.TradePrice = "250"
	st.TradeFees = "5"
	st.SyncTradeNetFromInputs()
	if st.TradeNetProceeds != "995" || st.TradeDepositID != cashIDs[domain.CurrencyUSD] {
		t.Fatalf("unexpected sell defaults: net=%q deposit=%q", st.TradeNetProceeds, st.TradeDepositID)
	}
	if !st.SubmitSell() {
		t.Fatalf("partial sell AAPL failed: %v", st.SheetFieldErrors)
	}
	if !st.PositionByID(posIDs["AAPL"]).Quantity.Equal(decimal.NewFromInt(6)) || !st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity.Equal(decimal.NewFromInt(98495)) {
		t.Fatalf("unexpected post-sell state: AAPL=%s USD=%s", st.PositionByID(posIDs["AAPL"]).Quantity, st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity)
	}
	acts = st.ActivityItems()
	var sellAct *app.ActivityItem
	for i := range acts {
		if acts[i].DetailType == "trade" && acts[i].TypeLabel == "卖出" && strings.Contains(acts[i].AssetName, "AAPL") {
			sellAct = &acts[i]
			break
		}
	}
	if sellAct == nil {
		t.Fatalf("expected Sell AAPL activity item")
	}
	st.DetailItem = *sellAct
	st.UndoActivityItem()
	if !st.PositionByID(posIDs["AAPL"]).Quantity.Equal(decimal.NewFromInt(10)) || !st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity.Equal(decimal.NewFromInt(97500)) {
		t.Fatalf("Undo Sell must restore AAPL=10 and roll back USD cash=97500, got AAPL=%s USD=%s",
			st.PositionByID(posIDs["AAPL"]).Quantity, st.PositionByID(cashIDs[domain.CurrencyUSD]).Quantity)
	}

	// 6. Full Sell (全部卖出) Crypto BTC/USDT -> auto-create USDT cash account (__create__), then Undo -> BTC restored & USDT cash removed!
	st.SelectedPosID = posIDs["BTC/USDT"]
	st.OpenSheet(app.SheetTrade)
	st.TradeQty = "0.2"
	st.TradePrice = "90000"
	st.TradeFees = "0"
	st.TradeDepositID = "__create__"
	if !st.SubmitSell() {
		t.Fatalf("full sell BTC/USDT failed: %v", st.SheetFieldErrors)
	}
	if st.PositionByID(posIDs["BTC/USDT"]) != nil {
		t.Fatalf("expected BTC/USDT to be closed after full sell")
	}
	usdtCash := st.CashPositionsForCurrency(domain.CurrencyUSDT)
	if len(usdtCash) != 1 || !usdtCash[0].Quantity.Equal(decimal.NewFromInt(18000)) {
		t.Fatalf("expected auto-created USDT cash=18000, got %+v", usdtCash)
	}
	acts = st.ActivityItems()
	for i := range acts {
		if acts[i].DetailType == "trade" && acts[i].TypeLabel == "卖出" && strings.Contains(acts[i].AssetName, "BTC/USDT") {
			st.DetailItem = acts[i]
			st.UndoActivityItem()
			break
		}
	}
	if st.PositionByID(posIDs["BTC/USDT"]) == nil || !st.PositionByID(posIDs["BTC/USDT"]).Quantity.Equal(decimal.RequireFromString("0.2")) {
		t.Fatalf("expected Undo full sell to restore BTC/USDT qty=0.2")
	}
	if len(st.CashPositionsForCurrency(domain.CurrencyUSDT)) != 0 {
		t.Fatalf("expected Undo full sell to roll back & remove auto-created USDT cash account")
	}

	// 7. Reconcile non-cash (004672 Fund: 10000 -> 12000) & Cash (CNY: 339500 -> 350000), then Undo both!
	st.SelectedPosID = posIDs["004672"]
	st.OpenSheet(app.SheetReconcile)
	st.ReconActualQty = "12000"
	st.ReconCostKnown = true
	st.ReconCostMode = 0
	st.ReconCost = "12600"
	if !st.SubmitReconcile() {
		t.Fatalf("reconcile fund failed: %v", st.SheetFieldErrors)
	}
	if !st.PositionByID(posIDs["004672"]).Quantity.Equal(decimal.NewFromInt(12000)) {
		t.Fatalf("expected reconciled fund qty=12000")
	}
	st.SelectedPosID = cashIDs[domain.CurrencyCNY]
	st.OpenSheet(app.SheetReconcile)
	st.ReconActualQty = "350000"
	if !st.SubmitReconcile() {
		t.Fatalf("reconcile CNY cash failed: %v", st.SheetFieldErrors)
	}
	if !st.PositionByID(cashIDs[domain.CurrencyCNY]).Quantity.Equal(decimal.NewFromInt(350000)) {
		t.Fatalf("expected reconciled CNY cash=350000")
	}
	// Undo both reconciliations
	for _, sym := range []string{"004672", "CNY"} {
		for _, a := range st.ActivityItems() {
			if a.DetailType == "reconcile" && strings.Contains(a.AssetName, sym) {
				st.DetailItem = a
				st.UndoActivityItem()
				break
			}
		}
	}
	if !st.PositionByID(posIDs["004672"]).Quantity.Equal(decimal.NewFromInt(10000)) {
		t.Fatalf("expected Undo reconcile to restore 004672 qty=10000, got %s", st.PositionByID(posIDs["004672"]).Quantity)
	}
	if !st.PositionByID(cashIDs[domain.CurrencyCNY]).Quantity.Equal(decimal.NewFromInt(339500)) {
		t.Fatalf("expected Undo reconcile to restore CNY cash=339500, got %s", st.PositionByID(cashIDs[domain.CurrencyCNY]).Quantity)
	}

	// 8. Full Cash Withdrawal (HKD cash 167000 -> 0 -> deleted) & Undo Withdrawal -> restored with FreshnessManual!
	st.SelectedPosID = cashIDs[domain.CurrencyHKD]
	st.OpenSheet(app.SheetCashOut)
	st.CashOutAmount = "167000"
	if !st.SubmitCashOut() {
		t.Fatalf("full withdraw HKD cash failed: %v", st.SheetFieldErrors)
	}
	if st.PositionByID(cashIDs[domain.CurrencyHKD]) != nil {
		t.Fatalf("expected full HKD withdrawal to remove HKD cash holding")
	}
	for _, a := range st.ActivityItems() {
		if a.DetailType == "trade" && a.TypeLabel == "转出" && strings.Contains(a.AssetName, "HKD") {
			st.DetailItem = a
			st.UndoActivityItem()
			break
		}
	}
	restoredHKD := st.PositionByID(cashIDs[domain.CurrencyHKD])
	if restoredHKD == nil || !restoredHKD.Quantity.Equal(decimal.NewFromInt(167000)) || restoredHKD.Freshness != domain.FreshnessManual {
		t.Fatalf("expected Undo full withdrawal to restore HKD=167000 with FreshnessManual, got %+v", restoredHKD)
	}

	// 9. Verify Overview & Holdings render cleanly with all 21 positions across 7 categories
	st.ActiveTab = app.TabOverview
	ttFinal := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1280, 860)
	ttFinal.Frame()
	st.ActiveTab = app.TabPositions
	ttFinal.Frame()

	// 10. Verify AI Composer unified morphing voice button (.ai-voice-morph: idle 28×28 circle -> recording waveform+timer+stop capsule)
	st.ActiveTab = app.TabAI
	st.VoiceRecording = false
	st.VoiceElapsedSec = 0
	ttAI := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1280, 860)
	ttAI.Frame()
	if ttAI.HasText("正在聆听") || ttAI.HasText("00:01") {
		t.Fatalf("AI voice morph button in idle state must not show recording timer or legacy 正在聆听 pill")
	}
	if err := ttAI.Click("语音输入"); err != nil {
		t.Fatalf("expected idle 28×28 voice button labeled 语音输入: %v", err)
	}
	ttAI.Frame()
	if !st.VoiceRecording || !ttAI.HasText("00:01") || ttAI.HasText("正在聆听") || ttAI.HasText("完成") {
		t.Fatalf("expected recording state to morph into unified 00:01 capsule without separate 正在聆听/完成 buttons")
	}
	if err := ttAI.Click("结束语音输入"); err != nil {
		t.Fatalf("expected recording capsule labeled 结束语音输入: %v", err)
	}
	ttAI.Frame()
	if st.VoiceRecording || st.VoiceElapsedSec != 0 {
		t.Fatalf("expected second click to stop voice recording and reset elapsed seconds")
	}
}

func TestSearchAPIConfigPersistenceAndSheetCancel(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "search-config.sqlite")
	repo, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer repo.Close()

	st := app.NewState(repo, false)
	if st.SearchReadyCount() != 1 {
		t.Fatalf("expected default Parallel Search only (ready=1), got %d", st.SearchReadyCount())
	}

	// 1. Opening SheetSearch, toggling Tavily ON, and cancelling must NOT persist or mutate SearchProviders
	st.OpenSheet(app.SheetSearch)
	st.SearchEnabledDrafts[ai.SearchTavily] = true
	st.SearchKeyDrafts[ai.SearchTavily] = "dummy-unsaved-tavily"
	st.ActiveSheet = app.SheetNone // simulate Cancel
	if st.SearchReadyCount() != 1 {
		t.Fatalf("cancelling SheetSearch must not activate Tavily, got ready=%d", st.SearchReadyCount())
	}
	for _, sp := range st.SearchProviders {
		if sp.ID == ai.SearchTavily && sp.Enabled {
			t.Fatalf("cancelling SheetSearch must not mutate Tavily.Enabled")
		}
	}

	// 2. Enable & configure Tavily, Exa, AnySearch and save
	st.OpenSheet(app.SheetSearch)
	st.SearchEnabledDrafts[ai.SearchTavily] = true
	st.SearchKeyDrafts[ai.SearchTavily] = "dummy-tavily-key"
	st.SearchEnabledDrafts[ai.SearchExa] = true
	st.SearchKeyDrafts[ai.SearchExa] = "dummy-exa-key"
	st.SearchEnabledDrafts[ai.SearchAnySearch] = true
	st.SearchKeyDrafts[ai.SearchAnySearch] = "dummy-anysearch-key"
	st.SaveSearchConfig()

	if st.SearchReadyCount() != 4 {
		t.Fatalf("expected 4 ready providers (Parallel + Tavily + Exa + AnySearch), got %d", st.SearchReadyCount())
	}

	// 3. Verify Search Sheet renders cleanly with active badges & labeled inputs
	st.OpenSheet(app.SheetSearch)
	tt := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	tt.Frame()
	if !tt.HasText("Tavily") || !tt.HasText("Exa") || !tt.HasText("AnySearch") {
		t.Fatalf("expected Search API sheet to render Tavily, Exa, and AnySearch")
	}
	st.ActiveSheet = app.SheetNone

	// 4. Reload a brand-new State from the same SQLite DB -> toggles AND keys must persist!
	reloaded := app.NewState(repo, false)
	if reloaded.SearchReadyCount() != 4 {
		t.Fatalf("expected reloaded state to persist 4 ready search providers, got %d", reloaded.SearchReadyCount())
	}
	wantEnabled := map[ai.SearchProviderID]bool{
		ai.SearchParallel:  true,
		ai.SearchDeepSeek:  false,
		ai.SearchTavily:    true,
		ai.SearchBocha:     false,
		ai.SearchExa:       true,
		ai.SearchAnySearch: true,
	}
	for _, sp := range reloaded.SearchProviders {
		if sp.Enabled != wantEnabled[sp.ID] {
			t.Fatalf("provider %s persisted Enabled=%v, want %v", sp.ID, sp.Enabled, wantEnabled[sp.ID])
		}
	}
	if k, _ := reloaded.Creds.Read(storage.CredTavily); k != "dummy-tavily-key" {
		t.Fatalf("expected persisted Tavily key, got %q", k)
	}
	if k, _ := reloaded.Creds.Read(storage.CredExa); k != "dummy-exa-key" {
		t.Fatalf("expected persisted Exa key, got %q", k)
	}
	if k, _ := reloaded.Creds.Read(storage.CredAnySearch); k != "dummy-anysearch-key" {
		t.Fatalf("expected persisted AnySearch key, got %q", k)
	}
}

func TestAIChatScrollSelectionContextMenuAndLogo(t *testing.T) {
	st := app.NewState(nil, false)
	var copied string
	st.OnCopyClipboard = func(text string) { copied = text }
	st.ActiveTab = app.TabAI

	tt := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	tt.Frame()

	// 1. Send a new message on long demo conversation -> must pin scroll to bottom (MaxY)
	st.ComposerText = "测试自动滚动与右键复制消息"
	st.SendAIMessage()
	tt.Frame()
	tt.Frame()
	if st.AIChatScroll.MaxY > 0 && st.AIChatScroll.Y < st.AIChatScroll.MaxY-2 {
		t.Fatalf("expected AI chat scroll to auto-scroll to bottom on send: Y=%.1f MaxY=%.1f", st.AIChatScroll.Y, st.AIChatScroll.MaxY)
	}

	// 2. Right-click user message bubble -> opens Portfolix context menu with "复制消息"
	rect, ok := tt.Find("测试自动滚动与右键复制消息")
	if !ok {
		t.Fatalf("expected newly sent user message visible in viewport after auto-scroll")
	}
	tt.RightClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	tt.Frame()
	if !tt.HasText("我的提问") || !tt.HasText("复制消息") {
		t.Fatalf("expected user message right-click menu with 我的提问 / 复制消息")
	}
	if err := tt.Click("复制消息"); err != nil {
		t.Fatalf("clicking 复制消息 failed: %v", err)
	}
	tt.Frame()
	if copied != "测试自动滚动与右键复制消息" {
		t.Fatalf("expected clipboard to contain user message, got %q", copied)
	}

	// 3. Right-click Agent reply -> opens Portfolix context menu with "复制全部内容" and "重新生成"
	aiRect, ok := tt.Find("尚未配置 DeepSeek API Key，暂时无法发起实时模型推演。请点击「设置 → AI 投研 → DeepSeek API」完成配置并验证后重试。")
	if !ok {
		t.Fatalf("expected Agent reply visible in viewport")
	}
	tt.RightClickAt(aiRect.X+aiRect.W/2, aiRect.Y+aiRect.H/2)
	tt.Frame()
	if !tt.HasText("复制全部内容") || !tt.HasText("重新生成") {
		t.Fatalf("expected Agent message right-click menu with 复制全部内容 / 重新生成")
	}
	if err := tt.Click("复制全部内容"); err != nil {
		t.Fatalf("clicking 复制全部内容 failed: %v", err)
	}
	tt.Frame()
	if !strings.Contains(copied, "尚未配置 DeepSeek API Key") {
		t.Fatalf("expected clipboard to contain Agent reply, got %q", copied)
	}

	// 4. Verify Settings About renders crisp SVG PortfolixLogo cleanly
	st.SettingsPane = app.SettingsAbout
	ttSet := ui.NewTester(func(c *ui.Context) { views.SettingsWindowView(c, st) }, 820, 600)
	ttSet.Frame()
	if !ttSet.HasText("Portfolix") || !ttSet.HasText("Version 0.2.0") {
		t.Fatalf("expected Settings About card to render cleanly")
	}

	// 5. Verify Design-Spec inline .ai-cite-link pills ([1], [2]) render inline WITHOUT extra "[1] nasdaq.com" chip rows
	st2 := app.NewState(nil, false)
	var openedURL string
	st2.OnOpenExternalURL = func(u string) { openedURL = u }
	st2.ActiveTab = app.TabAI
	st2.AIChatScroll.Y = 99999
	ttCite := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st2) }, 1120, 760)
	ttCite.Frame()
	saveSnap(t, ttCite, os.Getenv("PORTFOLIX_SNAP_DIR"), "03b-ai-inline-citations.png")
	if ttCite.HasText("[1] nasdaq.com") || ttCite.HasText("[2] federalreserve.gov") {
		t.Fatalf("inline citations must follow Design Spec .ai-cite-link ([1]), NOT duplicate domain chip rows below paragraphs")
	}
	if err := ttCite.Click("[1]"); err != nil {
		t.Fatalf("expected inline clickable [1] citation pill: %v", err)
	}
	ttCite.Frame()
	if !strings.Contains(openedURL, "nasdaq.com") {
		t.Fatalf("expected clicking inline [1] to open nasdaq.com URL, got %q", openedURL)
	}
}

func TestAIComposerPillAlignmentAndMessageLaunchMotion(t *testing.T) {
	// 1. Pixel-verify vertical optical centering of composer dropdown pills ("deepseek-reasoner", "联网研究")
	// and Send button ("发送") in both Light and Dark themes.
	for _, tc := range []struct {
		name string
		app  domain.AppearanceMode
	}{
		{"light", domain.AppearanceLight},
		{"dark", domain.AppearanceDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := app.NewState(nil, false)
			st.Appearance = tc.app
			st.ActiveTab = app.TabAI
			st.AICfg.Model = "deepseek-reasoner"
			st.AICfg.Mode = ai.ModeWebResearch
			st.ComposerText = "hello"

			tt := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
			tt.Frame()
			img := tt.Image()

			pxDist := func(x1, y1, x2, y2 int) int {
				r1, g1, b1, _ := img.At(x1, y1).RGBA()
				r2, g2, b2, _ := img.At(x2, y2).RGBA()
				d := func(a, b uint32) int {
					v := int(a>>8) - int(b>>8)
					if v < 0 {
						return -v
					}
					return v
				}
				return d(r1, r2) + d(g1, g2) + d(b1, b2)
			}

			for _, label := range []string{"deepseek-reasoner", "联网研究", "发送"} {
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("could not find %q in composer", label)
				}
				// Sample outer card background 4px above the 28px pill center
				cy := int(r.Y + r.H/2)
				cx := int(r.X + r.W/2)
				cardY := cy - 20
				// Find exact painted pill top & bottom at x = cx
				pillTop, pillBot := -1, -1
				for y := cy - 18; y <= cy + 18; y++ {
					if pxDist(cx, y, cx, cardY) > 6 {
						if pillTop == -1 {
							pillTop = y
						}
						pillBot = y
					}
				}
				if pillTop == -1 || pillBot-pillTop+1 < 27 {
					t.Fatalf("%s (%s): expected full 28px pill height, got [%d..%d] (h=%d)", tc.name, label, pillTop, pillBot, pillBot-pillTop+1)
				}
				// Sample pill background just inside top of pill (pillTop+2)
				bgY := pillTop + 2
				gTop, gBot := 9999, -1
				for x := int(r.X); x < int(r.X+r.W); x++ {
					for y := pillTop + 1; y < pillBot; y++ {
						if pxDist(x, y, cx, bgY) > 40 {
							if y < gTop {
								gTop = y
							}
							if y > gBot {
								gBot = y
							}
						}
					}
				}
				topGap := gTop - pillTop
				botGap := pillBot - gBot
				diff := topGap - botGap
				t.Logf("[%s] %q: pill=[%d..%d] (h=%d) glyph=[%d..%d] topGap=%d botGap=%d diff=%+d",
					tc.name, label, pillTop, pillBot, pillBot-pillTop+1, gTop, gBot, topGap, botGap, diff)
				if diff < -1 || diff > 1 {
					t.Fatalf("[%s] %q vertical centering out of tolerance: topGap=%d botGap=%d (diff=%+d)",
						tc.name, label, topGap, botGap, diff)
				}
			}
		})
	}

	// 2. Verify Design-Spec message launch micro-animation lifecycle (standard motion & reduced motion)
	st := app.NewState(nil, false)
	st.ActiveTab = app.TabAI
	st.ReducedMotion = false
	tt := ui.NewTester(func(c *ui.Context) { views.MainWindowView(c, st) }, 1120, 760)
	tt.Frame()

	// Historical messages on load must NOT trigger launch animation
	if st.LastLaunchedUserMsgID != "" || st.LastLaunchedAIMsgID != "" {
		t.Fatalf("expected no launch animation IDs before sending a message")
	}

	st.ComposerText = "验证发送消息微动效"
	st.SendAIMessage()
	if st.LastLaunchedUserMsgID == "" || st.LastLaunchedAIMsgID == "" {
		t.Fatalf("expected SendAIMessage to arm LastLaunchedUserMsgID & LastLaunchedAIMsgID")
	}

	// Frame 0 anchors LastLaunchAt lazily to c.Now() and keeps animation active
	tt.Frame()
	if st.LastLaunchAt.IsZero() {
		t.Fatalf("expected first render frame to anchor LastLaunchAt")
	}
	if st.LastLaunchedUserMsgID == "" || st.LastLaunchedAIMsgID == "" {
		t.Fatalf("expected launch animation still active at t=0")
	}

	// Mid-flight (t=100ms < 210ms): both user and AI launch animations still active
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if st.LastLaunchedUserMsgID == "" || st.LastLaunchedAIMsgID == "" {
		t.Fatalf("expected launch animation still in-flight at t=100ms")
	}

	// Settled (t=280ms > 245ms): both launch IDs clear automatically
	tt.Advance(180 * time.Millisecond)
	tt.Frame()
	if st.LastLaunchedUserMsgID != "" || st.LastLaunchedAIMsgID != "" {
		t.Fatalf("expected launch animations to settle and clear by t=280ms (user=%q ai=%q)", st.LastLaunchedUserMsgID, st.LastLaunchedAIMsgID)
	}

	// Reduced motion settles cleanly within 150ms without displacement
	st.ReducedMotion = true
	st.ComposerText = "验证减弱动态效果"
	st.SendAIMessage()
	tt.Frame()
	if st.LastLaunchedUserMsgID == "" {
		t.Fatalf("expected reduced motion fade active at t=0")
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if st.LastLaunchedUserMsgID != "" || st.LastLaunchedAIMsgID != "" {
		t.Fatalf("expected reduced motion fade to settle by t=150ms")
	}

	// Clearing / switching topics cancels any active launch animation
	st.ComposerText = "测试切换取消动效"
	st.SendAIMessage()
	st.ClearAIMessageLaunch()
	if st.LastLaunchedUserMsgID != "" || st.LastLaunchedAIMsgID != "" {
		t.Fatalf("expected ClearAIMessageLaunch to reset launch IDs")
	}
}

func TestLegacyPreferenceMigrationAndUpdaterSettingsUI(t *testing.T) {
	// 1. Verify v0.1.x legacy SQLite app_settings keys transparently migrate to v0.2.0 ui.* keys
	dir := t.TempDir()
	repo, err := storage.Open(filepath.Join(dir, "legacy_v0115.sqlite"))
	if err != nil {
		t.Fatalf("storage.Open failed: %v", err)
	}
	defer repo.Close()

	_ = repo.SetSetting("appearance_mode", "深色")
	_ = repo.SetSetting("app_language", "English")
	_ = repo.SetSetting("display_currency", "USD")
	_ = repo.SetSetting("performance_color_scheme", "green_up_red_down")

	st := app.NewState(repo, false)
	if st.Appearance != domain.AppearanceDark {
		t.Fatalf("expected migrated AppearanceDark, got %q", st.Appearance)
	}
	if st.Language != domain.LangEN {
		t.Fatalf("expected migrated LangEN, got %q", st.Language)
	}
	if st.Currency != domain.CurrencyUSD {
		t.Fatalf("expected migrated CurrencyUSD, got %q", st.Currency)
	}
	if st.PnLStyle != theme.PnLGreenUp {
		t.Fatalf("expected migrated PnLGreenUp, got %q", st.PnLStyle)
	}
	// Verify new ui.* keys were persisted back cleanly
	if v, ok, _ := repo.GetSetting("ui.pnl_style"); !ok || v != string(theme.PnLGreenUp) {
		t.Fatalf("expected persisted ui.pnl_style=%q, got ok=%v v=%q", theme.PnLGreenUp, ok, v)
	}

	// 2. Verify Settings -> About updater lifecycle UI states (available -> installing -> relaunch)
	st.Language = domain.LangZH
	st.SettingsPane = app.SettingsAbout
	st.UpdateAvailableVersion = "0.2.1"
	st.UpdateAvailableNotes = "修复若干体验细节并优化行情同步速度。"
	st.UpdateStatusLabel = "发现新版本 v0.2.1，可立即下载安装"
	var installTriggered, relaunchTriggered bool
	st.OnInstallUpdate = func() { installTriggered = true }
	st.OnRelaunchApp = func() { relaunchTriggered = true }

	tt := ui.NewTester(func(c *ui.Context) { views.SettingsWindowView(c, st) }, 820, 600)
	tt.Frame()
	if !tt.HasText("v0.2.1 更新摘要") || !tt.HasText("下载并安装 v0.2.1") {
		t.Fatalf("expected About updater card to show v0.2.1 release notes and install CTA")
	}
	if err := tt.Click("下载并安装 v0.2.1"); err != nil {
		t.Fatalf("clicking install CTA failed: %v", err)
	}
	if !installTriggered {
		t.Fatalf("expected OnInstallUpdate callback to fire")
	}

	// Downloading state
	st.UpdateInstalling = true
	st.UpdateDownloadPct = 0.62
	tt.Frame()
	if !tt.HasText("正在下载 62%…") {
		t.Fatalf("expected downloading progress button label")
	}

	// Ready to relaunch state
	st.UpdateInstalling = false
	st.UpdateReadyToRelaunch = true
	st.UpdateStatusLabel = "v0.2.1 已安装就绪，重启 Portfolix 即可生效"
	tt.Frame()
	if err := tt.Click("立即重启以完成更新"); err != nil {
		t.Fatalf("clicking relaunch CTA failed: %v", err)
	}
	if !relaunchTriggered {
		t.Fatalf("expected OnRelaunchApp callback to fire")
	}
}

func TestLaunchPriceRefreshParity(t *testing.T) {
	dir := t.TempDir()
	repo, err := storage.Open(filepath.Join(dir, "launch_refresh.sqlite"))
	if err != nil {
		t.Fatalf("storage.Open failed: %v", err)
	}
	defer repo.Close()

	// Seed one auto-quoted position (AAPL) directly
	now := time.Now()
	pos := domain.Position{
		ID:            "pos-aapl-launch",
		Name:          "Apple",
		Symbol:        "AAPL",
		Category:      domain.CategoryUSStock,
		QuoteCurrency: domain.CurrencyUSD,
		Quantity:      decimal.NewFromInt(10),
		AverageCost:   decimal.NewFromInt(200),
		TotalCost:     decimal.NewFromInt(2000),
		LatestPrice:   decimal.NewFromInt(210),
	}
	if err := repo.UpsertPosition(pos, now); err != nil {
		t.Fatalf("UpsertPosition failed: %v", err)
	}

	// 1. Demo Mode must skip launch refresh
	st := app.NewState(repo, false)
	st.ToggleDemoMode(true)
	if st.RefreshPricesOnLaunchIfNeeded() {
		t.Fatalf("expected launch refresh to skip in Demo Mode")
	}
	st.ToggleDemoMode(false)

	// 2. PORTFOLIX_SKIP_LAUNCH_REFRESH=1 must skip launch refresh
	t.Setenv("PORTFOLIX_SKIP_LAUNCH_REFRESH", "1")
	if st.RefreshPricesOnLaunchIfNeeded() {
		t.Fatalf("expected launch refresh to skip when PORTFOLIX_SKIP_LAUNCH_REFRESH=1")
	}
	t.Setenv("PORTFOLIX_SKIP_LAUNCH_REFRESH", "")

	// 3. Independent of background AutoQuote=false: fresh launch triggers exactly once
	st.AutoQuote = false
	if !st.RefreshPricesOnLaunchIfNeeded() {
		t.Fatalf("expected fresh launch refresh to trigger even when AutoQuote=false")
	}
	// Idempotent within the same process (e.g., hiding and reopening main window must not retrigger)
	if st.RefreshPricesOnLaunchIfNeeded() {
		t.Fatalf("expected second launch refresh call in same process to be a no-op")
	}
	// Wait briefly for offline background goroutine to finish cleanly before TempDir cleanup
	deadline := time.Now().Add(2 * time.Second)
	for st.Refreshing && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
}
