package ai

import "time"

// AnalysisMode switches between local-only analysis and web-augmented research.
type AnalysisMode string

const (
	ModeBasic       AnalysisMode = "基础分析"
	ModeWebResearch AnalysisMode = "联网研究"
)

// ResearchStyle represents one of the 4 curated advisor personas.
type ResearchStyle string

const (
	StyleSteadyAdvisor ResearchStyle = "稳重顾问"
	StyleStrictRisk    ResearchStyle = "严格风控"
	StyleConcise       ResearchStyle = "极简要点"
	StyleDeepResearch  ResearchStyle = "深度投研"
)

var AllResearchStyles = []ResearchStyle{
	StyleSteadyAdvisor,
	StyleStrictRisk,
	StyleConcise,
	StyleDeepResearch,
}

var AllRetentionOptions = []string{"1 周", "1 个月", "3 个月"}

var DeepSeekModels = []string{"deepseek-reasoner", "deepseek-chat"}

// SearchProviderID identifies one of the 6 supported web search providers.
type SearchProviderID string

const (
	SearchParallel  SearchProviderID = "parallel"
	SearchDeepSeek  SearchProviderID = "deepseek"
	SearchTavily    SearchProviderID = "tavily"
	SearchBocha     SearchProviderID = "bocha"
	SearchExa       SearchProviderID = "exa"
	SearchAnySearch SearchProviderID = "anysearch"
)

type SearchProviderConfig struct {
	ID      SearchProviderID
	Name    string
	HintZH  string
	HintEN  string
	Shared  bool // true for Parallel (built-in) and DeepSeek (reuses DeepSeek key)
	Enabled bool
	Status  string // ready | idle | error
}

func DefaultSearchProviders() []SearchProviderConfig {
	return []SearchProviderConfig{
		{ID: SearchParallel, Name: "Parallel Search", HintZH: "内置可用，无需配置 Key", HintEN: "Built-in, no API key needed", Shared: true, Enabled: true, Status: "ready"},
		{ID: SearchDeepSeek, Name: "DeepSeek Search", HintZH: "复用 DeepSeek API Key", HintEN: "Uses your DeepSeek API Key", Shared: true, Enabled: false, Status: "ready"},
		{ID: SearchTavily, Name: "Tavily", HintZH: "英文财经与财报检索", HintEN: "Global market & earnings search", Shared: false, Enabled: false, Status: "idle"},
		{ID: SearchBocha, Name: "博查 (Bocha)", HintZH: "中文财经新闻与公告", HintEN: "Chinese financial news & filings", Shared: false, Enabled: false, Status: "idle"},
		{ID: SearchExa, Name: "Exa", HintZH: "深度研究与网页检索", HintEN: "Deep web research", Shared: false, Enabled: false, Status: "idle"},
		{ID: SearchAnySearch, Name: "AnySearch", HintZH: "多源聚合搜索", HintEN: "Aggregated web search", Shared: false, Enabled: false, Status: "idle"},
	}
}

// Config captures runtime AI settings.
type Config struct {
	Enabled       bool
	Provider      string // DeepSeek | OpenAI | Anthropic | Google Gemini | OpenAI compatible
	BaseURL       string
	Model         string
	Mode          AnalysisMode
	Style         ResearchStyle
	CustomPersona string // max 300 runes
	MemoryEnabled bool
	Retention     string
}

func DefaultConfig() Config {
	return Config{
		Enabled:       true,
		Provider:      "DeepSeek",
		BaseURL:       "https://api.deepseek.com",
		Model:         "deepseek-reasoner",
		Mode:          ModeWebResearch,
		Style:         StyleSteadyAdvisor,
		MemoryEnabled: true,
		Retention:     "1 个月",
	}
}

// SourceLink represents a verified web research citation card.
type SourceLink struct {
	Index  int    `json:"idx"`
	Title  string `json:"title"`
	Domain string `json:"domain"`
	URL    string `json:"url"`
}

// MetricHighlight represents one of the 3 KPI highlight boxes in Archetype 1 (Initial Report Card).
type MetricHighlight struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Sub   string `json:"sub"`
	Tone  string `json:"tone"` // accent | up | down | warn | stock | fund | crypto | cash
}

// RiskAlertItem represents a highlighted risk warning inside a structured report card.
type RiskAlertItem struct {
	Asset string `json:"asset"`
	Level string `json:"level"` // warn | bad
	Text  string `json:"text"`
}

// RebalanceItem represents a position adjustment recommendation row.
type RebalanceItem struct {
	Action string `json:"action"`
	Asset  string `json:"asset"`
	Note   string `json:"note"`
}

// ContentBlock represents an ordered Markdown block in an AI reply, preserving exact document structure.
type ContentBlock struct {
	Kind   string `json:"kind"`             // "heading" | "paragraph" | "bullet" | "ordered"
	Text   string `json:"text"`             // inline text preserving **bold** and [1] citations
	Marker string `json:"marker,omitempty"` // e.g. "1." for ordered items
}

// ChatMessage represents either a user turn or an AI reply (Archetype 1: card, Archetype 2: prose).
type ChatMessage struct {
	ID              string            `json:"id"`
	Role            string            `json:"role"` // "user" | "ai"
	Kind            string            `json:"kind"` // "card" | "prose"
	Text            string            `json:"text,omitempty"`
	Steps           []string          `json:"steps,omitempty"`
	Intro           string            `json:"intro,omitempty"`
	Metrics         []MetricHighlight `json:"metrics,omitempty"`
	Alerts          []RiskAlertItem   `json:"alerts,omitempty"`
	Rebalances      []RebalanceItem   `json:"rebalances,omitempty"`
	Blocks          []ContentBlock    `json:"blocks,omitempty"`
	Paragraphs      []string          `json:"paragraphs,omitempty"`
	Bullets         []string          `json:"bullets,omitempty"`
	Closing         string            `json:"closing,omitempty"`
	Sources         []string          `json:"sources,omitempty"`
	SourceLinks     []SourceLink      `json:"sourceLinks,omitempty"`
	ExtractedMemory string            `json:"extractedMemory,omitempty"`
	PreviousMemory  string            `json:"previousMemory,omitempty"`
	MemoryUndone    bool              `json:"memoryUndone,omitempty"`
	CopyText        string            `json:"copyText,omitempty"`
	Streaming       bool              `json:"-"`
	LiveStep        string            `json:"-"`
	CreatedAt       time.Time         `json:"createdAt"`
}

// ChatTopic groups a multi-turn AI research conversation.
type ChatTopic struct {
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	TimeLabel string        `json:"timeLabel"`
	UpdatedAt time.Time     `json:"updatedAt"`
	Messages  []ChatMessage `json:"messages"`
}
