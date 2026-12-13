package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/S4kur4/Portfolix/internal/ai"
	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/i18n"
	"github.com/S4kur4/Portfolix/internal/market"
	"github.com/S4kur4/Portfolix/internal/storage"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/S4kur4/Portfolix/internal/ui/charts"
	"github.com/S4kur4/Portfolix/internal/ui/components"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// MainTab identifies the 4 top-level pages in the Unified Toolbar.
type MainTab string

const (
	TabOverview  MainTab = "overview"
	TabPositions MainTab = "positions"
	TabAI        MainTab = "ai"
	TabRisk      MainTab = "risk"
)

// SettingsPane identifies the 6 sections of the standalone Settings window (⌘,).
type SettingsPane string

const (
	SettingsDisplay SettingsPane = "display"
	SettingsQuotes  SettingsPane = "quotes"
	SettingsAI      SettingsPane = "ai"
	SettingsMCP     SettingsPane = "mcp"
	SettingsData    SettingsPane = "data"
	SettingsAbout   SettingsPane = "about"
)

// SheetID identifies all 15 modal sheets and confirmation flows in Portfolix v0.2.0.
type SheetID string

const (
	SheetNone           SheetID = ""
	SheetEditor         SheetID = "editor"
	SheetTrade          SheetID = "trade"
	SheetReconcile      SheetID = "reconcile"
	SheetOpeningBalance SheetID = "openingBalance"
	SheetCashOut        SheetID = "cashout"
	SheetDetail         SheetID = "detail"
	SheetLLM            SheetID = "llm"
	SheetSearch         SheetID = "search"
	SheetMemory         SheetID = "memory"
	SheetPersona        SheetID = "persona"
	SheetMCPConfirm     SheetID = "mcpConfirm"
	SheetDisableMemory  SheetID = "disableMemory"
	SheetDemoIntercept  SheetID = "demoIntercept"
	SheetImportConfirm  SheetID = "importConfirm"
	SheetUnsavedRisk    SheetID = "unsavedRisk"
)

// ActivityItem is a unified row shown in the Holdings -> Activity sub-tab.
type ActivityItem struct {
	ID         string
	DetailType string // trade | reconcile | closure | opening
	Time       string
	TypeLabel  string
	AssetName  string
	Quantity   string
	Price      string
	Amount     string
	Source     string
	UndoHint   string
	Rows       [][2]string
}

// State is the single source of truth shared by MainWindow and SettingsWindow.
type State struct {
	Repo   *storage.Repository
	Creds  *storage.CredentialStore
	Market *market.Adapter
	Agent  *ai.Agent

	// Platform callbacks wired by cmd/portfolix
	UpdateUI           func(fn func())
	OnStateChanged     func()
	OnOpenSettings     func()
	OnCloseSettings    func()
	OnOpenMainWindow   func()
	OnOpenExternalURL  func(url string)
	OnCopyClipboard    func(text string)
	OnPickSaveBackup   func() (string, error)
	OnPickOpenBackup   func() (string, error)
	OnCheckUpdates     func()
	OnInstallUpdate    func()
	OnRelaunchApp      func()
	OnSyncLoginItem    func(enabled bool)
	OnToggleVoiceInput func()
	OnStopVoiceInput   func()

	// Display & Preferences
	Appearance    domain.AppearanceMode
	SystemDark    bool
	Language      domain.AppLanguage
	Currency      domain.DisplayCurrency
	PnLStyle      theme.PnLStyle
	Palette       theme.PaletteID
	Texture       bool
	ReducedMotion bool
	DemoMode      bool
	AutoQuote     bool
	QuoteFreqIdx  int

	// Navigation
	ActiveTab           MainTab
	PendingTabAfterSave MainTab
	SettingsPane        SettingsPane
	ActiveSheet         SheetID
	ToastMessage   string
	ToastUntil     time.Time
	DemoToastMsg   string
	DemoToastUntil time.Time
	CopiedKey      string
	CopiedUntil    time.Time

	// Overview state
	Range          analytics.PerformanceRange
	CalMode        string // bar | cal
	CalMonthIdx    int
	CloudMode      string // today | dist
	OvPosSort      string // valCNY | totalPct | todayCNY
	HeroChartState *charts.HeroChartState
	Spark30State   *charts.Sparkline30DState
	CalChartState  *charts.ProfitCalendarState
	TreemapState   *charts.TreemapState
	Refreshing        bool
	RefreshLabel      string
	launchRefreshDone bool

	// Holdings state
	PosSub          string // list | activity
	PosFilter       string // all | cn | b | hk | us | fund | crypto | cash
	PosQuery        string
	PosSortKey      string
	PosSortDesc     bool
	SelectedPosID   string
	PosCtxMenuPosID string // R6-N3: right-click context menu target holding ID
	PosCtxMenuX     float32
	PosCtxMenuY     float32

	// Ledger Data (live or demo)
	Positions       []domain.Position
	Snapshots       []domain.PortfolioSnapshot
	DailyProfits    []domain.DailyProfitPoint
	Trades          []domain.TradeRecord
	Closures        []domain.ClosureRecord
	Openings        []domain.OpeningBalanceRecord
	Reconciliations []domain.ReconciliationRecord

	// Risk Profile state
	RiskProfile     domain.RiskProfile
	RiskDraft       domain.RiskProfile
	RiskDirty       bool
	RiskSavedToast  bool
	RiskPresetOpen  bool
	RiskGoalOpen    bool
	RiskHorizonOpen bool
	RiskExpOpen     bool
	RiskCadenceOpen bool

	// AI Insights state
	AICfg             ai.Config
	SearchProviders   []ai.SearchProviderConfig
	Topics            []ai.ChatTopic
	ActiveTopicID     string
	ComposerText      string
	AIStreaming       bool
	AICancel          context.CancelFunc
	HistoryOpen       bool
	ModelOpen         bool
	ModeOpen          bool
	ClearConfirm      bool
	ExpandedSteps     map[string]bool
	ExpandedSources   map[string]bool
	UnifiedMemory     string
	MemoryUpdatedAt   string
	VoiceRecording    bool
	VoiceElapsedSec   int
	VoiceLevel        float32
	VoiceBaseDraft    string
	StyleDropdownOpen bool
	RetDropdownOpen   bool
	AIChatScroll          ui.ScrollState
	AIScrollPinFrames     int
	LastLaunchedUserMsgID string
	LastLaunchedAIMsgID   string
	LastLaunchAt          time.Time
	AICtxMenuMsgID        string
	AICtxMenuIsUser   bool
	AICtxMenuX        float32
	AICtxMenuY        float32
	AICtxMenuSelText  string
	AICtxMenuCopyText string
	HoveredCiteKey    string

	// MCP state
	MCPEnabled        bool
	MCPClientIdx      int
	MCPRefKind        int // 0 = config, 1 = command
	MCPDropdownOpen        bool
	QuoteFreqOpen          bool
	UpdateStatusLabel      string
	UpdateChecking         bool
	UpdateInstalling       bool
	UpdateReadyToRelaunch  bool
	UpdateAvailableVersion string
	UpdateAvailableNotes   string
	UpdateDownloadPct      float32

	// Overview viewport size cache (triggers immediate settle frame on resize)
	LastOvW float32
	LastOvH float32

	// Restrained sheet validation state (§10.9 S-3: pinned top banner + per-field error ring & '!')
	SheetFieldErrors      map[string]string
	SheetActiveErrorField string

	// Sheet Drafts (all 15 sheets)
	EditorEditID      string // legacy alias kept for compatibility; EditorTargetID drives add/increase mode
	EditorTargetID    string // "" = 新资产, non-empty = existing position ID for 增持 (§10.12 NEW-3)
	EditorTargetOpen  bool
	EditorCat         domain.AssetCategory
	EditorCurrency    domain.DisplayCurrency
	EditorAutoLocked  bool // true after selecting a market search candidate; unlocked via "改为手动填写"
	EditorName        string
	EditorSymbol      string
	EditorCostMode    int // 0 = total cost, 1 = unit cost
	EditorQty         string
	EditorCost        string
	EditorTime        string
	EditorTimePicker  components.DateTimePickerState
	EditorFees        string
	EditorFundingID   string // "" = 外部资金（不扣减现金）, or matching-currency cash holding ID
	EditorFundingOpen bool
	EditorManual      bool
	EditorManualPrice string
	EditorCandidates     []market.AssetCandidate
	EditorSearchSeq      uint64
	EditorSearchDebounce time.Duration
	EditorError          string

	// Lossless round-trip cache for toggling Total Cost <-> Unit Cost before user edits inputs.
	editorCostCacheQty  string
	editorCostCacheFrom string
	editorCostCacheTo   string
	editorCostCacheMode int // mode of editorCostCacheTo (-1 when invalid)

	TradePosID       string
	TradeAssetOpen   bool
	TradeQty         string
	TradePrice       string
	TradeFees        string
	TradeNetProceeds string
	TradeDepositID   string // "" = 不入现金账户, matching-currency cash ID, or "__create__"
	TradeDestIdx     int    // kept for backwards-compatible tests (1 = credit matching cash)
	TradeDestOpen    bool
	TradeTime        string
	TradeTimePicker  components.DateTimePickerState
	TradeError       string

	ReconPosID         string
	ReconAssetOpen     bool
	ReconActualQty     string
	ReconCostKnown     bool // true = 已核对, false = 暂不确定
	ReconCostMode      int  // 0 = total cost, 1 = unit cost
	ReconCost          string
	ReconCostStatusIdx int // legacy mirror
	ReconCostOpen      bool
	ReconReasonIdx     int
	ReconReasonOpen    bool
	ReconNote          string
	ReconZeroArmed     bool
	ReconError         string

	OpeningQty        string
	OpeningCost       string
	OpeningTime       string
	OpeningStatusIdx  int
	OpeningStatusOpen bool

	CashOutPosID      string
	CashOutAssetOpen  bool
	CashOutAmount     string
	CashOutTime       string
	CashOutTimePicker components.DateTimePickerState
	CashOutError      string

	DetailItem         ActivityItem
	DetailUndoArmed    bool

	LLMModelIdx        int
	LLMModelOpen       bool
	LLMKeyDraft        string
	LLMKeyRevealed     bool
	LLMStatusMsg       string
	LLMModelsLoading   bool
	AvailableModels    []string

	SearchEnabledDrafts map[ai.SearchProviderID]bool
	SearchKeyDrafts     map[ai.SearchProviderID]string
	SearchKeyRevealed   map[ai.SearchProviderID]bool

	MemoryDraft        string
	PersonaDraft       string

	PendingImportPath    string
	PendingImportPayload *storage.BackupPayload
	PendingImportSummary storage.BackupSummary
}

// NewState initializes Portfolix v0.2.0 state from SQLite (or Demo Mode on fresh empty install).
func NewState(repo *storage.Repository, useKeychain bool) *State {
	now := time.Now()
	st := &State{
		Repo:              repo,
		Creds:             storage.NewCredentialStore(repo, useKeychain),
		Market:            market.NewAdapter(),
		Agent:             ai.NewAgent(nil, nil),
		Appearance:        domain.AppearanceDark,
		SystemDark:        true,
		Language:          domain.LangZH,
		Currency:          domain.CurrencyCNY,
		PnLStyle:          theme.PnLRedUp,
		Palette:           theme.PaletteAmethyst,
		Texture:           true,
		ReducedMotion:     false,
		AutoQuote:         true,
		QuoteFreqIdx:      4, // 4 小时
		ActiveTab:         TabOverview,
		SettingsPane:      SettingsDisplay,
		Range:             analytics.RangeAll,
		CalMode:           "bar",
		CloudMode:         "today",
		OvPosSort:         "valCNY",
		HeroChartState:    charts.NewHeroChartState(),
		Spark30State:      &charts.Sparkline30DState{HoverIndex: -1},
		CalChartState:     &charts.ProfitCalendarState{},
		TreemapState:      &charts.TreemapState{},
		RefreshLabel:      "3 分钟前",
		PosSub:            "list",
		PosFilter:         "all",
		PosSortKey:        "valCNY",
		PosSortDesc:       true,
		AICfg:                ai.DefaultConfig(),
		AvailableModels:      append([]string(nil), ai.DeepSeekModels...),
		SearchProviders:      ai.DefaultSearchProviders(),
		ExpandedSteps:     make(map[string]bool),
		ExpandedSources:   make(map[string]bool),
		SearchEnabledDrafts:  make(map[ai.SearchProviderID]bool),
		SearchKeyDrafts:      make(map[ai.SearchProviderID]string),
		SearchKeyRevealed:    make(map[ai.SearchProviderID]bool),
		UpdateStatusLabel:    "当前已是最新版本",
		EditorSearchDebounce: 400 * time.Millisecond,
	}

	st.loadPreferencesAndData(now)
	return st
}

func (s *State) IsDark() bool {
	switch s.Appearance {
	case domain.AppearanceLight:
		return false
	case domain.AppearanceDark:
		return true
	default:
		return s.SystemDark
	}
}

func (s *State) Tokens() theme.Tokens {
	return theme.Resolve(s.Palette, s.IsDark(), s.PnLStyle, s.Texture)
}

func (s *State) NotifyChanged() {
	if s.OnStateChanged != nil {
		s.OnStateChanged()
	}
}

func (s *State) ShowToast(msg string) {
	s.ToastMessage = msg
	s.ToastUntil = time.Now().Add(3200 * time.Millisecond)
	s.NotifyChanged()
}

func (s *State) ShowDemoToast(msg string) {
	s.DemoToastMsg = msg
	s.DemoToastUntil = time.Now().Add(3200 * time.Millisecond)
	s.NotifyChanged()
}

// ClearSheetErrors resets all per-field validation errors on the active modal sheet.
func (s *State) ClearSheetErrors() {
	s.SheetFieldErrors = nil
	s.SheetActiveErrorField = ""
	s.EditorError = ""
	s.TradeError = ""
	s.ReconError = ""
	s.CashOutError = ""
}

// SetSheetFieldError records a validation reason for a specific field key.
func (s *State) SetSheetFieldError(key, msg string) {
	if s.SheetFieldErrors == nil {
		s.SheetFieldErrors = make(map[string]string)
	}
	if msg == "" {
		delete(s.SheetFieldErrors, key)
		return
	}
	s.SheetFieldErrors[key] = msg
}

// ValidateSheetField re-validates a single field live during editing so its red ring and '!' clear immediately once valid.
func (s *State) ValidateSheetField(key string) {
	if len(s.SheetFieldErrors) == 0 {
		return
	}
	if _, tracked := s.SheetFieldErrors[key]; !tracked {
		return
	}
	var msg string
	switch key {
	case "ed-name":
		msg = validateNameField("资产名称", s.EditorName)
	case "ed-sym":
		msg = validateSymbolField("资产代码", s.EditorSymbol)
	case "ed-qty":
		lbl := "持有份额"
		if s.EditorCat == domain.CategoryCash {
			lbl = "存入金额"
		} else if s.EditorTargetID != "" {
			lbl = "增持份额"
		}
		msg = validatePositiveNumField(lbl, s.EditorQty, nil)
	case "ed-cost":
		lbl := "总成本"
		if s.EditorTargetID != "" {
			lbl = "增持单价"
		} else if s.EditorCostMode == 1 {
			lbl = "成本价"
		} else if s.EditorCat == domain.CategoryCash {
			lbl = "确认金额"
		}
		msg = validateNonNegNumField(lbl, s.EditorCost)
	case "ed-fees":
		msg = validateOptionalNonNegNumField("手续费", s.EditorFees)
	case "tr-qty":
		var maxPtr *decimal.Decimal
		if p := s.TradeTargetPosition(); p != nil {
			q := p.Quantity
			maxPtr = &q
		}
		msg = validatePositiveNumField("卖出份额", s.TradeQty, maxPtr)
	case "tr-price":
		msg = validateNonNegNumField("成交均价", s.TradePrice)
	case "tr-fees":
		msg = validateOptionalNonNegNumField("手续费", s.TradeFees)
	case "tr-net":
		msg = validateNonNegNumField("实际到账", s.TradeNetProceeds)
	case "rc-qty":
		lbl := "实际份额"
		if p := s.ReconcileTargetPosition(); p != nil && p.Category == domain.CategoryCash {
			lbl = "实际余额"
		}
		msg = validateNonNegNumField(lbl, s.ReconActualQty)
	case "rc-cost":
		if s.ReconCostKnown {
			lbl := "实际总成本"
			if s.ReconCostMode == 1 {
				lbl = "实际成本价"
			}
			msg = validateNonNegNumField(lbl, s.ReconCost)
		}
	case "ob-qty":
		msg = validatePositiveNumField("期初份额", s.OpeningQty, nil)
	case "ob-cost":
		msg = validateNonNegNumField("期初总成本", s.OpeningCost)
	case "co-amt":
		var maxPtr *decimal.Decimal
		if p := s.CashOutTargetPosition(); p != nil {
			q := p.Quantity
			maxPtr = &q
		}
		msg = validatePositiveNumField("转出金额", s.CashOutAmount, maxPtr)
	}
	s.SetSheetFieldError(key, msg)
	if msg != "" {
		s.SheetActiveErrorField = key
	}
}

func validateNameField(label, raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "请输入" + label
	}
	if strings.ContainsAny(v, "@#$%^&*<>~={}|\\`") {
		return label + "不能包含特殊字符"
	}
	return ""
}

func validateSymbolField(label, raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "请输入" + label
	}
	for _, r := range v {
		ok := (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' || r == '/'
		if !ok {
			return label + "仅支持字母、数字及 . - _ /"
		}
	}
	return ""
}

func validatePositiveNumField(label, raw string, maxVal *decimal.Decimal) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "请输入" + label
	}
	d, ok := domain.ParseDecimal(v)
	if !ok {
		return label + "需为有效数字"
	}
	if !d.IsPositive() {
		return label + "必须大于 0"
	}
	if maxVal != nil && d.GreaterThan(*maxVal) {
		return fmt.Sprintf("%s不能超过 %s", label, maxVal.String())
	}
	return ""
}

func validateNonNegNumField(label, raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "请输入" + label
	}
	d, ok := domain.ParseDecimal(v)
	if !ok {
		return label + "需为有效数字"
	}
	if d.IsNegative() {
		return label + "不能为负数"
	}
	return ""
}

func validateOptionalNonNegNumField(label, raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return ""
	}
	d, ok := domain.ParseDecimal(v)
	if !ok {
		return label + "需为有效数字"
	}
	if d.IsNegative() {
		return label + "不能为负数"
	}
	return ""
}

func (s *State) MarkCopied(key string) {
	s.CopiedKey = key
	s.CopiedUntil = time.Now().Add(1500 * time.Millisecond)
	s.NotifyChanged()
}

func (s *State) IsCopied(key string, now time.Time) bool {
	return s.CopiedKey == key && now.Before(s.CopiedUntil)
}

func (s *State) loadPreferencesAndData(now time.Time) {
	if s.Repo != nil {
		if v, ok, _ := s.Repo.GetSetting("ui.palette"); ok && v != "" {
			s.Palette = theme.PaletteID(v)
		}
		if v, ok, _ := s.Repo.GetSetting("ui.appearance"); ok && v != "" {
			s.Appearance = domain.AppearanceMode(v)
		} else if leg, ok, _ := s.Repo.GetSetting("appearance_mode"); ok && leg != "" {
			s.Appearance = domain.AppearanceMode(leg)
			_ = s.Repo.SetSetting("ui.appearance", string(s.Appearance))
		}
		if v, ok, _ := s.Repo.GetSetting("ui.language"); ok && v != "" {
			s.Language = domain.AppLanguage(v)
		} else if leg, ok, _ := s.Repo.GetSetting("app_language"); ok && leg != "" {
			s.Language = domain.AppLanguage(leg)
			_ = s.Repo.SetSetting("ui.language", string(s.Language))
		}
		if v, ok, _ := s.Repo.GetSetting("ui.currency"); ok && v != "" {
			s.Currency = domain.DisplayCurrency(v)
		} else if leg, ok, _ := s.Repo.GetSetting("display_currency"); ok && leg != "" {
			s.Currency = domain.DisplayCurrency(leg)
			_ = s.Repo.SetSetting("ui.currency", string(s.Currency))
		}
		if v, ok, _ := s.Repo.GetSetting("ui.pnl_style"); ok && v != "" {
			s.PnLStyle = theme.PnLStyle(v)
		} else if leg, ok, _ := s.Repo.GetSetting("performance_color_scheme"); ok && leg != "" {
			switch leg {
			case "green_up_red_down":
				s.PnLStyle = theme.PnLGreenUp
			case "red_up_green_down":
				s.PnLStyle = theme.PnLRedUp
			}
			_ = s.Repo.SetSetting("ui.pnl_style", string(s.PnLStyle))
		}
		if v, ok, _ := s.Repo.GetSetting("ui.texture"); ok {
			s.Texture = v != "false"
		}
		if v, ok, _ := s.Repo.GetSetting("ui.reduced_motion"); ok {
			s.ReducedMotion = v == "true"
		}
		if v, ok, _ := s.Repo.GetSetting(core.AutoUpdateEnabledSettingKey); ok {
			s.AutoQuote = v != "false"
		}
		if v, ok, _ := s.Repo.GetSetting(core.AutoUpdateFrequencySettingKey); ok {
			for i, f := range core.QuoteFrequencies {
				if f == v {
					s.QuoteFreqIdx = i
					break
				}
			}
		}
		if v, ok, _ := s.Repo.GetSetting(core.MCPAccessSettingKey); ok {
			s.MCPEnabled = v == "true"
		}
		if v, ok, _ := s.Repo.GetSetting("ai.enabled"); ok {
			s.AICfg.Enabled = v != "false"
		}
		if v, ok, _ := s.Repo.GetSetting("ai.mode"); ok && v != "" {
			s.AICfg.Mode = ai.AnalysisMode(v)
		}
		if v, ok, _ := s.Repo.GetSetting("ai.model"); ok && v != "" {
			s.AICfg.Model = v
		}
		if v, ok, _ := s.Repo.GetSetting("ai.available_models"); ok && v != "" {
			var savedModels []string
			if json.Unmarshal([]byte(v), &savedModels) == nil && len(savedModels) > 0 {
				s.AvailableModels = savedModels
			}
		}
		if v, ok, _ := s.Repo.GetSetting("ai.style"); ok && v != "" {
			s.AICfg.Style = ai.ResearchStyle(v)
		}
		if v, ok, _ := s.Repo.GetSetting("ai.custom_persona"); ok {
			s.AICfg.CustomPersona = v
		}
		if v, ok, _ := s.Repo.GetSetting("ai.memory_enabled"); ok {
			s.AICfg.MemoryEnabled = v != "false"
		}
		if v, ok, _ := s.Repo.GetSetting("ai.retention"); ok && v != "" {
			s.AICfg.Retention = v
		}
		for i := range s.SearchProviders {
			sp := &s.SearchProviders[i]
			if v, ok, _ := s.Repo.GetSetting("ai.search.enabled." + string(sp.ID)); ok {
				sp.Enabled = v == "true"
			}
			if sp.Shared {
				sp.Status = "ready"
			} else if s.Creds != nil {
				if k, _ := s.Creds.Read(storage.CredentialKind(sp.ID)); strings.TrimSpace(k) != "" {
					sp.Status = "ready"
				} else {
					sp.Status = "idle"
				}
			}
		}
		mem, memUpd, _ := s.Repo.LoadUnifiedMemory()
		s.UnifiedMemory = mem
		s.MemoryUpdatedAt = memUpd

		// Determine DemoMode: honor saved setting, or default ON when brand new empty ledger.
		if v, ok, _ := s.Repo.GetSetting(domain.DemoEnabledSettingKey); ok {
			s.DemoMode = v == "true"
		} else {
			pos, _ := s.Repo.LoadPositions()
			s.DemoMode = len(pos) == 0
		}
	} else {
		s.DemoMode = true
	}

	if !s.DemoMode {
		s.RefreshLabel = ""
	}
	s.ReloadLedger(now)
	if s.DemoMode {
		s.seedDefaultMemoryAndTopicsIfDemo()
	} else {
		s.loadPersistedAIThreads()
	}
}

func (s *State) loadPersistedAIThreads() {
	if s.Repo == nil || s.DemoMode {
		return
	}
	threads, err := s.Repo.LoadAIThreads()
	if err != nil {
		return
	}
	var out []ai.ChatTopic
	for _, th := range threads {
		rows, _ := s.Repo.LoadAIMessages(th.ID)
		var msgs []ai.ChatMessage
		for _, r := range rows {
			var m ai.ChatMessage
			if json.Unmarshal([]byte(r.PayloadJSON), &m) == nil && m.ID != "" {
				m.Streaming = false
				msgs = append(msgs, m)
			}
		}
		if len(msgs) == 0 {
			continue
		}
		updAt := time.Now()
		if parsed, err := time.Parse(time.RFC3339, th.UpdatedAt); err == nil {
			updAt = parsed.Local()
		}
		out = append(out, ai.ChatTopic{
			ID:        th.ID,
			Title:     th.Title,
			TimeLabel: updAt.Format("01-02 15:04"),
			Messages:  msgs,
			UpdatedAt: updAt,
		})
	}
	s.Topics = out
	if len(out) > 0 {
		s.ActiveTopicID = out[0].ID
	} else {
		s.ActiveTopicID = ""
	}
}

func (s *State) persistAIThreadAndMessage(tp *ai.ChatTopic, msg ai.ChatMessage) {
	if s.Repo == nil || s.DemoMode || tp == nil || msg.ID == "" {
		return
	}
	nowISO := time.Now().UTC().Format(time.RFC3339)
	_ = s.Repo.SaveAIThread(storage.AIChatThread{
		ID:        tp.ID,
		Title:     tp.Title,
		CreatedAt: nowISO,
		UpdatedAt: nowISO,
	})
	raw, err := json.Marshal(msg)
	if err != nil {
		return
	}
	createdISO := msg.CreatedAt.UTC().Format(time.RFC3339)
	if msg.CreatedAt.IsZero() {
		createdISO = nowISO
	}
	_ = s.Repo.SaveAIMessage(storage.AIChatMessageRow{
		ID:          msg.ID,
		ThreadID:    tp.ID,
		CreatedAt:   createdISO,
		PayloadJSON: string(raw),
	})
}

func (s *State) SavePreference(key, val string) {
	if s.Repo != nil {
		_ = s.Repo.SetSetting(key, val)
	}
	s.NotifyChanged()
}

func (s *State) ReloadLedger(now time.Time) {
	if s.DemoMode {
		ds := domain.BuildDemoDataset(s.Language, now)
		s.Positions = ds.Positions
		s.Snapshots = ds.SnapshotHistory
		s.DailyProfits = ds.DailyProfitHistory
		s.Trades = nil
		s.Closures = nil
		s.Openings = nil
		s.Reconciliations = nil
		s.RiskProfile = ds.RiskProfile
		s.RiskDraft = ds.RiskProfile
		s.RiskDirty = false
	} else if s.Repo != nil {
		s.Positions, _ = s.Repo.LoadPositions()
		s.Snapshots, _ = s.Repo.LoadPortfolioSnapshots()
		s.DailyProfits, _ = s.Repo.ComputeDailyProfitHistory()
		s.Trades, _ = s.Repo.LoadTrades()
		s.Closures, _ = s.Repo.LoadClosures()
		s.Openings, _ = s.Repo.LoadOpeningBalances()
		s.Reconciliations, _ = s.Repo.LoadReconciliations()
		rp, _ := s.Repo.LoadRiskProfile(now)
		s.RiskProfile = rp
		s.RiskDraft = rp
		s.RiskDirty = false
	}

	months := analytics.ComputeCalendarMonths(s.DailyProfits, now)
	if len(months) > 0 {
		s.CalMonthIdx = len(months) - 1
	} else {
		s.CalMonthIdx = 0
	}
	if len(s.Positions) > 0 && s.SelectedPosition() == nil {
		s.SelectedPosID = s.Positions[0].ID
	}
	s.NotifyChanged()
}

func (s *State) seedDefaultMemoryAndTopicsIfDemo() {
	if s.UnifiedMemory == "" && s.DemoMode {
		s.UnifiedMemory = "偏向中长期稳健复利，核心仓位以低费率宽基 ETF 与高现金流科技龙头为主，不追短期题材波动；对单只个股集中度保持审慎，倾向通过跨市场分散控制组合回撤。\n\n流动性方面，希望现金与短债合计维持在 25%–35% 作为回撤缓冲与逢低加仓准备金，且未来 12 个月内预留约 ¥80,000 人民币刚性支出，不轻易动用权益类核心仓位。"
		s.MemoryUpdatedAt = time.Now().Format("01-02")
	}
	if len(s.Topics) == 0 && s.DemoMode {
		s.Topics = []ai.ChatTopic{
			{
				ID:        "demo-t1",
				Title:     "美股回调 15% 压力测试",
				TimeLabel: "今天",
				UpdatedAt: time.Now(),
				Messages: []ai.ChatMessage{
					{ID: "m1", Role: "user", Text: "当前持仓结构健康吗？如果美股回调 15%，组合回撤大概是多少？"},
					{
						ID:    "m2",
						Role:  "ai",
						Kind:  "card",
						Steps: []string{"分析当前 8 项持仓结构与 6 项量化风险护栏", "检索美股科技与加密资产近期相关性及波动参考", "测算 -15% 回调情景下的净值敏感度并整理结论"},
						Intro: "当前 6 项风险护栏均未超限，整体结构均衡，主要留意美股与加密资产的同向波动风险：",
						Metrics: []ai.MetricHighlight{
							{Label: "美股 + 加密资产占比", Value: "29.0%", Sub: "Apple · NVDA · BTC", Tone: "crypto"},
							{Label: "美股 -15% 模拟回撤", Value: "-5.4%", Sub: "约 -¥55,600", Tone: "down"},
							{Label: "短债 + 现金", Value: "32.0%", Sub: "短债 17.5% · 现金 14.5%", Tone: "cash"},
						},
						Alerts: []ai.RiskAlertItem{
							{Asset: "外币敞口", Level: "warn", Text: "美元 + 港币资产合计 36.6%，距 45% 上限余量 8.4%，建议优先消化存量外币余额。"},
						},
						Rebalances: []ai.RebalanceItem{
							{Action: "保持观望", Asset: "Apple / NVIDIA", Note: "未触及单仓 35% 红线，回调至 -10% 后再分批补仓"},
							{Action: "留作缓冲", Asset: "中证短债 + 现金", Note: "维持 32.0% 防守仓位，覆盖未来 12 个月刚性支出"},
						},
						Bullets: []string{
							"若美股回调 15% 且加密资产联动回调 20%，总净值预计回撤约 5.4%，低于 15% 的最大回撤上限。",
							"外币资产占比处于临界区间，后续加仓海外资产时建议留意比例。",
						},
						Sources:         []string{"NASDAQ 科技权重与波动统计", "CoinMetrics BTC-NDX 90日相关性", "Portfolix 持仓快照"},
						ExtractedMemory: "已记住偏好：希望现金与短债维持 25%–35% 作为回撤缓冲",
						CopyText:        "当前 6 项风险护栏均未超限，美股回调 15% 模拟组合回撤约 -5.4%。",
					},
					{ID: "m3", Role: "user", Text: "如果我想等美股回调时分批加仓，宽基 ETF 和科技龙头应该怎么分配节奏？"},
					{
						ID:    "m4",
						Role:  "ai",
						Kind:  "prose",
						Steps: []string{"核对当前外币敞口与可用防守资金", "联网检索纳斯达克 100 远期市盈率与历史分位"},
						Paragraphs: []string{
							"按近期公开市场数据，纳斯达克 100 指数远期市盈率约位于 26.8x（近 10 年 78%–82% 分位）[1]，整体偏向中高估值区间；同时美债收益率维持高位，科技股对盈利兑现节奏依然敏感[2]。",
							"结合你的平衡型风险护栏以及未来 12 个月预留 ¥80,000 刚性支出的投研记忆，建议把逢低加仓预算按 60% 宽基 ETF / 40% 科技龙头分配，并采用两档左侧分批节奏：",
						},
						Bullets: []string{
							"第一档（回调 -8% 至 -10%）：动用预算 40%，优先增持低费率宽基 ETF，平滑单股财报波动[3]。",
							"第二档（回调 -15% 左右）：分两次释放剩余 60% 预算，向现金流稳健的 Apple / NVIDIA 适度倾斜。",
						},
						Closing: "这样既能在回撤期拿到更有安全边际的筹码，也能保证现金与短债防御垫不低于 22%–25%。",
						SourceLinks: []ai.SourceLink{
							{Index: 1, Title: "Nasdaq-100 Index Valuation & Market Activity", Domain: "nasdaq.com", URL: "https://www.nasdaq.com/market-activity/index/ndx"},
							{Index: 2, Title: "Federal Reserve Monetary Policy Report", Domain: "federalreserve.gov", URL: "https://www.federalreserve.gov/monetarypolicy.htm"},
							{Index: 3, Title: "S&P Dow Jones Indices — SPIVA Insights", Domain: "spglobal.com", URL: "https://www.spglobal.com/spdji/en/research-insights/spiva/"},
						},
						CopyText: "建议按 60% 宽基 ETF / 40% 科技龙头、分 -8% 和 -15% 两档左侧加仓。",
					},
				},
			},
		}
		s.ExpandedSources["m4"] = true
		s.ActiveTopicID = "demo-t1"
	}
}

func (s *State) SelectedPosition() *domain.Position {
	return s.PositionByID(s.SelectedPosID)
}

// PositionByID returns a pointer to the matching holding in s.Positions or nil.
func (s *State) PositionByID(id string) *domain.Position {
	if id == "" {
		return nil
	}
	for i := range s.Positions {
		if s.Positions[i].ID == id {
			return &s.Positions[i]
		}
	}
	return nil
}

// NonCashPositions returns all non-cash holdings (used by Sell Holding asset dropdown).
func (s *State) NonCashPositions() []domain.Position {
	out := make([]domain.Position, 0, len(s.Positions))
	for _, p := range s.Positions {
		if p.Category != domain.CategoryCash {
			out = append(out, p)
		}
	}
	return out
}

// CashPositions returns all cash holdings (used by Withdraw Cash asset dropdown).
func (s *State) CashPositions() []domain.Position {
	out := make([]domain.Position, 0, len(s.Positions))
	for _, p := range s.Positions {
		if p.Category == domain.CategoryCash {
			out = append(out, p)
		}
	}
	return out
}

// CashPositionsForCurrency returns cash holdings whose QuoteCurrency strictly matches cur (§10.12 same-currency rule).
func (s *State) CashPositionsForCurrency(cur domain.DisplayCurrency) []domain.Position {
	out := make([]domain.Position, 0, 2)
	for _, p := range s.Positions {
		if p.Category == domain.CategoryCash && p.QuoteCurrency == cur {
			out = append(out, p)
		}
	}
	return out
}

// TradeTargetPosition returns the active holding targeted by the Sell Holding sheet.
func (s *State) TradeTargetPosition() *domain.Position {
	if p := s.PositionByID(s.TradePosID); p != nil && p.Category != domain.CategoryCash {
		return p
	}
	if p := s.SelectedPosition(); p != nil && p.Category != domain.CategoryCash {
		return p
	}
	nc := s.NonCashPositions()
	if len(nc) > 0 {
		return s.PositionByID(nc[0].ID)
	}
	return nil
}

// ReconcileTargetPosition returns the active holding targeted by the Reconcile / Update Balance sheet.
func (s *State) ReconcileTargetPosition() *domain.Position {
	if p := s.PositionByID(s.ReconPosID); p != nil {
		return p
	}
	if p := s.SelectedPosition(); p != nil {
		return p
	}
	if len(s.Positions) > 0 {
		return &s.Positions[0]
	}
	return nil
}

// CashOutTargetPosition returns the active cash holding targeted by the Withdraw Cash sheet.
func (s *State) CashOutTargetPosition() *domain.Position {
	if p := s.PositionByID(s.CashOutPosID); p != nil && p.Category == domain.CategoryCash {
		return p
	}
	if p := s.SelectedPosition(); p != nil && p.Category == domain.CategoryCash {
		return p
	}
	ch := s.CashPositions()
	if len(ch) > 0 {
		return s.PositionByID(ch[0].ID)
	}
	return nil
}

// DefaultCashName returns the canonical localized cash account name for a currency.
func DefaultCashName(lang domain.AppLanguage, cur domain.DisplayCurrency) string {
	switch cur {
	case domain.CurrencyUSD:
		if lang == domain.LangEN {
			return "USD Cash"
		}
		return "美元现金"
	case domain.CurrencyHKD:
		if lang == domain.LangEN {
			return "HKD Cash"
		}
		return "港币现金"
	case domain.CurrencyUSDT:
		if lang == domain.LangEN {
			return "USDT Cash"
		}
		return "USDT 现金"
	default:
		if lang == domain.LangEN {
			return "CNY Cash"
		}
		return "人民币现金"
	}
}

// SwitchMainTab honors the Risk Profile unsaved-changes leave guard before changing tabs.
func (s *State) SwitchMainTab(tab MainTab, bypassGuard bool) {
	if !bypassGuard && s.ActiveTab == TabRisk && tab != TabRisk && s.RiskDirty {
		s.PendingTabAfterSave = tab
		s.ActiveSheet = SheetUnsavedRisk
		return
	}
	s.PosCtxMenuPosID = ""
	s.ActiveTab = tab
}

// RequireRealLedger shows the non-intrusive bottom-center Demo Toast when a write action is attempted in demo mode (P1-E).
func (s *State) RequireRealLedger() bool {
	if s.DemoMode {
		msg := "当前处于演示模式，操作不会写入真实账本"
		if s.Language == domain.LangEN {
			msg = "Demo Mode — actions won't modify your real ledger"
		}
		s.ShowDemoToast(msg)
		return false
	}
	return true
}

func (s *State) ExitDemoMode() {
	s.DemoMode = false
	s.RefreshLabel = ""
	s.SavePreference(domain.DemoEnabledSettingKey, "false")
	s.ActiveSheet = SheetNone
	s.ReloadLedger(time.Now())
	s.loadPersistedAIThreads()
	s.ShowToast("已退出演示模式，当前使用本地 SQLite 账本")
}

func (s *State) ToggleDemoMode(on bool) {
	s.DemoMode = on
	if on {
		s.RefreshLabel = "3 分钟前"
		s.SavePreference(domain.DemoEnabledSettingKey, "true")
	} else {
		s.RefreshLabel = ""
		s.SavePreference(domain.DemoEnabledSettingKey, "false")
	}
	s.ReloadLedger(time.Now())
	if on {
		s.seedDefaultMemoryAndTopicsIfDemo()
	} else {
		s.loadPersistedAIThreads()
	}
}

// OpenSheet prepares the typed draft state for any of the 15 sheets and opens it.
func (s *State) OpenSheet(id SheetID) {
	now := time.Now()
	switch id {
	case SheetEditor:
		if !s.RequireRealLedger() {
			return
		}
		s.EditorEditID = ""
		s.EditorTargetID = ""
		s.EditorTargetOpen = false
		s.EditorCat = domain.CategoryUSStock
		s.EditorCurrency = s.EditorCat.DefaultCurrency()
		s.EditorAutoLocked = false
		s.EditorName = ""
		s.EditorSymbol = ""
		s.EditorCostMode = 0
		s.EditorQty = ""
		s.EditorCost = ""
		s.EditorTime = now.Format("2006-01-02 15:04")
		s.EditorTimePicker.Open = false
		s.EditorFees = "0"
		s.EditorFundingID = ""
		s.EditorFundingOpen = false
		s.EditorManual = false
		s.EditorManualPrice = ""
		s.EditorCandidates = nil
		s.EditorError = ""
		s.InvalidateEditorCostCache()
	case SheetTrade:
		if !s.RequireRealLedger() {
			return
		}
		p := s.SelectedPosition()
		if p == nil || p.Category == domain.CategoryCash {
			nc := s.NonCashPositions()
			if len(nc) == 0 {
				return
			}
			p = &nc[0]
		}
		s.TradeTime = now.Format("2006-01-02 15:04")
		s.TradeTimePicker.Open = false
		s.TradeAssetOpen = false
		s.TradeDestOpen = false
		s.SelectTradePosition(p.ID)
	case SheetReconcile:
		if !s.RequireRealLedger() {
			return
		}
		p := s.SelectedPosition()
		if p == nil {
			if len(s.Positions) == 0 {
				return
			}
			p = &s.Positions[0]
		}
		s.ReconAssetOpen = false
		s.ReconReasonOpen = false
		s.SelectReconcilePosition(p.ID)
	case SheetOpeningBalance:
		if !s.RequireRealLedger() {
			return
		}
		p := s.SelectedPosition()
		if p == nil {
			return
		}
		s.OpeningQty = p.Quantity.String()
		s.OpeningCost = p.TotalCost.String()
		s.OpeningTime = p.CreatedAt.Format("2006-01-02 15:04")
		s.OpeningStatusIdx = 0
	case SheetCashOut:
		if !s.RequireRealLedger() {
			return
		}
		p := s.SelectedPosition()
		if p == nil || p.Category != domain.CategoryCash {
			ch := s.CashPositions()
			if len(ch) == 0 {
				return
			}
			p = &ch[0]
		}
		s.CashOutTime = now.Format("2006-01-02 15:04")
		s.CashOutTimePicker.Open = false
		s.CashOutAssetOpen = false
		s.SelectCashOutPosition(p.ID)
	case SheetLLM:
		key, _ := s.Creds.Read(storage.CredLLM)
		s.LLMKeyDraft = key
		s.LLMKeyRevealed = false
		s.LLMStatusMsg = ""
		s.syncLLMModelIdx()
		if strings.TrimSpace(key) != "" {
			s.RefreshLLMModels(true)
		}
	case SheetSearch:
		s.SearchEnabledDrafts = make(map[ai.SearchProviderID]bool, len(s.SearchProviders))
		for _, sp := range s.SearchProviders {
			s.SearchEnabledDrafts[sp.ID] = sp.Enabled
			if sp.Shared {
				continue
			}
			k, _ := s.Creds.Read(storage.CredentialKind(sp.ID))
			s.SearchKeyDrafts[sp.ID] = k
			s.SearchKeyRevealed[sp.ID] = false
		}
	case SheetMemory:
		s.MemoryDraft = s.UnifiedMemory
	case SheetPersona:
		s.PersonaDraft = s.AICfg.CustomPersona
	}
	s.ClearSheetErrors()
	s.DetailUndoArmed = false
	s.ActiveSheet = id
}

// OpenAddToHoldingSheet opens SheetEditor pre-selected on an existing holding in 增持 (increase) mode (§10.12 NEW-3).
func (s *State) OpenAddToHoldingSheet(pos domain.Position) {
	if !s.RequireRealLedger() {
		return
	}
	now := time.Now()
	s.ClearSheetErrors()
	s.EditorTime = now.Format("2006-01-02 15:04")
	s.EditorTimePicker.Open = false
	s.EditorTargetOpen = false
	s.EditorFundingOpen = false
	s.SelectEditorTarget(pos.ID)
	s.ActiveSheet = SheetEditor
}

// OpenEditPositionSheet is kept as an alias for OpenAddToHoldingSheet (v0.1.15 double-click increases holding).
func (s *State) OpenEditPositionSheet(pos domain.Position) {
	s.OpenAddToHoldingSheet(pos)
}

// SelectEditorTarget switches SheetEditor between "" (new asset) and an existing holding ID (increase mode).
func (s *State) SelectEditorTarget(posID string) {
	s.ClearSheetErrors()
	s.EditorCandidates = nil
	s.EditorSearchSeq++
	s.EditorAutoLocked = false
	s.EditorFundingID = ""
	s.EditorFees = "0"
	s.EditorQty = ""
	s.EditorCost = ""
	s.InvalidateEditorCostCache()
	if posID == "" {
		s.EditorTargetID = ""
		s.EditorEditID = ""
		s.EditorCat = domain.CategoryUSStock
		s.EditorCurrency = s.EditorCat.DefaultCurrency()
		s.EditorName = ""
		s.EditorSymbol = ""
		s.EditorCostMode = 0
		return
	}
	p := s.PositionByID(posID)
	if p == nil {
		s.EditorTargetID = ""
		s.EditorEditID = ""
		return
	}
	s.EditorTargetID = p.ID
	s.EditorEditID = p.ID
	s.EditorCat = p.Category
	s.EditorCurrency = p.QuoteCurrency
	s.EditorName = p.Name
	s.EditorSymbol = p.Symbol
	s.EditorCostMode = 1 // 增持模式固定按增持单价录入 (§10.12)
	if p.Category != domain.CategoryCash && p.LatestPrice.IsPositive() {
		s.EditorCost = formatEditorCostDecimal(p.LatestPrice, 4)
	}
}

// normalizeAssetSymbol canonicalizes stock/fund/crypto tickers so existing holdings match remote candidates reliably.
func normalizeAssetSymbol(symbol string, cat domain.AssetCategory) string {
	s := strings.ToUpper(strings.TrimSpace(symbol))
	if s == "" {
		return ""
	}
	switch cat {
	case domain.CategoryCrypto:
		s = strings.ReplaceAll(s, "-", "/")
		if !strings.Contains(s, "/") && strings.HasSuffix(s, "USDT") && len(s) > 4 {
			s = strings.TrimSuffix(s, "USDT") + "/USDT"
		}
		return s
	case domain.CategoryHKStock:
		base := strings.TrimSuffix(s, ".HK")
		base = strings.TrimLeft(base, "0")
		if base == "" {
			base = "0"
		}
		return base + ".HK"
	case domain.CategoryUSStock:
		return strings.TrimSuffix(s, ".US")
	case domain.CategoryCNStock, domain.CategoryBStock, domain.CategoryFund:
		for _, suf := range []string{".SH", ".SZ", ".BJ", ".OF"} {
			s = strings.TrimSuffix(s, suf)
		}
		return s
	default:
		return s
	}
}

// FindMatchingPosition locates an already-held non-cash position matching the given symbol & category.
func (s *State) FindMatchingPosition(symbol string, cat domain.AssetCategory) *domain.Position {
	raw := strings.TrimSpace(symbol)
	if raw == "" || cat == domain.CategoryCash {
		return nil
	}
	norm := normalizeAssetSymbol(raw, cat)
	for i := range s.Positions {
		p := &s.Positions[i]
		if p.Category == domain.CategoryCash {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(p.Symbol), raw) {
			return p
		}
		if norm != "" && normalizeAssetSymbol(p.Symbol, p.Category) == norm {
			return p
		}
	}
	return nil
}

// ApplyEditorCandidate fills from a market search candidate.
// If the selected candidate is already held in the portfolio, it seamlessly switches the form into existing-holding (增持) mode.
func (s *State) ApplyEditorCandidate(cand market.AssetCandidate) {
	if existing := s.FindMatchingPosition(cand.Symbol, cand.Category); existing != nil {
		prevQty := s.EditorQty
		prevFees := s.EditorFees
		prevTime := s.EditorTime
		s.SelectEditorTarget(existing.ID)
		if strings.TrimSpace(prevQty) != "" {
			s.EditorQty = prevQty
		}
		if strings.TrimSpace(prevFees) != "" && strings.TrimSpace(prevFees) != "0" {
			s.EditorFees = prevFees
		}
		if strings.TrimSpace(prevTime) != "" {
			s.EditorTime = prevTime
		}
		return
	}
	s.EditorName = cand.Name
	s.EditorSymbol = cand.Symbol
	s.EditorCat = cand.Category
	s.EditorCurrency = cand.Category.DefaultCurrency()
	s.EditorAutoLocked = true
	s.EditorFundingID = ""
	s.EditorSearchSeq++
	s.EditorCandidates = nil
	s.ValidateSheetField("ed-name")
	s.ValidateSheetField("ed-sym")
}

// UnlockEditorManual releases the market-match category/currency lock so the user can edit them freely.
func (s *State) UnlockEditorManual() {
	s.EditorAutoLocked = false
}

// SelectTradePosition switches the target non-cash holding in the Sell Holding sheet and refreshes matching-currency deposit options.
func (s *State) SelectTradePosition(posID string) {
	p := s.PositionByID(posID)
	if p == nil || p.Category == domain.CategoryCash {
		return
	}
	s.ClearSheetErrors()
	s.TradePosID = p.ID
	s.SelectedPosID = p.ID
	s.TradeQty = ""
	s.TradePrice = formatEditorCostDecimal(p.LatestPrice, 4)
	s.TradeFees = "0"
	s.TradeNetProceeds = ""
	// R6-B5: Default to matching-currency cash account when one exists; otherwise external account.
	if same := s.CashPositionsForCurrency(p.QuoteCurrency); len(same) > 0 {
		s.TradeDepositID = same[0].ID
		s.TradeDestIdx = 1
	} else {
		s.TradeDepositID = ""
		s.TradeDestIdx = 0
	}
	s.TradeError = ""
}

// SyncTradeNetFromInputs computes TradeNetProceeds = max(0, TradeQty * TradePrice - TradeFees).
func (s *State) SyncTradeNetFromInputs() {
	qty, okQ := domain.ParseDecimal(s.TradeQty)
	price, okP := domain.ParseDecimal(s.TradePrice)
	if !okQ || !qty.IsPositive() || !okP || price.IsNegative() {
		return
	}
	fees, okF := domain.ParseDecimal(s.TradeFees)
	if !okF || fees.IsNegative() {
		fees = decimal.Zero
	}
	net := qty.Mul(price).Sub(fees)
	if net.IsNegative() {
		net = decimal.Zero
	}
	s.TradeNetProceeds = formatEditorCostDecimal(net, 2)
}

// SyncTradePriceFromNet back-calculates TradePrice = (TradeNetProceeds + TradeFees) / TradeQty when user edits 实际到账.
func (s *State) SyncTradePriceFromNet() {
	qty, okQ := domain.ParseDecimal(s.TradeQty)
	net, okN := domain.ParseDecimal(s.TradeNetProceeds)
	if !okQ || !qty.IsPositive() || !okN || net.IsNegative() {
		return
	}
	fees, okF := domain.ParseDecimal(s.TradeFees)
	if !okF || fees.IsNegative() {
		fees = decimal.Zero
	}
	price := net.Add(fees).Div(qty)
	s.TradePrice = formatEditorCostDecimal(price, 4)
}

// SelectReconcilePosition switches the target holding in the Reconcile / Update Balance sheet.
func (s *State) SelectReconcilePosition(posID string) {
	p := s.PositionByID(posID)
	if p == nil {
		return
	}
	s.ClearSheetErrors()
	s.ReconPosID = p.ID
	s.SelectedPosID = p.ID
	s.ReconActualQty = p.Quantity.String()
	s.ReconCostKnown = p.CostKnown
	if p.Category == domain.CategoryCash {
		s.ReconCostKnown = true
	}
	s.ReconCostMode = 0
	s.ReconCost = formatEditorCostDecimal(p.TotalCost, 2)
	s.ReconCostStatusIdx = 0
	if !s.ReconCostKnown {
		s.ReconCostStatusIdx = 2
	}
	s.ReconReasonIdx = 0
	s.ReconNote = ""
	s.ReconZeroArmed = false
	s.ReconError = ""
}

// SwitchReconcileCostMode converts ReconCost between Total Cost (0) and Unit Cost (1).
func (s *State) SwitchReconcileCostMode(prevMode, newMode int) {
	s.ReconCostMode = newMode
	if prevMode == newMode {
		return
	}
	qty, okQ := domain.ParseDecimal(s.ReconActualQty)
	cost, okC := domain.ParseDecimal(s.ReconCost)
	if !okQ || !qty.IsPositive() || !okC || cost.IsNegative() {
		return
	}
	if newMode == 1 {
		s.ReconCost = formatEditorCostDecimal(cost.Div(qty), 4)
	} else {
		s.ReconCost = formatEditorCostDecimal(cost.Mul(qty), 2)
	}
}

// SelectCashOutPosition switches the target cash holding in the Withdraw Cash sheet.
func (s *State) SelectCashOutPosition(posID string) {
	p := s.PositionByID(posID)
	if p == nil || p.Category != domain.CategoryCash {
		return
	}
	s.ClearSheetErrors()
	s.CashOutPosID = p.ID
	s.SelectedPosID = p.ID
	s.CashOutAmount = ""
	s.CashOutError = ""
}

// InvalidateEditorCostCache clears the lossless Total<->Unit cost toggle cache after manual qty/cost edits.
func (s *State) InvalidateEditorCostCache() {
	s.editorCostCacheQty = ""
	s.editorCostCacheFrom = ""
	s.editorCostCacheTo = ""
	s.editorCostCacheMode = -1
}

// SwitchEditorCostMode converts EditorCost accurately when toggling between Total Cost (0) and Unit Cost (1).
func (s *State) SwitchEditorCostMode(prevMode, newMode int) {
	s.EditorCostMode = newMode
	if prevMode == newMode {
		return
	}
	qtyStr := strings.TrimSpace(s.EditorQty)
	costStr := strings.TrimSpace(s.EditorCost)
	// Lossless round-trip restore when user immediately toggles back without editing qty/cost.
	if s.editorCostCacheMode == prevMode && qtyStr == s.editorCostCacheQty && costStr == s.editorCostCacheTo {
		restored := s.editorCostCacheFrom
		s.editorCostCacheFrom = costStr
		s.editorCostCacheTo = restored
		s.editorCostCacheMode = newMode
		s.EditorCost = restored
		if s.SheetFieldErrors["ed-cost"] != "" {
			s.ValidateSheetField("ed-cost")
		}
		return
	}
	qty, okQ := domain.ParseDecimal(qtyStr)
	cost, okC := domain.ParseDecimal(costStr)
	if !okQ || !qty.IsPositive() || !okC || cost.IsNegative() {
		s.InvalidateEditorCostCache()
		if s.SheetFieldErrors["ed-cost"] != "" {
			s.ValidateSheetField("ed-cost")
		}
		return
	}
	var converted decimal.Decimal
	var maxPlaces int32
	if newMode == 1 { // Total Cost -> Unit Cost
		converted = cost.Div(qty)
		maxPlaces = 4
	} else { // Unit Cost -> Total Cost
		converted = cost.Mul(qty)
		maxPlaces = 2
	}
	outStr := formatEditorCostDecimal(converted, maxPlaces)
	s.editorCostCacheQty = qtyStr
	s.editorCostCacheFrom = costStr
	s.editorCostCacheTo = outStr
	s.editorCostCacheMode = newMode
	s.EditorCost = outStr
	if s.SheetFieldErrors["ed-cost"] != "" {
		s.ValidateSheetField("ed-cost")
	}
}

func formatEditorCostDecimal(d decimal.Decimal, maxPlaces int32) string {
	rounded := d.Round(maxPlaces)
	if rounded.IsZero() {
		return "0"
	}
	s := rounded.StringFixed(maxPlaces)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	return s
}

// SubmitEditor validates and saves a newly added holding, an increase to an existing holding, or a cash deposit (§10.12 NEW-3).
func (s *State) SubmitEditor() bool {
	if s.Repo == nil {
		return false
	}
	s.ClearSheetErrors()
	firstBad := ""
	recordErr := func(key, msg string) {
		if msg != "" {
			s.SetSheetFieldError(key, msg)
			if firstBad == "" {
				firstBad = key
			}
		}
	}

	targetID := s.EditorTargetID
	if targetID == "" {
		targetID = s.EditorEditID
	}
	existing := s.PositionByID(targetID)
	if existing != nil {
		// Increasing an existing holding locks category, name, symbol, and currency.
		s.EditorCat = existing.Category
		s.EditorName = existing.Name
		s.EditorSymbol = existing.Symbol
		s.EditorCurrency = existing.QuoteCurrency
	}

	isCash := s.EditorCat == domain.CategoryCash
	quoteCur := s.EditorCurrency
	if quoteCur == "" {
		quoteCur = s.EditorCat.DefaultCurrency()
	}
	if isCash {
		// Cash mutex: auto-derive currency/symbol/name; ignore cost, fees, and funding source.
		if existing == nil {
			if symUp := strings.ToUpper(strings.TrimSpace(s.EditorSymbol)); s.EditorCurrency == "" && (symUp == "USD" || symUp == "HKD" || symUp == "USDT" || symUp == "CNY") {
				quoteCur = domain.DisplayCurrency(symUp)
			}
			s.EditorCurrency = quoteCur
			s.EditorSymbol = string(quoteCur)
			if strings.TrimSpace(s.EditorName) == "" {
				s.EditorName = DefaultCashName(s.Language, quoteCur)
			}
			// Auto-merge into existing cash account of the same currency if present.
			if sameCash := s.CashPositionsForCurrency(quoteCur); len(sameCash) > 0 {
				cp := sameCash[0]
				existing = &cp
			}
		}
		recordErr("ed-qty", validatePositiveNumField("存入金额", s.EditorQty, nil))
	} else {
		recordErr("ed-name", validateNameField("资产名称", s.EditorName))
		recordErr("ed-sym", validateSymbolField("资产代码", s.EditorSymbol))
		qtyLbl := "持有份额"
		costLbl := "总成本"
		if existing != nil {
			qtyLbl = "增持份额"
			costLbl = "增持单价"
		} else if s.EditorCostMode == 1 {
			costLbl = "成本价"
		}
		recordErr("ed-qty", validatePositiveNumField(qtyLbl, s.EditorQty, nil))
		recordErr("ed-cost", validateNonNegNumField(costLbl, s.EditorCost))
		recordErr("ed-fees", validateOptionalNonNegNumField("手续费", s.EditorFees))
	}

	if firstBad != "" {
		s.SheetActiveErrorField = firstBad
		s.EditorError = s.SheetFieldErrors[firstBad]
		return false
	}

	name := strings.TrimSpace(s.EditorName)
	sym := strings.ToUpper(strings.TrimSpace(s.EditorSymbol))
	qty, _ := domain.ParseDecimal(s.EditorQty)
	costVal, _ := domain.ParseDecimal(s.EditorCost)
	feesVal, okFees := domain.ParseDecimal(s.EditorFees)
	if !okFees || feesVal.IsNegative() || isCash {
		feesVal = decimal.Zero
	}

	var addCost, execPrice decimal.Decimal
	if isCash {
		execPrice = decimal.NewFromInt(1)
		addCost = qty
	} else if existing != nil || s.EditorCostMode == 1 {
		execPrice = costVal
		addCost = costVal.Mul(qty)
	} else {
		addCost = costVal
		execPrice = costVal.Div(qty)
	}
	costWithFees := addCost.Add(feesVal)

	// Validate and prepare same-currency funding cash deduction if selected.
	var fundingCash *domain.Position
	if !isCash && s.EditorFundingID != "" {
		if cp := s.PositionByID(s.EditorFundingID); cp != nil && cp.Category == domain.CategoryCash && cp.QuoteCurrency == quoteCur {
			if cp.Quantity.LessThan(costWithFees) {
				msg := fmt.Sprintf("所选现金账户余额不足（可用 %s%s）", quoteCur.Symbol(), cp.Quantity.StringFixed(2))
				s.SetSheetFieldError("ed-cost", msg)
				s.SheetActiveErrorField = "ed-cost"
				s.EditorError = msg
				return false
			}
			cCopy := *cp
			fundingCash = &cCopy
		}
	}

	now := time.Now()
	tradeAt := components.ClampDateTimeToNow(components.ParseDateTimeValue(s.EditorTime, now), now)

	var pos domain.Position
	isNew := existing == nil
	if existing != nil {
		// Increase existing holding (增持 / 现金追加): accumulate qty & total cost, preserve live quote metadata.
		pos = *existing
		pos.Quantity = existing.Quantity.Add(qty)
		pos.TotalCost = existing.TotalCost.Add(costWithFees)
		if pos.Category == domain.CategoryCash {
			pos.AverageCost = decimal.NewFromInt(1)
			pos.LatestPrice = decimal.NewFromInt(1)
		} else if pos.Quantity.IsPositive() {
			pos.AverageCost = pos.TotalCost.Div(pos.Quantity)
		}
		pos.CostKnown = true
		pos.UpdatedAt = now
	} else {
		id := strings.ToUpper(uuid.NewString())
		latestPrice := execPrice
		fresh := domain.FreshnessUpdated
		src := "自动行情"
		if isCash {
			fresh = domain.FreshnessManual
			src = "面值"
			latestPrice = decimal.NewFromInt(1)
		}
		avgCost := costWithFees.Div(qty)
		if isCash {
			avgCost = decimal.NewFromInt(1)
		}
		pos = domain.Position{
			ID:            id,
			Name:          name,
			Symbol:        sym,
			Category:      s.EditorCat,
			QuoteCurrency: quoteCur,
			Quantity:      qty,
			TotalCost:     costWithFees,
			AverageCost:   avgCost,
			LatestPrice:   latestPrice,
			Source:        src,
			QuoteTime:     now.Format("2006-01-02 15:04"),
			FetchedAt:     now,
			Freshness:     fresh,
			WeeklyTrend:   []float64{latestPrice.InexactFloat64()},
			CreatedAt:     now,
			UpdatedAt:     now,
			CostKnown:     true,
		}
	}

	if err := s.Repo.UpsertPosition(pos, now); err != nil {
		s.EditorError = err.Error()
		return false
	}

	// Snapshot and deduct funding cash account if selected so Undo can restore it atomically.
	var cashSnapPtr *domain.HoldingSnapshot
	if fundingCash != nil {
		cs := domain.HoldingSnapshotFromPosition(*fundingCash, now)
		cashSnapPtr = &cs
		rem := fundingCash.Quantity.Sub(costWithFees)
		if rem.IsZero() {
			_ = s.Repo.DeletePosition(fundingCash.ID)
		} else {
			fundingCash.Quantity = rem
			fundingCash.TotalCost = rem
			fundingCash.UpdatedAt = now
			_ = s.Repo.UpsertPosition(*fundingCash, now)
		}
	}

	snap := domain.HoldingSnapshotFromPosition(pos, now)
	_ = s.Repo.SaveTrade(domain.TradeRecord{
		ID:             strings.ToUpper(uuid.NewString()),
		Sequence:       len(s.Trades) + 1,
		Side:           domain.TradeSideAdd,
		Asset:          snap,
		Cash:           cashSnapPtr,
		TradeDate:      tradeAt.Format("2006-01-02"),
		Quantity:       qty.String(),
		ExecutionPrice: execPrice.String(),
		Fees:           feesVal.String(),
		CashAmount:     costWithFees.String(),
		AllocatedCost:  costWithFees.String(),
		RateFromCNY:    pos.QuoteCurrency.RateFromCNY().String(),
		RecordedAt:     tradeAt.UTC().Format(time.RFC3339),
	})

	s.persistTodayPortfolioSnapshot(now)
	s.SelectedPosID = pos.ID
	s.ActiveSheet = SheetNone
	s.EditorTimePicker.Open = false
	s.ReloadLedger(now)
	if isNew {
		s.ShowToast("已添加资产 " + pos.Name)
	} else if isCash {
		s.ShowToast("已存入现金 " + pos.Name)
	} else {
		s.ShowToast("已记录增持 " + pos.Name)
	}
	// Immediately fetch live quote for newly added auto-quoted holdings in interactive GUI sessions.
	if isNew && s.UpdateUI != nil && !isCash && market.SupportsAutomaticQuote(pos) {
		s.RefreshSinglePosition(pos.ID)
	}
	return true
}

// SubmitSell executes a partial or full sale and records the transaction (strictly same-currency cash deposit).
func (s *State) SubmitSell() bool {
	p := s.TradeTargetPosition()
	if p == nil || s.Repo == nil {
		return false
	}
	s.ClearSheetErrors()
	firstBad := ""
	recordErr := func(key, msg string) {
		if msg != "" {
			s.SetSheetFieldError(key, msg)
			if firstBad == "" {
				firstBad = key
			}
		}
	}
	maxQ := p.Quantity
	recordErr("tr-qty", validatePositiveNumField("卖出份额", s.TradeQty, &maxQ))
	recordErr("tr-price", validateNonNegNumField("成交均价", s.TradePrice))
	recordErr("tr-fees", validateOptionalNonNegNumField("手续费", s.TradeFees))
	if firstBad != "" {
		s.SheetActiveErrorField = firstBad
		s.TradeError = s.SheetFieldErrors[firstBad]
		return false
	}
	qty, _ := domain.ParseDecimal(s.TradeQty)
	price, _ := domain.ParseDecimal(s.TradePrice)
	fees, _ := domain.ParseDecimal(s.TradeFees)
	if strings.TrimSpace(s.TradeFees) == "" {
		fees = decimal.Zero
	}

	now := time.Now()
	tradeAt := components.ClampDateTimeToNow(components.ParseDateTimeValue(s.TradeTime, now), now)
	proceeds := domain.RoundCurrency(qty.Mul(price), p.QuoteCurrency).Sub(fees)
	if proceeds.IsNegative() {
		s.SetSheetFieldError("tr-fees", "手续费不能超过成交金额")
		s.SheetActiveErrorField = "tr-fees"
		s.TradeError = "手续费不能超过成交金额"
		return false
	}
	allocatedCost := p.AverageCost.Mul(qty)
	snap := domain.HoldingSnapshotFromPosition(*p, now)

	// Strictly same-currency cash deposit (§10.12: never credit cross-currency cash account).
	// Resolve/create destination cash account before saving trade so TradeRecord.Cash records the exact linked cash ID for Undo.
	var cashSnapPtr *domain.HoldingSnapshot
	depositID := s.TradeDepositID
	if depositID == "" && s.TradeDestIdx == 1 {
		depositID = "__create__"
	}
	if depositID != "" && proceeds.IsPositive() {
		var cashPos *domain.Position
		if depositID != "__create__" {
			if cp := s.PositionByID(depositID); cp != nil && cp.Category == domain.CategoryCash && cp.QuoteCurrency == p.QuoteCurrency {
				cCopy := *cp
				cashPos = &cCopy
			}
		} else if same := s.CashPositionsForCurrency(p.QuoteCurrency); len(same) > 0 {
			cCopy := same[0]
			cashPos = &cCopy
		}
		if cashPos != nil {
			cs := domain.HoldingSnapshotFromPosition(*cashPos, now)
			cashSnapPtr = &cs
			cashPos.Quantity = cashPos.Quantity.Add(proceeds)
			cashPos.TotalCost = cashPos.TotalCost.Add(proceeds)
			cashPos.AverageCost = decimal.NewFromInt(1)
			cashPos.LatestPrice = decimal.NewFromInt(1)
			cashPos.UpdatedAt = now
			_ = s.Repo.UpsertPosition(*cashPos, now)
		} else if depositID == "__create__" {
			newCash := domain.Position{
				ID:            strings.ToUpper(uuid.NewString()),
				Name:          DefaultCashName(s.Language, p.QuoteCurrency),
				Symbol:        string(p.QuoteCurrency),
				Category:      domain.CategoryCash,
				QuoteCurrency: p.QuoteCurrency,
				Quantity:      proceeds,
				TotalCost:     proceeds,
				AverageCost:   decimal.NewFromInt(1),
				LatestPrice:   decimal.NewFromInt(1),
				Source:        "面值",
				QuoteTime:     now.Format("2006-01-02 15:04"),
				FetchedAt:     now,
				Freshness:     domain.FreshnessManual,
				WeeklyTrend:   []float64{1},
				CreatedAt:     now,
				UpdatedAt:     now,
				CostKnown:     true,
			}
			_ = s.Repo.UpsertPosition(newCash, now)
			cs := domain.HoldingSnapshotFromPosition(newCash, now)
			cashSnapPtr = &cs
		}
	}

	_ = s.Repo.SaveTrade(domain.TradeRecord{
		ID:             strings.ToUpper(uuid.NewString()),
		Sequence:       len(s.Trades) + 1,
		Side:           domain.TradeSideSell,
		Asset:          snap,
		Cash:           cashSnapPtr,
		TradeDate:      tradeAt.Format("2006-01-02"),
		Quantity:       qty.String(),
		ExecutionPrice: price.String(),
		Fees:           fees.String(),
		CashAmount:     proceeds.String(),
		AllocatedCost:  allocatedCost.String(),
		RateFromCNY:    p.QuoteCurrency.RateFromCNY().String(),
		RecordedAt:     tradeAt.UTC().Format(time.RFC3339),
	})

	remQty := p.Quantity.Sub(qty)
	if remQty.IsZero() {
		_ = s.Repo.DeletePosition(p.ID)
	} else {
		upd := *p
		upd.Quantity = remQty
		upd.TotalCost = p.TotalCost.Sub(allocatedCost)
		if upd.TotalCost.IsNegative() {
			upd.TotalCost = decimal.Zero
		}
		if remQty.IsPositive() {
			upd.AverageCost = upd.TotalCost.Div(remQty)
		}
		_ = s.Repo.UpsertPosition(upd, now)
	}

	s.persistTodayPortfolioSnapshot(now)
	s.ActiveSheet = SheetNone
	s.TradeTimePicker.Open = false
	s.ReloadLedger(now)
	s.ShowToast("已记录卖出 " + p.Name)
	return true
}

// SubmitReconcile saves an immediate absolute balance calibration checkpoint (qty==0 requires 2-step zero confirmation).
func (s *State) SubmitReconcile() bool {
	p := s.ReconcileTargetPosition()
	if p == nil || s.Repo == nil {
		return false
	}
	isCash := p.Category == domain.CategoryCash
	s.ClearSheetErrors()
	qtyLbl := "实际份额"
	if isCash {
		qtyLbl = "实际余额"
	}
	firstBad := ""
	if msg := validateNonNegNumField(qtyLbl, s.ReconActualQty); msg != "" {
		s.SetSheetFieldError("rc-qty", msg)
		firstBad = "rc-qty"
	}
	actualQty, _ := domain.ParseDecimal(s.ReconActualQty)
	costKnown := true
	if !isCash {
		costKnown = s.ReconCostKnown
		if costKnown && actualQty.IsPositive() {
			costLbl := "实际总成本"
			if s.ReconCostMode == 1 {
				costLbl = "实际成本价"
			}
			if msg := validateNonNegNumField(costLbl, s.ReconCost); msg != "" {
				s.SetSheetFieldError("rc-cost", msg)
				if firstBad == "" {
					firstBad = "rc-cost"
				}
			}
		}
	}
	if firstBad != "" {
		s.SheetActiveErrorField = firstBad
		s.ReconError = s.SheetFieldErrors[firstBad]
		return false
	}

	// §10.12: Zero-quantity requires explicit 2-step confirmation before archiving/deleting the holding.
	if actualQty.IsZero() && !s.ReconZeroArmed {
		s.ReconZeroArmed = true
		return false
	}

	now := time.Now()
	reasons := []string{"与平台核对", "长期未记账", "更正录入", "其他"}
	reason := reasons[0]
	if s.ReconReasonIdx >= 0 && s.ReconReasonIdx < len(reasons) {
		reason = reasons[s.ReconReasonIdx]
	}

	newTotalCost := p.TotalCost
	if actualQty.IsZero() {
		newTotalCost = decimal.Zero
	} else if isCash {
		newTotalCost = actualQty
		costKnown = true
	} else if costKnown {
		if cVal, ok := domain.ParseDecimal(s.ReconCost); ok && !cVal.IsNegative() {
			if s.ReconCostMode == 1 {
				newTotalCost = cVal.Mul(actualQty)
			} else {
				newTotalCost = cVal
			}
		}
	} else {
		newTotalCost = decimal.Zero
	}

	snap := domain.HoldingSnapshotFromPosition(*p, now)
	quoteUnitCNY := p.LatestPrice.Div(p.QuoteCurrency.RateFromCNY())
	_ = s.Repo.SaveReconciliation(domain.ReconciliationRecord{
		ID:           strings.ToUpper(uuid.NewString()),
		Sequence:     len(s.Reconciliations) + 1,
		Asset:        snap,
		Quantity:     actualQty.String(),
		TotalCost:    newTotalCost.String(),
		CostKnown:    costKnown,
		EffectiveAt:  now.UTC().Format(time.RFC3339),
		EffectiveDay: now.Format("2006-01-02"),
		QuoteUnitCNY: quoteUnitCNY.String(),
		Reason:       reason,
		Note:         strings.TrimSpace(s.ReconNote),
	})

	if actualQty.IsZero() {
		_ = s.Repo.DeletePosition(p.ID)
	} else {
		upd := *p
		upd.Quantity = actualQty
		upd.TotalCost = newTotalCost
		upd.CostKnown = costKnown
		if isCash {
			upd.AverageCost = decimal.NewFromInt(1)
		} else if costKnown && actualQty.IsPositive() {
			upd.AverageCost = newTotalCost.Div(actualQty)
		} else {
			upd.AverageCost = decimal.Zero
		}
		_ = s.Repo.UpsertPosition(upd, now)
	}
	s.ReconZeroArmed = false
	s.persistTodayPortfolioSnapshot(now)
	s.ActiveSheet = SheetNone
	s.ReloadLedger(now)
	if isCash {
		s.ShowToast("已更新账户余额")
	} else {
		s.ShowToast("已更新持仓校准")
	}
	return true
}

// SubmitOpeningReview marks an opening balance record as reviewed.
func (s *State) SubmitOpeningReview() bool {
	p := s.SelectedPosition()
	if p == nil || s.Repo == nil {
		return false
	}
	s.ClearSheetErrors()
	firstBad := ""
	if msg := validatePositiveNumField("期初份额", s.OpeningQty, nil); msg != "" {
		s.SetSheetFieldError("ob-qty", msg)
		firstBad = "ob-qty"
	}
	if msg := validateNonNegNumField("期初总成本", s.OpeningCost); msg != "" {
		s.SetSheetFieldError("ob-cost", msg)
		if firstBad == "" {
			firstBad = "ob-cost"
		}
	}
	if firstBad != "" {
		s.SheetActiveErrorField = firstBad
		return false
	}
	qty, _ := domain.ParseDecimal(s.OpeningQty)
	cost, _ := domain.ParseDecimal(s.OpeningCost)
	now := time.Now()
	qStr, cStr := qty.String(), cost.String()
	snap := domain.HoldingSnapshotFromPosition(*p, now)
	_ = s.Repo.SaveOpeningBalance(domain.OpeningBalanceRecord{
		ID:             p.ID,
		Holding:        snap,
		Quantity:       &qStr,
		TotalCost:      &cStr,
		RequiresReview: s.OpeningStatusIdx != 0,
		RecordedAt:     now.UTC().Format(time.RFC3339),
	})
	upd := *p
	upd.Quantity = qty
	upd.TotalCost = cost
	if qty.IsPositive() {
		upd.AverageCost = cost.Div(qty)
	}
	upd.NeedsOpeningReview = s.OpeningStatusIdx != 0
	_ = s.Repo.UpsertPosition(upd, now)
	s.persistTodayPortfolioSnapshot(now)
	s.ActiveSheet = SheetNone
	s.ReloadLedger(now)
	s.ShowToast("已完成期初核对")
	return true
}

// SubmitCashOut withdraws from a cash holding.
func (s *State) SubmitCashOut() bool {
	p := s.CashOutTargetPosition()
	if p == nil || p.Category != domain.CategoryCash || s.Repo == nil {
		return false
	}
	s.ClearSheetErrors()
	maxQ := p.Quantity
	if msg := validatePositiveNumField("转出金额", s.CashOutAmount, &maxQ); msg != "" {
		s.SetSheetFieldError("co-amt", msg)
		s.SheetActiveErrorField = "co-amt"
		s.CashOutError = msg
		return false
	}
	amt, _ := domain.ParseDecimal(s.CashOutAmount)
	now := time.Now()
	tradeAt := components.ClampDateTimeToNow(components.ParseDateTimeValue(s.CashOutTime, now), now)
	snap := domain.HoldingSnapshotFromPosition(*p, now)
	_ = s.Repo.SaveTrade(domain.TradeRecord{
		ID:             strings.ToUpper(uuid.NewString()),
		Sequence:       len(s.Trades) + 1,
		Side:           domain.TradeSideWithdraw,
		Asset:          snap,
		TradeDate:      tradeAt.Format("2006-01-02"),
		Quantity:       amt.String(),
		ExecutionPrice: "1",
		Fees:           "0",
		CashAmount:     amt.String(),
		AllocatedCost:  amt.String(),
		RateFromCNY:    p.QuoteCurrency.RateFromCNY().String(),
		RecordedAt:     tradeAt.UTC().Format(time.RFC3339),
	})
	rem := p.Quantity.Sub(amt)
	if rem.IsZero() {
		_ = s.Repo.DeletePosition(p.ID)
	} else {
		upd := *p
		upd.Quantity = rem
		upd.TotalCost = rem
		_ = s.Repo.UpsertPosition(upd, now)
	}
	s.persistTodayPortfolioSnapshot(now)
	s.ActiveSheet = SheetNone
	s.CashOutTimePicker.Open = false
	s.ReloadLedger(now)
	s.ShowToast("已记录转出现金")
	return true
}

func (s *State) persistTodayPortfolioSnapshot(now time.Time) {
	if s.Repo == nil || s.DemoMode {
		return
	}
	positions, _ := s.Repo.LoadPositions()
	trades, _ := s.Repo.LoadTrades()
	closures, _ := s.Repo.LoadClosures()
	sum := analytics.ComputePortfolioSummary(positions, trades, closures)
	_ = s.Repo.SavePortfolioSnapshot(domain.PortfolioSnapshot{
		Date:           now.Format("2006-01-02"),
		TotalValueCNY:  sum.TotalValueCNY,
		TotalCostCNY:   sum.TotalCostCNY,
		TotalProfitCNY: sum.UnrealizedProfitCNY,
		ProfitRate:     sum.UnrealizedRatePct,
		UpdatedAt:      now.UTC().Format(time.RFC3339),
		CostKnown:      sum.CostKnown,
	})
}

// RefreshPricesOnLaunchIfNeeded refreshes live quotes once per fresh process launch,
// independent of the background auto-update toggle and schedule (1:1 parity with v0.1.15).
func (s *State) RefreshPricesOnLaunchIfNeeded() bool {
	if s.launchRefreshDone || s.DemoMode || s.Repo == nil || len(s.Positions) == 0 {
		return false
	}
	if skip := strings.TrimSpace(os.Getenv("PORTFOLIX_SKIP_LAUNCH_REFRESH")); skip == "1" || strings.EqualFold(skip, "true") {
		return false
	}
	hasAuto := false
	for _, pos := range s.Positions {
		if market.SupportsAutomaticQuote(pos) {
			hasAuto = true
			break
		}
	}
	if !hasAuto {
		return false
	}
	s.launchRefreshDone = true
	s.RefreshAllQuotes()
	return true
}

// RefreshAllQuotes refreshes live quotes for all auto-quoted holdings in a background goroutine.
func (s *State) RefreshAllQuotes() {
	if s.DemoMode {
		msg := "当前处于演示模式，行情为内置模拟快照，不会拉取实时行情"
		if s.Language == domain.LangEN {
			msg = "Demo Mode — quotes use built-in sample data and won't fetch live prices"
		}
		s.ShowDemoToast(msg)
		return
	}
	if s.Refreshing || s.Repo == nil {
		return
	}
	s.Refreshing = true
	s.RefreshLabel = "同步中…"
	positions := append([]domain.Position(nil), s.Positions...)
	go func() {
		now := time.Now()
		updated := 0
		for _, pos := range positions {
			if !market.SupportsAutomaticQuote(pos) {
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			res, err := s.Market.RefreshPosition(ctx, pos, now)
			cancel()
			if err == nil {
				_ = s.Repo.UpsertPosition(res, now)
				updated++
			}
		}
		s.persistTodayPortfolioSnapshot(now)
		apply := func() {
			s.Refreshing = false
			s.RefreshLabel = "刚刚"
			s.ReloadLedger(time.Now())
			if updated > 0 {
				s.ShowToast(fmt.Sprintf("已同步 %d 项最新行情", updated))
			}
		}
		if s.UpdateUI != nil {
			s.UpdateUI(apply)
		} else {
			apply()
		}
	}()
}

// SaveRiskDraft persists the edited risk profile & 6 guardrails.
func (s *State) SaveRiskDraft() {
	if !s.RequireRealLedger() {
		return
	}
	s.RiskDraft.Configured = true
	s.RiskDraft.Version++
	s.RiskDraft.UpdatedAt = time.Now()
	if s.Repo != nil {
		_ = s.Repo.SaveRiskProfile(s.RiskDraft)
	}
	s.RiskProfile = s.RiskDraft
	s.RiskDirty = false
	s.RiskSavedToast = true
	s.ShowToast("已保存风险偏好配置")
}

func (s *State) DiscardRiskDraft() {
	s.RiskDraft = s.RiskProfile
	s.RiskDirty = false
}

func (s *State) ApplyRiskPreset() {
	pr := s.RiskDraft.Tier.RecommendedGuardrails()
	s.RiskDraft.PositionLimit = pr.PositionLimit
	s.RiskDraft.RiskAssetLimit = pr.RiskAssetLimit
	s.RiskDraft.CryptoLimit = pr.CryptoLimit
	s.RiskDraft.ForeignCurrencyLimit = pr.ForeignCurrencyLimit
	s.RiskDraft.LiquidityMinimum = pr.LiquidityMinimum
	s.RiskDraft.MaxDrawdownLimit = pr.MaxDrawdownLimit
	s.RiskDirty = true
	s.RiskPresetOpen = false
}

// ActivityItems aggregates trades, reconciliations, closures, and openings for the Holdings Activity view.
func formatActivityTimestamp(isoOrRFC3339, fallbackDate string) string {
	s := strings.TrimSpace(isoOrRFC3339)
	if s != "" {
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04"} {
			if t, err := time.Parse(layout, s); err == nil {
				return t.Local().Format("2006-01-02 15:04")
			}
		}
	}
	if strings.TrimSpace(fallbackDate) != "" {
		return strings.TrimSpace(fallbackDate) + " 00:00"
	}
	return "—"
}

func (s *State) ActivityItems() []ActivityItem {
	if s.DemoMode {
		return []ActivityItem{
			{
				ID: "act-1", DetailType: "trade", Time: "2026-12-03 14:32", TypeLabel: "买入",
				AssetName: "Apple (AAPL)", Quantity: "+15 股", Price: "$231.40", Amount: "$3,472.20", Source: "美元现金",
				UndoHint: "撤销后将回滚该笔买入并恢复美元现金余额。",
				Rows:     [][2]string{{"交易类型", "买入"}, {"资产", "Apple (AAPL)"}, {"成交时间", "2026-12-03 14:32"}, {"成交股数", "15 股"}, {"成交均价", "$231.40 / 股"}, {"手续费", "$1.20"}, {"记录金额", "$3,472.20"}},
			},
			{
				ID: "act-2", DetailType: "reconcile", Time: "2026-11-28 10:15", TypeLabel: "校准",
				AssetName: "中证短债基金 (004672)", Quantity: "165,000 份", Price: "—", Amount: "¥175,230.00", Source: "与平台核对",
				UndoHint: "将撤销中证短债基金的这次持仓校准，恢复校准前的份额和成本。",
				Rows:     [][2]string{{"记录类型", "持仓校准"}, {"资产", "中证短债基金 (004672)"}, {"校准时间", "2026-11-28 10:15"}, {"校准后份额", "165,000 份"}, {"成本状态", "已核对"}, {"更新原因", "与平台核对"}},
			},
			{
				ID: "act-3", DetailType: "closure", Time: "2026-11-24 15:20", TypeLabel: "清仓",
				AssetName: "宁德时代 (300750.SZ)", Quantity: "-100 股", Price: "¥258.60", Amount: "¥25,860.00", Source: "已实现 +¥3,420",
				UndoHint: "撤销清仓后将恢复宁德时代 100 股持仓并回退本次已实现盈亏。",
				Rows:     [][2]string{{"记录类型", "清仓"}, {"资产", "宁德时代 (300750.SZ)"}, {"清仓时间", "2026-11-24 15:20"}, {"清仓股数", "100 股"}, {"成交均价", "¥258.60 / 股"}, {"手续费", "¥12.50"}, {"已实现盈亏", "+¥3,420.00"}},
			},
			{
				ID: "act-4", DetailType: "opening", Time: "2026-11-12 15:00", TypeLabel: "期初",
				AssetName: "沪深300 ETF (510300)", Quantity: "55,000 份", Price: "¥3.82", Amount: "¥210,100.00", Source: "期初建账",
				UndoHint: "将撤销沪深300 ETF 的期初持仓，并移除该资产的份额及相关历史。",
				Rows:     [][2]string{{"记录类型", "期初建账"}, {"资产", "沪深300 ETF (510300)"}, {"建账时间", "2026-11-12 15:00"}, {"期初份额", "55,000 份"}, {"期初总成本", "¥210,100.00"}, {"成本单价", "¥3.8200 / 份"}, {"成本状态", "待核对"}},
			},
		}
	}

	var out []ActivityItem
	for _, tr := range s.Trades {
		if tr.IsReversed() {
			continue
		}
		cat := domain.AssetCategory(tr.Asset.Category)
		cur := domain.DisplayCurrency(tr.Asset.QuoteCurrency)
		if cur == "" {
			cur = cat.DefaultCurrency()
		}
		u := i18n.GetAssetUnitMeta(s.Language, cat)
		isCash := cat == domain.CategoryCash

		typ := "增持"
		sign := "+"
		switch tr.Side {
		case domain.TradeSideBuy:
			typ = "买入"
		case domain.TradeSideAdd:
			if isCash {
				typ = "存入"
			} else {
				typ = "增持"
			}
		case domain.TradeSideSell:
			typ = "卖出"
			sign = "-"
		case domain.TradeSideWithdraw:
			typ = "转出"
			sign = "-"
		}

		ts := formatActivityTimestamp(tr.RecordedAt, tr.TradeDate)
		qtyD, _ := domain.ParseDecimal(tr.Quantity)
		priceD, _ := domain.ParseDecimal(tr.ExecutionPrice)
		feesD, _ := domain.ParseDecimal(tr.Fees)
		amtD, _ := domain.ParseDecimal(tr.CashAmount)

		qtyBare := i18n.FormatQuantityWithUnit(s.Language, qtyD, cat, cur)
		qtyCol := sign + qtyBare
		priceCol := domain.FormatQuote(priceD, cur, 2)
		priceDetail := priceCol
		if u.UnitPriceSuffix != "" {
			priceDetail = priceCol + " " + u.UnitPriceSuffix
		}
		if isCash {
			priceCol = "—"
			priceDetail = "—"
		}
		amtCol := domain.FormatQuote(amtD, cur, 2)
		feesCol := domain.FormatQuote(feesD, cur, 2)

		srcLbl := string(cur)
		if tr.Cash != nil && strings.TrimSpace(tr.Cash.Name) != "" {
			srcLbl = tr.Cash.Name
		} else if isCash {
			srcLbl = "面值账户"
		} else if tr.Side == domain.TradeSideSell {
			srcLbl = "外部账户"
		} else {
			srcLbl = "外部资金"
		}

		var undoHint string
		switch tr.Side {
		case domain.TradeSideSell:
			if tr.Cash != nil && strings.TrimSpace(tr.Cash.Name) != "" {
				undoHint = fmt.Sprintf("撤销后将恢复 %s %s持仓，并回退本次已实现盈亏及 %s 入账。", tr.Asset.Name, qtyBare, tr.Cash.Name)
			} else {
				undoHint = fmt.Sprintf("撤销后将恢复 %s %s持仓，并回退本次已实现盈亏。", tr.Asset.Name, qtyBare)
			}
		case domain.TradeSideWithdraw:
			undoHint = fmt.Sprintf("撤销后将回滚 %s 的这笔转出（%s），并恢复对应现金余额。", tr.Asset.Name, amtCol)
		default:
			if isCash {
				undoHint = fmt.Sprintf("撤销后将回滚 %s 的这笔存入（%s），并扣减对应账户余额。", tr.Asset.Name, amtCol)
			} else if tr.Cash != nil && strings.TrimSpace(tr.Cash.Name) != "" {
				undoHint = fmt.Sprintf("撤销后将回滚 %s 的这笔%s（%s），并恢复 %s 余额。", tr.Asset.Name, typ, qtyBare, tr.Cash.Name)
			} else {
				undoHint = fmt.Sprintf("撤销后将回滚 %s 的这笔%s（%s），并恢复变更前的持仓%s与成本。", tr.Asset.Name, typ, qtyBare, u.Noun)
			}
		}

		qtyRowLbl := "成交" + u.Noun
		if isCash {
			if tr.Side == domain.TradeSideWithdraw {
				qtyRowLbl = "转出金额"
			} else {
				qtyRowLbl = "存入金额"
			}
		}
		rows := [][2]string{
			{"交易类型", typ},
			{"资产", fmt.Sprintf("%s (%s)", tr.Asset.Name, tr.Asset.Symbol)},
			{"成交时间", ts},
			{qtyRowLbl, qtyBare},
		}
		if !isCash {
			rows = append(rows,
				[2]string{"成交均价", priceDetail},
				[2]string{"手续费", feesCol},
				[2]string{"资金来源 / 去向", srcLbl},
			)
		}
		rows = append(rows, [2]string{"记录金额", amtCol})

		out = append(out, ActivityItem{
			ID: tr.ID, DetailType: "trade", Time: ts, TypeLabel: typ,
			AssetName: fmt.Sprintf("%s (%s)", tr.Asset.Name, tr.Asset.Symbol),
			Quantity:  qtyCol, Price: priceCol, Amount: amtCol, Source: srcLbl,
			UndoHint: undoHint,
			Rows:     rows,
		})
	}
	for _, rec := range s.Reconciliations {
		if rec.IsReversed() {
			continue
		}
		cat := domain.AssetCategory(rec.Asset.Category)
		cur := domain.DisplayCurrency(rec.Asset.QuoteCurrency)
		if cur == "" {
			cur = cat.DefaultCurrency()
		}
		u := i18n.GetAssetUnitMeta(s.Language, cat)
		ts := formatActivityTimestamp(rec.EffectiveAt, rec.EffectiveDay)
		qtyD, _ := domain.ParseDecimal(rec.Quantity)
		costD, _ := domain.ParseDecimal(rec.TotalCost)
		qtyBare := i18n.FormatQuantityWithUnit(s.Language, qtyD, cat, cur)
		amtCol := domain.FormatQuote(costD, cur, 2)
		if !rec.CostKnown && cat != domain.CategoryCash {
			amtCol = "—"
		}
		costStatus := "已核对"
		if !rec.CostKnown && cat != domain.CategoryCash {
			costStatus = "暂不确定"
		}
		undoHint := fmt.Sprintf("将撤销 %s 的这次持仓校准，恢复校准前的%s和成本。", rec.Asset.Name, u.Noun)
		if cat == domain.CategoryCash {
			undoHint = fmt.Sprintf("将撤销 %s 的这次余额更新，恢复更新前的现金余额。", rec.Asset.Name)
		}
		out = append(out, ActivityItem{
			ID: rec.ID, DetailType: "reconcile", Time: ts, TypeLabel: "校准",
			AssetName: fmt.Sprintf("%s (%s)", rec.Asset.Name, rec.Asset.Symbol),
			Quantity:  qtyBare, Price: "—", Amount: amtCol, Source: rec.Reason,
			UndoHint: undoHint,
			Rows: [][2]string{
				{"记录类型", "持仓校准"},
				{"资产", fmt.Sprintf("%s (%s)", rec.Asset.Name, rec.Asset.Symbol)},
				{"校准时间", ts},
				{"校准后" + u.Noun, qtyBare},
				{"成本状态", costStatus},
				{"更新原因", rec.Reason},
			},
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	return out
}

// ActiveTopic returns the currently selected AI chat topic, or nil for the New Chat welcome view.
func (s *State) ActiveTopic() *ai.ChatTopic {
	for i := range s.Topics {
		if s.Topics[i].ID == s.ActiveTopicID {
			return &s.Topics[i]
		}
	}
	return nil
}

// SendAIMessage sends the current composer draft to the Portfolix AI Agent (or stops active generation).
func (s *State) SendAIMessage() {
	if (s.VoiceRecording || s.VoiceBaseDraft != "") && s.OnStopVoiceInput != nil {
		s.OnStopVoiceInput()
	}
	if s.AIStreaming {
		if s.AICancel != nil {
			s.AICancel()
		}
		s.AIStreaming = false
		return
	}
	prompt := strings.TrimSpace(s.ComposerText)
	if prompt == "" {
		return
	}
	s.ComposerText = ""

	topic := s.ActiveTopic()
	if topic == nil {
		title := prompt
		if r := []rune(title); len(r) > 18 {
			title = string(r[:18]) + "…"
		}
		newTopic := ai.ChatTopic{
			ID:        "t-" + strconv.FormatInt(time.Now().UnixNano(), 10),
			Title:     title,
			TimeLabel: "刚刚",
			UpdatedAt: time.Now(),
		}
		s.Topics = append([]ai.ChatTopic{newTopic}, s.Topics...)
		s.ActiveTopicID = newTopic.ID
		topic = &s.Topics[0]
	}

	prevHistory := append([]ai.ChatMessage(nil), topic.Messages...)
	userMsg := ai.ChatMessage{
		ID:        strings.ToUpper(uuid.NewString()),
		Role:      "user",
		Text:      prompt,
		CreatedAt: time.Now(),
	}
	topic.Messages = append(topic.Messages, userMsg)
	s.persistAIThreadAndMessage(topic, userMsg)

	// Append placeholder streaming AI bubble.
	aiMsgID := strings.ToUpper(uuid.NewString())
	topic.Messages = append(topic.Messages, ai.ChatMessage{
		ID:        aiMsgID,
		Role:      "ai",
		Kind:      "prose",
		Streaming: true,
		LiveStep:  fmt.Sprintf("正在分析当前 %d 项持仓结构与风险护栏…", len(s.Positions)),
		CreatedAt: time.Now(),
	})
	s.AIStreaming = true
	s.AIScrollPinFrames = 3
	s.LastLaunchedUserMsgID = userMsg.ID
	s.LastLaunchedAIMsgID = aiMsgID
	s.LastLaunchAt = time.Time{}
	s.AICtxMenuMsgID = ""

	ctx, cancel := context.WithCancel(context.Background())
	s.AICancel = cancel

	key, _ := s.Creds.Read(storage.CredLLM)
	if strings.TrimSpace(key) == "" {
		// Helpful offline / unconfigured guidance without exposing engineering errors.
		s.finishAIMessage(topic.ID, aiMsgID, ai.ChatMessage{
			ID:         aiMsgID,
			Role:       "ai",
			Kind:       "prose",
			Steps:      []string{"检查当前持仓快照与模型 API 就绪状态"},
			Paragraphs: []string{"尚未配置 DeepSeek API Key，暂时无法发起实时模型推演。请点击「设置 → AI 投研 → DeepSeek API」完成配置并验证后重试。"},
			CopyText:   "尚未配置 DeepSeek API Key。",
			CreatedAt:  time.Now(),
		})
		return
	}

	searchKeys := make(map[ai.SearchProviderID]string)
	for _, sp := range s.SearchProviders {
		if !sp.Shared {
			if k, _ := s.Creds.Read(storage.CredentialKind(sp.ID)); k != "" {
				searchKeys[sp.ID] = k
			}
		}
	}
	now := time.Now()
	sum := analytics.ComputePortfolioSummary(s.Positions, s.Trades, s.Closures)
	perf := analytics.ComputePerformanceSeries(s.Snapshots, s.DailyProfits, analytics.RangeAll, now)
	dd := perf.MaxDrawdownPct
	guards := domain.EvaluateAllGuardrails(s.Positions, s.RiskProfile, &dd)

	pctx := ai.PortfolioContext{
		Language:        s.Language,
		Currency:        s.Currency,
		Positions:       append([]domain.Position(nil), s.Positions...),
		Summary:         sum,
		Guardrails:      guards,
		RiskProfile:     s.RiskProfile,
		UnifiedMemory:   s.UnifiedMemory,
		SearchProviders: append([]ai.SearchProviderConfig(nil), s.SearchProviders...),
		SearchKeys:      searchKeys,
		LLMAPIKey:       key,
	}
	cfg := s.AICfg
	topicID := topic.ID

	go func() {
		defer cancel()
		reply, err := s.Agent.RunTurn(ctx, cfg, pctx, prevHistory, prompt, ai.ProgressCallbacks{
			OnStep: func(step string) {
				s.runOnUI(func() {
					if tp := s.findTopic(topicID); tp != nil {
						for i := range tp.Messages {
							if tp.Messages[i].ID == aiMsgID {
								tp.Messages[i].LiveStep = step
							}
						}
					}
				})
			},
			OnDelta: func(partial string) {
				s.runOnUI(func() {
					if tp := s.findTopic(topicID); tp != nil {
						for i := range tp.Messages {
							if tp.Messages[i].ID == aiMsgID {
								tp.Messages[i].Text = partial
							}
						}
					}
				})
			},
		})
		if err != nil {
			if ctx.Err() != nil {
				s.runOnUI(func() {
					partial := ""
					if tp := s.findTopic(topicID); tp != nil {
						for i := range tp.Messages {
							if tp.Messages[i].ID == aiMsgID {
								partial = strings.TrimSpace(tp.Messages[i].Text)
								break
							}
						}
					}
					if partial == "" {
						partial = "已停止生成。"
					}
					s.finishAIMessage(topicID, aiMsgID, ai.ChatMessage{
						ID:         aiMsgID,
						Role:       "ai",
						Kind:       "prose",
						Steps:      []string{"用户已手动停止推演"},
						Paragraphs: []string{partial},
						CopyText:   partial,
						CreatedAt:  time.Now(),
					})
				})
				return
			}
			reply = ai.ChatMessage{
				ID:         aiMsgID,
				Role:       "ai",
				Kind:       "prose",
				Steps:      []string{"检查持仓与连接状态"},
				Paragraphs: []string{"投研请求未能完成：" + err.Error()},
				CopyText:   err.Error(),
				CreatedAt:  time.Now(),
			}
		}
		reply.ID = aiMsgID
		s.runOnUI(func() {
			s.finishAIMessage(topicID, aiMsgID, reply)
		})
	}()
}

func (s *State) finishAIMessage(topicID, msgID string, finalMsg ai.ChatMessage) {
	s.AIStreaming = false
	s.AICancel = nil
	finalMsg.Streaming = false
	if tp := s.findTopic(topicID); tp != nil {
		for i := range tp.Messages {
			if tp.Messages[i].ID == msgID {
				tp.Messages[i] = finalMsg
				break
			}
		}
		tp.UpdatedAt = time.Now()
		tp.TimeLabel = "刚刚"
		s.persistAIThreadAndMessage(tp, finalMsg)
	}
	if s.AIChatScroll.MaxY <= 0 || s.AIChatScroll.Y >= s.AIChatScroll.MaxY-80 {
		s.AIScrollPinFrames = 2
	}
}

func (s *State) findTopic(id string) *ai.ChatTopic {
	for i := range s.Topics {
		if s.Topics[i].ID == id {
			return &s.Topics[i]
		}
	}
	return nil
}

func (s *State) runOnUI(fn func()) {
	if s.UpdateUI != nil {
		s.UpdateUI(fn)
	} else {
		fn()
	}
}

// SearchEditorCandidates queries live market search for the Add/Edit Holding modal.
func (s *State) localEditorCandidateMatches(q string) []market.AssetCandidate {
	ql := strings.ToLower(strings.TrimSpace(q))
	if ql == "" {
		return nil
	}
	var localMatches []market.AssetCandidate
	for _, p := range s.Positions {
		if p.Category == domain.CategoryCash {
			continue
		}
		if strings.Contains(strings.ToLower(p.Name), ql) || strings.Contains(strings.ToLower(p.Symbol), ql) {
			localMatches = append(localMatches, market.AssetCandidate{
				Name:          p.Name,
				Symbol:        p.Symbol,
				Category:      p.Category,
				QuoteCurrency: p.QuoteCurrency,
			})
		}
	}
	return localMatches
}

func (s *State) mergeEditorCandidates(localMatches, remote []market.AssetCandidate) []market.AssetCandidate {
	merged := make([]market.AssetCandidate, 0, len(localMatches)+len(remote))
	seenPosID := map[string]bool{}
	seenKey := map[string]bool{}
	for _, lc := range localMatches {
		if ep := s.FindMatchingPosition(lc.Symbol, lc.Category); ep != nil {
			seenPosID[ep.ID] = true
		}
		seenKey[string(lc.Category)+"|"+normalizeAssetSymbol(lc.Symbol, lc.Category)] = true
		merged = append(merged, lc)
	}
	for _, rc := range remote {
		if ep := s.FindMatchingPosition(rc.Symbol, rc.Category); ep != nil && seenPosID[ep.ID] {
			continue
		}
		k := string(rc.Category) + "|" + normalizeAssetSymbol(rc.Symbol, rc.Category)
		if seenKey[k] {
			continue
		}
		seenKey[k] = true
		merged = append(merged, rc)
	}
	return merged
}

// SearchEditorCandidates debounces market search while the user is typing so the Add Asset modal never jitters per keystroke.
func (s *State) SearchEditorCandidates(query string) {
	q := strings.TrimSpace(query)
	s.EditorSearchSeq++
	seq := s.EditorSearchSeq
	if q == "" {
		s.EditorCandidates = nil
		return
	}

	cat := s.EditorCat
	delay := s.EditorSearchDebounce
	runSearch := func() {
		localMatches := s.localEditorCandidateMatches(q)
		if len(localMatches) > 0 {
			s.runOnUI(func() {
				if s.EditorSearchSeq != seq {
					return
				}
				s.EditorCandidates = localMatches
			})
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cands, err := s.Market.SearchAssets(ctx, q, cat)
		cancel()
		if err != nil {
			if len(localMatches) == 0 {
				s.runOnUI(func() {
					if s.EditorSearchSeq != seq {
						return
					}
					s.EditorCandidates = nil
				})
			}
			return
		}
		s.runOnUI(func() {
			if s.EditorSearchSeq != seq {
				return
			}
			s.EditorCandidates = s.mergeEditorCandidates(localMatches, cands)
		})
	}

	if delay <= 0 {
		// Synchronous local match + immediate async remote lookup (used when debounce is disabled, e.g. in tests).
		localMatches := s.localEditorCandidateMatches(q)
		s.EditorCandidates = localMatches
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			cands, err := s.Market.SearchAssets(ctx, q, cat)
			cancel()
			if err != nil {
				return
			}
			s.runOnUI(func() {
				if s.EditorSearchSeq != seq {
					return
				}
				s.EditorCandidates = s.mergeEditorCandidates(localMatches, cands)
			})
		}()
		return
	}

	go func() {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		<-timer.C
		// Re-check sequence on the UI goroutine before issuing network requests or mutating state.
		proceed := false
		done := make(chan struct{})
		s.runOnUI(func() {
			proceed = s.EditorSearchSeq == seq && s.ActiveSheet == SheetEditor
			close(done)
		})
		<-done
		if !proceed {
			return
		}
		runSearch()
	}()
}

// LLMConfigured reports whether a DeepSeek API key is saved.
func (s *State) LLMConfigured() bool {
	if s.Creds == nil {
		return false
	}
	k, _ := s.Creds.Read(storage.CredLLM)
	return strings.TrimSpace(k) != ""
}

// SearchReadyCount returns how many web search providers are enabled and configured.
func (s *State) SearchReadyCount() int {
	n := 0
	for _, sp := range s.SearchProviders {
		if !sp.Enabled {
			continue
		}
		if sp.ID == ai.SearchDeepSeek {
			if s.LLMConfigured() {
				n++
			}
			continue
		}
		if sp.Shared {
			n++
			continue
		}
		if s.Creds != nil {
			if k, _ := s.Creds.Read(storage.CredentialKind(sp.ID)); strings.TrimSpace(k) != "" {
				n++
			}
		}
	}
	return n
}

// LLMModelOptions returns the live-fetched (or default) DeepSeek model list, always containing the active model.
func (s *State) LLMModelOptions() []string {
	opts := s.AvailableModels
	if len(opts) == 0 {
		opts = ai.DeepSeekModels
	}
	out := make([]string, 0, len(opts)+1)
	hasCur := false
	for _, m := range opts {
		if m == s.AICfg.Model {
			hasCur = true
		}
		out = append(out, m)
	}
	if !hasCur && strings.TrimSpace(s.AICfg.Model) != "" {
		out = append(out, s.AICfg.Model)
	}
	return out
}

func (s *State) syncLLMModelIdx() {
	opts := s.LLMModelOptions()
	s.LLMModelIdx = 0
	for i, m := range opts {
		if m == s.AICfg.Model {
			s.LLMModelIdx = i
			return
		}
	}
}

func (s *State) applyFetchedModels(models []string) {
	if len(models) == 0 {
		return
	}
	s.AvailableModels = append([]string(nil), models...)
	if raw, err := json.Marshal(models); err == nil {
		s.SavePreference("ai.available_models", string(raw))
	}
	// Keep current selection if still available; otherwise fall back to the first live model.
	found := false
	for _, m := range models {
		if m == s.AICfg.Model {
			found = true
			break
		}
	}
	if !found {
		s.AICfg.Model = models[0]
		s.SavePreference("ai.model", s.AICfg.Model)
	}
	s.syncLLMModelIdx()
}

// RefreshLLMModels fetches the latest available model list from GET <baseURL>/v1/models asynchronously.
func (s *State) RefreshLLMModels(silent bool) {
	if s.LLMModelsLoading || s.Agent == nil {
		return
	}
	key := ""
	if s.ActiveSheet == SheetLLM && strings.TrimSpace(s.LLMKeyDraft) != "" {
		key = strings.TrimSpace(s.LLMKeyDraft)
	} else if s.Creds != nil {
		if k, _ := s.Creds.Read(storage.CredLLM); strings.TrimSpace(k) != "" {
			key = strings.TrimSpace(k)
		}
	}
	if key == "" {
		if !silent {
			s.LLMStatusMsg = "验证失败：请先填写 DeepSeek API Key"
		}
		return
	}
	s.LLMModelsLoading = true
	if !silent {
		s.LLMStatusMsg = "正在获取模型列表…"
	}
	baseURL := s.AICfg.BaseURL
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		models, err := s.Agent.FetchLLMModels(ctx, baseURL, key)
		cancel()
		s.runOnUI(func() {
			s.LLMModelsLoading = false
			if err != nil {
				if !silent {
					s.LLMStatusMsg = "验证失败：" + err.Error()
				}
				return
			}
			if len(models) > 0 {
				s.applyFetchedModels(models)
				if !silent {
					s.LLMStatusMsg = fmt.Sprintf("已获取 %d 个可用模型", len(models))
				}
			} else if !silent {
				s.LLMStatusMsg = "接口未返回额外模型，已保留默认列表"
			}
		})
	}()
}

// SaveLLMConfig saves model choice and API key (with optional live verification and model list sync).
func (s *State) SaveLLMConfig(verify bool) {
	opts := s.LLMModelOptions()
	if s.LLMModelIdx >= 0 && s.LLMModelIdx < len(opts) {
		s.AICfg.Model = opts[s.LLMModelIdx]
		s.SavePreference("ai.model", s.AICfg.Model)
	}
	key := strings.TrimSpace(s.LLMKeyDraft)
	if !verify || key == "" {
		if s.Creds != nil {
			if key == "" {
				_ = s.Creds.Delete(storage.CredLLM)
			} else {
				_ = s.Creds.Save(storage.CredLLM, key)
			}
		}
		s.LLMStatusMsg = ""
		s.ActiveSheet = SheetNone
		s.ShowToast("已保存 DeepSeek API 配置")
		if key != "" {
			s.RefreshLLMModels(true)
		}
		return
	}
	s.LLMStatusMsg = "正在验证密钥并获取模型列表…"
	baseURL := s.AICfg.BaseURL
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		models, err := s.Agent.FetchLLMModels(ctx, baseURL, key)
		cancel()
		s.runOnUI(func() {
			if err != nil {
				s.LLMStatusMsg = "验证失败：" + err.Error()
				return
			}
			if s.Creds != nil {
				_ = s.Creds.Save(storage.CredLLM, key)
			}
			if len(models) > 0 {
				s.applyFetchedModels(models)
			}
			s.LLMStatusMsg = ""
			s.ActiveSheet = SheetNone
			if len(models) > 0 {
				s.ShowToast(fmt.Sprintf("DeepSeek API 验证成功，已同步 %d 个模型", len(models)))
			} else {
				s.ShowToast("DeepSeek API 验证成功并已保存")
			}
		})
	}()
}

// SaveSearchConfig persists enabled toggles and per-provider API keys.
func (s *State) SaveSearchConfig() {
	for i := range s.SearchProviders {
		sp := &s.SearchProviders[i]
		if v, ok := s.SearchEnabledDrafts[sp.ID]; ok {
			sp.Enabled = v
		}
		s.SavePreference("ai.search.enabled."+string(sp.ID), fmt.Sprintf("%v", sp.Enabled))
		if sp.Shared {
			sp.Status = "ready"
			continue
		}
		key := strings.TrimSpace(s.SearchKeyDrafts[sp.ID])
		if s.Creds != nil {
			if key == "" {
				_ = s.Creds.Delete(storage.CredentialKind(sp.ID))
			} else {
				_ = s.Creds.Save(storage.CredentialKind(sp.ID), key)
			}
		}
		if key != "" {
			sp.Status = "ready"
		} else {
			sp.Status = "idle"
		}
	}
	s.SearchEnabledDrafts = make(map[ai.SearchProviderID]bool)
	s.ActiveSheet = SheetNone
	s.ShowToast("已保存联网检索配置")
}

// SaveMemory saves the unified 2,000-char research memory document.
func (s *State) SaveMemory() {
	draft := s.MemoryDraft
	if r := []rune(draft); len(r) > 2000 {
		draft = string(r[:2000])
	}
	s.UnifiedMemory = draft
	s.MemoryUpdatedAt = time.Now().Format("01-02")
	if s.Repo != nil && !s.DemoMode {
		_ = s.Repo.SaveUnifiedMemory(draft)
	}
	s.ActiveSheet = SheetNone
	s.ShowToast("已更新投研记忆")
}

// SavePersona saves the 300-char custom AI persona.
func (s *State) SavePersona() {
	draft := s.PersonaDraft
	if r := []rune(draft); len(r) > 300 {
		draft = string(r[:300])
	}
	s.AICfg.CustomPersona = draft
	s.SavePreference("ai.custom_persona", draft)
	s.ActiveSheet = SheetNone
	s.ShowToast("已保存自定义助手人设")
}

// ConfirmDisableMemory turns off AI research memory and optionally clears it.
func (s *State) ConfirmDisableMemory(clearExisting bool) {
	s.AICfg.MemoryEnabled = false
	s.SavePreference("ai.memory_enabled", "false")
	if clearExisting {
		s.UnifiedMemory = ""
		s.MemoryUpdatedAt = ""
		if s.Repo != nil && !s.DemoMode {
			_ = s.Repo.ClearUnifiedMemory()
		}
	}
	s.ActiveSheet = SheetNone
	s.ShowToast("已关闭投研记忆")
}

// ConfirmEnableMCP enables local read-only MCP access after user consent.
func (s *State) ConfirmEnableMCP() {
	s.MCPEnabled = true
	s.SavePreference(core.MCPAccessSettingKey, "true")
	s.ActiveSheet = SheetNone
	s.ShowToast("已启用本地 MCP 只读接入")
}

// UndoActivityItem reverses a trade or reconciliation in SQLite AND restores the holding ledger state.
func (s *State) UndoActivityItem() {
	if !s.RequireRealLedger() {
		return
	}
	if s.Repo == nil || s.DetailItem.ID == "" {
		s.ActiveSheet = SheetNone
		return
	}
	now := time.Now()
	switch s.DetailItem.DetailType {
	case "trade":
		var rec *domain.TradeRecord
		for i := range s.Trades {
			if s.Trades[i].ID == s.DetailItem.ID {
				cp := s.Trades[i]
				rec = &cp
				break
			}
		}
		if rec != nil {
			qty, _ := domain.ParseDecimal(rec.Quantity)
			allocCost, _ := domain.ParseDecimal(rec.AllocatedCost)
			cashAmt, _ := domain.ParseDecimal(rec.CashAmount)
			isCashAsset := domain.AssetCategory(rec.Asset.Category) == domain.CategoryCash
			var cur *domain.Position
			for i := range s.Positions {
				if s.Positions[i].ID == rec.Asset.ID {
					cp := s.Positions[i]
					cur = &cp
					break
				}
			}
			findLinkedCash := func(snap *domain.HoldingSnapshot) *domain.Position {
				if snap == nil {
					return nil
				}
				if cp := s.PositionByID(snap.ID); cp != nil && cp.Category == domain.CategoryCash {
					cCopy := *cp
					return &cCopy
				}
				if same := s.CashPositionsForCurrency(domain.DisplayCurrency(snap.QuoteCurrency)); len(same) > 0 {
					cCopy := same[0]
					return &cCopy
				}
				return nil
			}
			switch rec.Side {
			case domain.TradeSideSell, domain.TradeSideWithdraw:
				if cur != nil {
					cur.Quantity = cur.Quantity.Add(qty)
					if isCashAsset {
						cur.TotalCost = cur.Quantity
						cur.AverageCost = decimal.NewFromInt(1)
						cur.LatestPrice = decimal.NewFromInt(1)
					} else {
						cur.TotalCost = cur.TotalCost.Add(allocCost)
						if cur.Quantity.IsPositive() {
							cur.AverageCost = cur.TotalCost.Div(cur.Quantity)
						}
					}
					cur.UpdatedAt = now
					_ = s.Repo.UpsertPosition(*cur, now)
				} else if qty.IsPositive() {
					avg := decimal.NewFromInt(1)
					lp := decimal.NewFromInt(1)
					totCost := qty
					src := "面值"
					fresh := domain.FreshnessManual
					if !isCashAsset {
						avg = allocCost.Div(qty)
						totCost = allocCost
						src = "已恢复"
						fresh = domain.FreshnessUpdated
						if parsedLP, ok := domain.ParseDecimal(rec.Asset.LatestPrice); ok && parsedLP.IsPositive() {
							lp = parsedLP
						} else {
							lp = avg
						}
					}
					_ = s.Repo.UpsertPosition(domain.Position{
						ID:            rec.Asset.ID,
						Name:          rec.Asset.Name,
						Symbol:        rec.Asset.Symbol,
						Category:      domain.AssetCategory(rec.Asset.Category),
						QuoteCurrency: domain.DisplayCurrency(rec.Asset.QuoteCurrency),
						Quantity:      qty,
						TotalCost:     totCost,
						AverageCost:   avg,
						LatestPrice:   lp,
						Source:        src,
						QuoteTime:     now.Format("2006-01-02 15:04"),
						FetchedAt:     now,
						Freshness:     fresh,
						WeeklyTrend:   []float64{lp.InexactFloat64()},
						CreatedAt:     now,
						UpdatedAt:     now,
						CostKnown:     true,
					}, now)
				}
				// Roll back credited cash proceeds on Sell Undo so cash is never duplicated.
				if rec.Side == domain.TradeSideSell && rec.Cash != nil && cashAmt.IsPositive() {
					if cp := findLinkedCash(rec.Cash); cp != nil {
						remCash := cp.Quantity.Sub(cashAmt)
						if !remCash.IsPositive() {
							_ = s.Repo.DeletePosition(cp.ID)
						} else {
							cp.Quantity = remCash
							cp.TotalCost = remCash
							cp.AverageCost = decimal.NewFromInt(1)
							cp.LatestPrice = decimal.NewFromInt(1)
							cp.UpdatedAt = now
							_ = s.Repo.UpsertPosition(*cp, now)
						}
					}
				}
			case domain.TradeSideAdd, domain.TradeSideBuy:
				if cur != nil {
					remQ := cur.Quantity.Sub(qty)
					if !remQ.IsPositive() {
						_ = s.Repo.DeletePosition(cur.ID)
					} else {
						cur.Quantity = remQ
						if isCashAsset {
							cur.TotalCost = remQ
							cur.AverageCost = decimal.NewFromInt(1)
							cur.LatestPrice = decimal.NewFromInt(1)
						} else {
							cur.TotalCost = cur.TotalCost.Sub(allocCost)
							if cur.TotalCost.IsNegative() {
								cur.TotalCost = decimal.Zero
							}
							cur.AverageCost = cur.TotalCost.Div(remQ)
						}
						cur.UpdatedAt = now
						_ = s.Repo.UpsertPosition(*cur, now)
					}
				}
				// Restore deducted funding cash on Buy/Add Undo so cash is never lost.
				if !isCashAsset && rec.Cash != nil && cashAmt.IsPositive() {
					if cp := findLinkedCash(rec.Cash); cp != nil {
						cp.Quantity = cp.Quantity.Add(cashAmt)
						cp.TotalCost = cp.Quantity
						cp.AverageCost = decimal.NewFromInt(1)
						cp.LatestPrice = decimal.NewFromInt(1)
						cp.UpdatedAt = now
						_ = s.Repo.UpsertPosition(*cp, now)
					} else {
						cCur := domain.DisplayCurrency(rec.Cash.QuoteCurrency)
						if cCur == "" {
							cCur = domain.DisplayCurrency(rec.Asset.QuoteCurrency)
						}
						cName := rec.Cash.Name
						if cName == "" {
							cName = DefaultCashName(s.Language, cCur)
						}
						_ = s.Repo.UpsertPosition(domain.Position{
							ID:            rec.Cash.ID,
							Name:          cName,
							Symbol:        string(cCur),
							Category:      domain.CategoryCash,
							QuoteCurrency: cCur,
							Quantity:      cashAmt,
							TotalCost:     cashAmt,
							AverageCost:   decimal.NewFromInt(1),
							LatestPrice:   decimal.NewFromInt(1),
							Source:        "面值",
							QuoteTime:     now.Format("2006-01-02 15:04"),
							FetchedAt:     now,
							Freshness:     domain.FreshnessManual,
							WeeklyTrend:   []float64{1},
							CreatedAt:     now,
							UpdatedAt:     now,
							CostKnown:     true,
						}, now)
					}
				}
			}
		}
		_ = s.Repo.ReverseTrade(s.DetailItem.ID, now)
	case "reconcile":
		var rec *domain.ReconciliationRecord
		for i := range s.Reconciliations {
			if s.Reconciliations[i].ID == s.DetailItem.ID {
				cp := s.Reconciliations[i]
				rec = &cp
				break
			}
		}
		if rec != nil {
			origQ, _ := domain.ParseDecimal(rec.Asset.Quantity)
			origCost, _ := domain.ParseDecimal(rec.Asset.TotalCost)
			isCashRec := domain.AssetCategory(rec.Asset.Category) == domain.CategoryCash
			if origQ.IsPositive() {
				ck := rec.Asset.CostKnown == nil || *rec.Asset.CostKnown
				if cur := s.PositionByID(rec.Asset.ID); cur != nil {
					upd := *cur
					upd.Quantity = origQ
					if isCashRec {
						upd.TotalCost = origQ
						upd.AverageCost = decimal.NewFromInt(1)
						upd.LatestPrice = decimal.NewFromInt(1)
						upd.CostKnown = true
					} else {
						upd.TotalCost = origCost
						upd.CostKnown = ck
						if ck {
							upd.AverageCost = origCost.Div(origQ)
						} else {
							upd.AverageCost = decimal.Zero
						}
					}
					upd.UpdatedAt = now
					_ = s.Repo.UpsertPosition(upd, now)
				} else {
					avg := decimal.NewFromInt(1)
					lp := decimal.NewFromInt(1)
					totCost := origQ
					src := "面值"
					fresh := domain.FreshnessManual
					if !isCashRec {
						totCost = origCost
						if ck {
							avg = origCost.Div(origQ)
						} else {
							avg = decimal.Zero
						}
						src = "已恢复"
						fresh = domain.FreshnessUpdated
						if parsedLP, ok := domain.ParseDecimal(rec.Asset.LatestPrice); ok && parsedLP.IsPositive() {
							lp = parsedLP
						} else {
							lp = avg
						}
					}
					_ = s.Repo.UpsertPosition(domain.Position{
						ID:            rec.Asset.ID,
						Name:          rec.Asset.Name,
						Symbol:        rec.Asset.Symbol,
						Category:      domain.AssetCategory(rec.Asset.Category),
						QuoteCurrency: domain.DisplayCurrency(rec.Asset.QuoteCurrency),
						Quantity:      origQ,
						TotalCost:     totCost,
						AverageCost:   avg,
						LatestPrice:   lp,
						Source:        src,
						QuoteTime:     now.Format("2006-01-02 15:04"),
						FetchedAt:     now,
						Freshness:     fresh,
						WeeklyTrend:   []float64{lp.InexactFloat64()},
						CreatedAt:     now,
						UpdatedAt:     now,
						CostKnown:     ck,
					}, now)
				}
			}
		}
		_ = s.Repo.ReverseReconciliation(s.DetailItem.ID, now)
	}
	s.persistTodayPortfolioSnapshot(now)
	s.ActiveSheet = SheetNone
	s.DetailUndoArmed = false
	s.ReloadLedger(now)
	s.ShowToast("已撤销记录并恢复账本")
}

// ExportBackup exports the local SQLite database to a ZIP path picked by the user.
func (s *State) ExportBackup() {
	if s.DemoMode || s.Repo == nil || s.OnPickSaveBackup == nil {
		return
	}
	path, err := s.OnPickSaveBackup()
	if err != nil || path == "" {
		return
	}
	if _, err := s.Repo.ExportBackupZIP(path, "0.2.0", time.Now()); err != nil {
		s.ShowToast("导出失败：" + err.Error())
		return
	}
	s.ShowToast("已导出本地账本备份")
}

// BeginImportBackup lets the user pick a ZIP backup and shows SheetImportConfirm with preview counts.
func (s *State) BeginImportBackup() {
	if s.OnPickOpenBackup == nil {
		return
	}
	path, err := s.OnPickOpenBackup()
	if err != nil || path == "" {
		return
	}
	payload, summary, err := storage.InspectBackupZIP(path)
	if err != nil {
		s.ShowToast("备份校验失败：" + err.Error())
		return
	}
	s.PendingImportPath = path
	s.PendingImportPayload = &payload
	s.PendingImportSummary = summary
	s.ActiveSheet = SheetImportConfirm
}

// ConfirmImportBackup executes the verified backup import, replacing real SQLite data.
func (s *State) ConfirmImportBackup() {
	if s.Repo == nil || s.PendingImportPayload == nil {
		s.ActiveSheet = SheetNone
		return
	}
	if err := s.Repo.RestoreBackupPayload(*s.PendingImportPayload, time.Now()); err != nil {
		s.ShowToast("导入失败：" + err.Error())
		return
	}
	s.DemoMode = false
	s.SavePreference(domain.DemoEnabledSettingKey, "false")
	s.PendingImportPayload = nil
	s.PendingImportPath = ""
	s.ActiveSheet = SheetNone
	s.ReloadLedger(time.Now())
	s.ShowToast("已导入备份并刷新账本")
}

// RefreshSinglePosition refreshes live quotes for one specific holding.
func (s *State) RefreshSinglePosition(posID string) {
	if s.DemoMode {
		msg := "当前处于演示模式，行情为内置模拟快照，不会拉取实时行情"
		if s.Language == domain.LangEN {
			msg = "Demo Mode — quotes use built-in sample data and won't fetch live prices"
		}
		s.ShowDemoToast(msg)
		return
	}
	if s.Repo == nil {
		return
	}
	var target *domain.Position
	for i := range s.Positions {
		if s.Positions[i].ID == posID {
			cp := s.Positions[i]
			target = &cp
			break
		}
	}
	if target == nil || !market.SupportsAutomaticQuote(*target) {
		return
	}
	go func() {
		now := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		res, err := s.Market.RefreshPosition(ctx, *target, now)
		cancel()
		if err != nil {
			s.runOnUI(func() { s.ShowToast("行情刷新失败：" + err.Error()) })
			return
		}
		_ = s.Repo.UpsertPosition(res, now)
		s.persistTodayPortfolioSnapshot(now)
		s.runOnUI(func() {
			s.RefreshLabel = "刚刚"
			s.ReloadLedger(time.Now())
			s.ShowToast("已更新 " + target.Name + " 最新价")
		})
	}()
}

// RegenerateAIMessage re-runs the user prompt preceding msgID in the active AI topic.
func (s *State) RegenerateAIMessage(msgID string) {
	if s.AIStreaming {
		return
	}
	tp := s.ActiveTopic()
	if tp == nil {
		return
	}
	userPrompt := ""
	cutIdx := -1
	for i := range tp.Messages {
		if tp.Messages[i].ID == msgID {
			cutIdx = i
			for j := i - 1; j >= 0; j-- {
				if tp.Messages[j].Role == "user" {
					userPrompt = tp.Messages[j].Text
					break
				}
			}
			break
		}
	}
	if userPrompt == "" || cutIdx < 0 {
		return
	}
	tp.Messages = tp.Messages[:cutIdx]
	if len(tp.Messages) > 0 && tp.Messages[len(tp.Messages)-1].Role == "user" {
		tp.Messages = tp.Messages[:len(tp.Messages)-1]
	}
	s.ComposerText = userPrompt
	s.SendAIMessage()
}

// VoiceContextTerms returns deduplicated portfolio holding names, clean ticker symbols,
// and core investing terms to improve macOS on-device speech recognition accuracy.
func (s *State) VoiceContextTerms() []string {
	seen := make(map[string]struct{}, 48)
	out := make([]string, 0, 48)
	add := func(term string) {
		term = strings.TrimSpace(term)
		if term == "" || len(out) >= 48 {
			return
		}
		if _, ok := seen[term]; ok {
			return
		}
		seen[term] = struct{}{}
		out = append(out, term)
	}
	for _, p := range s.Positions {
		add(p.Name)
		if sym := strings.TrimSpace(p.Symbol); sym != "" {
			add(sym)
			if i := strings.IndexByte(sym, '/'); i > 0 {
				add(sym[:i])
			}
		}
	}
	for _, kw := range []string{
		"Portfolix", "BTC", "ETH", "ETF", "纳指", "标普", "中短债", "沪深300",
		"持仓", "仓位", "回撤", "风险护栏", "浮盈", "浮亏", "定投", "加仓", "减仓", "调仓",
	} {
		add(kw)
	}
	return out
}

// ClearAIMessageLaunch clears the active message-launch animation target so
// historical or switched threads never replay entrance micro-motion.
func (s *State) ClearAIMessageLaunch() {
	s.LastLaunchedUserMsgID = ""
	s.LastLaunchedAIMsgID = ""
	s.LastLaunchAt = time.Time{}
}

// DeleteTopic removes a single AI research thread from memory and SQLite.
func (s *State) DeleteTopic(id string) {
	var kept []ai.ChatTopic
	for _, tp := range s.Topics {
		if tp.ID != id {
			kept = append(kept, tp)
		}
	}
	s.Topics = kept
	if s.ActiveTopicID == id {
		s.ClearAIMessageLaunch()
		if len(kept) > 0 {
			s.ActiveTopicID = kept[0].ID
		} else {
			s.ActiveTopicID = ""
		}
	}
	if s.Repo != nil && !s.DemoMode {
		_ = s.Repo.DeleteAIThread(id)
	}
}

// ClearAllTopics removes all chat history from memory and SQLite.
func (s *State) ClearAllTopics() {
	s.Topics = nil
	s.ActiveTopicID = ""
	s.ClearAIMessageLaunch()
	s.ClearConfirm = false
	s.HistoryOpen = false
	if s.Repo != nil && !s.DemoMode {
		_ = s.Repo.ClearAllAIThreads()
	}
	s.ShowToast("已清空对话历史")
}
