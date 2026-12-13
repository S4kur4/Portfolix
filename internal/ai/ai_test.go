package ai

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/domain"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAgentStreamingAndSearchProviders(t *testing.T) {
	sseBody := strings.Join([]string{
		fmt.Sprintf(`data: {"choices":[{"delta":{"content":%q}}]}`, `{"intro":"当前 6 项风险护栏均未超限，整体结构均衡。","metrics":[{"label":"权益+加密","value":"46.0%","sub":"低于65%上限","tone":"stock"}],`),
		fmt.Sprintf(`data: {"choices":[{"delta":{"content":%q}}]}`, `"bullets":["建议保持 25%-35% 现金与短债缓冲。"]}`),
		"data: [DONE]",
	}, "\n\n") + "\n\n"

	mockLLM := &LLMClient{
		client: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				hdr := make(http.Header)
				hdr.Set("Content-Type", "text/event-stream")
				return &http.Response{
					StatusCode: 200,
					Header:     hdr,
					Body:       io.NopCloser(strings.NewReader(sseBody)),
				}, nil
			}),
		},
	}

	mockSearch := &SearchClient{
		client: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body := `{"results":[{"title":"Nasdaq-100 Valuation","url":"https://www.nasdaq.com/ndx","content":"Forward P/E around 26.8x"}]}`
				return &http.Response{
					StatusCode: 200,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			}),
		},
		tavilyURL: "https://api.tavily.com/search",
	}

	agent := NewAgent(mockLLM, mockSearch)

	now := time.Now()
	ds := domain.BuildDemoDataset(domain.LangZH, now)
	sum := analytics.ComputePortfolioSummary(ds.Positions, nil, nil)
	guards := domain.EvaluateAllGuardrails(ds.Positions, ds.RiskProfile, nil)

	cfg := DefaultConfig()
	cfg.Mode = ModeWebResearch

	provs := DefaultSearchProviders()
	provs[0].Enabled = false
	provs[2].Enabled = true

	pctx := PortfolioContext{
		Language:        domain.LangZH,
		Currency:        domain.CurrencyCNY,
		Positions:       ds.Positions,
		Summary:         sum,
		Guardrails:      guards,
		RiskProfile:     ds.RiskProfile,
		SearchProviders: provs,
		SearchKeys:      map[SearchProviderID]string{SearchTavily: "tvly-test-key"},
		LLMAPIKey:       "sk-test-key",
	}

	var stepsSeen []string
	var deltaCount int
	msg, err := agent.RunTurn(context.Background(), cfg, pctx, nil, "当前持仓结构健康吗？", ProgressCallbacks{
		OnStep:  func(s string) { stepsSeen = append(stepsSeen, s) },
		OnDelta: func(string) { deltaCount++ },
	})
	if err != nil {
		t.Fatalf("RunTurn: %v", err)
	}
	if msg.Kind != "card" || !strings.Contains(msg.Intro, "6 项风险护栏") {
		t.Fatalf("unexpected card message: %+v", msg)
	}
	if len(msg.SourceLinks) != 1 || msg.SourceLinks[0].Domain != "nasdaq.com" {
		t.Fatalf("expected 1 tavily source link, got %+v", msg.SourceLinks)
	}
	if deltaCount != 0 || len(stepsSeen) < 3 {
		t.Fatalf("expected Turn 1 structured card to suppress raw JSON deltas and emit >=3 progress steps, got deltas=%d steps=%v", deltaCount, stepsSeen)
	}

	// Verify UTF-8 3-byte bullet prefix "• " and markdown bold stripping produce zero mojibake
	paras, bullets := splitProseAndBullets("### 核心观点\n• **保持现金缓冲** 至少 15%\n- 降低外币集中度")
	if len(paras) != 1 || paras[0] != "核心观点" {
		t.Fatalf("unexpected paragraphs: %+v", paras)
	}
	if len(bullets) != 2 || bullets[0] != "保持现金缓冲 至少 15%" || bullets[1] != "降低外币集中度" {
		t.Fatalf("unexpected bullets (UTF-8 check): %+v", bullets)
	}
}

func TestLiveDeepSeekEndToEnd(t *testing.T) {
	apiKey := strings.TrimSpace(os.Getenv("PORTFOLIX_TEST_DEEPSEEK_KEY"))
	if apiKey == "" {
		t.Skip("PORTFOLIX_TEST_DEEPSEEK_KEY not set")
	}

	agent := NewAgent(nil, nil)
	now := time.Now()
	ds := domain.BuildDemoDataset(domain.LangZH, now)
	sum := analytics.ComputePortfolioSummary(ds.Positions, nil, nil)
	guards := domain.EvaluateAllGuardrails(ds.Positions, ds.RiskProfile, nil)

	// 1. VerifyKey rejects invalid key & accepts valid key
	if err := agent.VerifyLLMKey(t.Context(), "https://api.deepseek.com", "deepseek-chat", "sk-invalid-test-key"); err == nil {
		t.Fatalf("expected invalid DeepSeek key to be rejected")
	}
	if err := agent.VerifyLLMKey(t.Context(), "https://api.deepseek.com", "deepseek-chat", apiKey); err != nil {
		t.Fatalf("expected valid DeepSeek key verification to pass, got: %v", err)
	}

	pctx := PortfolioContext{
		Language:      domain.LangZH,
		Currency:      domain.CurrencyCNY,
		Positions:     ds.Positions,
		Summary:       sum,
		Guardrails:    guards,
		RiskProfile:   ds.RiskProfile,
		UnifiedMemory: "偏好低回撤稳健配置，不希望单一美股仓位超过 20%。",
		LLMAPIKey:     apiKey,
	}

	// 2. Turn 1 structured report with deepseek-chat
	cfgChat := DefaultConfig()
	cfgChat.Model = "deepseek-chat"
	cfgChat.Mode = ModeBasic
	var chatSteps []string
	var chatDeltas int
	cardMsg, err := agent.RunTurn(t.Context(), cfgChat, pctx, nil, "请结合当前持仓与风险护栏，给出简明组合诊断。", ProgressCallbacks{
		OnStep:  func(s string) { chatSteps = append(chatSteps, s) },
		OnDelta: func(string) { chatDeltas++ },
	})
	if err != nil {
		t.Fatalf("deepseek-chat Turn 1 failed: %v", err)
	}
	if cardMsg.Kind != "card" || strings.TrimSpace(cardMsg.Intro) == "" {
		t.Fatalf("expected structured report card with intro, got kind=%q intro=%q", cardMsg.Kind, cardMsg.Intro)
	}
	if chatDeltas != 0 {
		t.Fatalf("Turn 1 must not stream raw JSON to OnDelta, got %d deltas", chatDeltas)
	}
	t.Logf("deepseek-chat Turn 1 OK: kind=%s metrics=%d alerts=%d rebalances=%d bullets=%d intro=%q",
		cardMsg.Kind, len(cardMsg.Metrics), len(cardMsg.Alerts), len(cardMsg.Rebalances), len(cardMsg.Bullets), cardMsg.Intro)

	// 3. Turn 2 conversational follow-up prose with deepseek-chat (verifies multi-turn history + memory + live streaming)
	history := []ChatMessage{
		{Role: "user", Text: "请结合当前持仓与风险护栏，给出简明组合诊断。"},
		cardMsg,
	}
	var followDeltas int
	proseMsg, err := agent.RunTurn(t.Context(), cfgChat, pctx, history, "结合我的投研记忆，Apple 仓位是否需要调整？请控制在 100 字以内。", ProgressCallbacks{
		OnDelta: func(string) { followDeltas++ },
	})
	if err != nil {
		t.Fatalf("deepseek-chat Turn 2 follow-up failed: %v", err)
	}
	if proseMsg.Kind != "prose" || followDeltas == 0 || (len(proseMsg.Paragraphs) == 0 && len(proseMsg.Bullets) == 0) {
		t.Fatalf("expected streamed follow-up prose, got kind=%q deltas=%d paras=%d bullets=%d",
			proseMsg.Kind, followDeltas, len(proseMsg.Paragraphs), len(proseMsg.Bullets))
	}
	t.Logf("deepseek-chat Turn 2 Follow-up OK: deltas=%d paras=%d bullets=%d copy=%q",
		followDeltas, len(proseMsg.Paragraphs), len(proseMsg.Bullets), proseMsg.CopyText)

	// 4. deepseek-reasoner reasoning_content progress + structured output check
	cfgReasoner := DefaultConfig()
	cfgReasoner.Model = "deepseek-reasoner"
	cfgReasoner.Mode = ModeBasic
	sawReasoningStep := false
	reasonerMsg, err := agent.RunTurn(t.Context(), cfgReasoner, pctx, history, "一句话总结当前组合最大风险点。", ProgressCallbacks{
		OnStep: func(s string) {
			if strings.Contains(s, "深度推演") {
				sawReasoningStep = true
			}
		},
	})
	if err != nil {
		t.Fatalf("deepseek-reasoner failed: %v", err)
	}
	if strings.TrimSpace(reasonerMsg.CopyText) == "" {
		t.Fatalf("expected non-empty reply from deepseek-reasoner")
	}
	t.Logf("deepseek-reasoner OK: reasoningStep=%v copy=%q", sawReasoningStep, reasonerMsg.CopyText)
}

func TestConcurrentMultiProviderSearchMerge(t *testing.T) {
	sseBody := strings.Join([]string{
		fmt.Sprintf(`data: {"choices":[{"delta":{"content":%q}}]}`, `{"intro":"综合多源公开资讯，持仓风险可控。","metrics":[{"label":"权益+加密","value":"46.0%","sub":"安全","tone":"stock"}],"bullets":["关注美股财报波动。"]}`),
		"data: [DONE]",
	}, "\n\n") + "\n\n"

	mockLLM := &LLMClient{
		client: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				hdr := make(http.Header)
				hdr.Set("Content-Type", "text/event-stream")
				return &http.Response{
					StatusCode: 200,
					Header:     hdr,
					Body:       io.NopCloser(strings.NewReader(sseBody)),
				}, nil
			}),
		},
	}

	mockSearch := &SearchClient{
		client: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				hdr := make(http.Header)
				switch r.URL.Host {
				case "search.parallel.ai":
					hdr.Set("Mcp-Session-Id", "sess-1")
					return &http.Response{
						StatusCode: 200,
						Header:     hdr,
						Body:       io.NopCloser(strings.NewReader(`{"results":[{"title":"Parallel Hit 1","url":"https://parallel.example.com/1","snippet":"p1"},{"title":"Parallel Hit 2","url":"https://parallel.example.com/2","snippet":"p2"}]}`)),
					}, nil
				case "api.tavily.com":
					return &http.Response{
						StatusCode: 200,
						Header:     hdr,
						Body:       io.NopCloser(strings.NewReader(`{"results":[{"title":"Tavily Hit","url":"https://tavily.example.com/1","content":"t1"}]}`)),
					}, nil
				case "api.exa.ai":
					return &http.Response{
						StatusCode: 200,
						Header:     hdr,
						Body:       io.NopCloser(strings.NewReader(`{"results":[{"title":"Exa Hit","url":"https://exa.example.com/1","highlights":["e1"]}]}`)),
					}, nil
				case "api.anysearch.com":
					return &http.Response{
						StatusCode: 200,
						Header:     hdr,
						Body:       io.NopCloser(strings.NewReader(`{"code":0,"data":{"results":[{"title":"AnySearch Hit","url":"https://anysearch.example.com/1","snippet":"a1"}]}}`)),
					}, nil
				default:
					return &http.Response{StatusCode: 404, Header: hdr, Body: io.NopCloser(strings.NewReader(""))}, nil
				}
			}),
		},
		parallelURL: "https://search.parallel.ai/mcp",
		tavilyURL:   "https://api.tavily.com/search",
		exaURL:      "https://api.exa.ai/search",
		anyURL:      "https://api.anysearch.com/v1/search",
	}

	agent := NewAgent(mockLLM, mockSearch)
	ds := domain.BuildDemoDataset(domain.LangZH, time.Now())
	provs := DefaultSearchProviders()
	// Keep Parallel enabled AND enable Tavily, Exa, AnySearch — keyed providers must NOT be starved!
	for i := range provs {
		switch provs[i].ID {
		case SearchParallel, SearchTavily, SearchExa, SearchAnySearch:
			provs[i].Enabled = true
		}
	}
	pctx := PortfolioContext{
		Language:        domain.LangZH,
		Currency:        domain.CurrencyCNY,
		Positions:       ds.Positions,
		Summary:         analytics.ComputePortfolioSummary(ds.Positions, nil, nil),
		Guardrails:      domain.EvaluateAllGuardrails(ds.Positions, ds.RiskProfile, nil),
		RiskProfile:     ds.RiskProfile,
		SearchProviders: provs,
		SearchKeys: map[SearchProviderID]string{
			SearchTavily:    "dummy-tavily",
			SearchExa:       "dummy-exa",
			SearchAnySearch: "dummy-any",
		},
		LLMAPIKey: "dummy-llm",
	}
	cfg := DefaultConfig()
	cfg.Mode = ModeWebResearch
	msg, err := agent.RunTurn(context.Background(), cfg, pctx, nil, "分析当前持仓结构与最新市场风险", ProgressCallbacks{})
	if err != nil {
		t.Fatalf("RunTurn failed: %v", err)
	}
	domains := make(map[string]bool)
	for _, sl := range msg.SourceLinks {
		domains[sl.Domain] = true
	}
	for _, want := range []string{"tavily.example.com", "exa.example.com", "anysearch.example.com", "parallel.example.com"} {
		if !domains[want] {
			t.Fatalf("expected merged source links to include %s, got %+v", want, msg.SourceLinks)
		}
	}
	// Verify keyed providers are prioritized first
	if msg.SourceLinks[0].Domain != "tavily.example.com" {
		t.Fatalf("expected keyed provider Tavily prioritized ahead of Parallel, got first=%+v", msg.SourceLinks[0])
	}
	// Verify step trace mentions contributing providers
	joinedSteps := strings.Join(msg.Steps, " | ")
	for _, name := range []string{"Tavily", "Exa", "AnySearch", "Parallel Search"} {
		if !strings.Contains(joinedSteps, name) {
			t.Fatalf("expected step trace to include provider %q, got %q", name, joinedSteps)
		}
	}
}

func TestLiveSearchProvidersAndFullAIResearch(t *testing.T) {
	dsKey := strings.TrimSpace(os.Getenv("PORTFOLIX_TEST_DEEPSEEK_KEY"))
	tvKey := strings.TrimSpace(os.Getenv("PORTFOLIX_TEST_TAVILY_KEY"))
	exKey := strings.TrimSpace(os.Getenv("PORTFOLIX_TEST_EXA_KEY"))
	asKey := strings.TrimSpace(os.Getenv("PORTFOLIX_TEST_ANYSEARCH_KEY"))
	if dsKey == "" && tvKey == "" && exKey == "" && asKey == "" {
		t.Skip("no PORTFOLIX_TEST_*_KEY env vars set")
	}

	sc := NewSearchClient()
	// 1. Individually probe each configured Search API provider
	checkProvider := func(id SearchProviderID, name, key, query string) {
		if key == "" {
			return
		}
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		start := time.Now()
		hits, err := sc.Search(ctx, id, query, key)
		elapsed := time.Since(start)
		if err != nil {
			t.Errorf("%s live search failed (%v): %v", name, elapsed, err)
			return
		}
		if len(hits) == 0 {
			t.Errorf("%s live search returned 0 hits (%v)", name, elapsed)
			return
		}
		t.Logf("%s live search OK (%v): %d hits, top=%q (%s)", name, elapsed, len(hits), hits[0].Title, hits[0].Domain)
	}

	checkProvider(SearchTavily, "Tavily", tvKey, "Apple AAPL NVIDIA NVDA latest stock market news")
	checkProvider(SearchExa, "Exa", exKey, "Apple AAPL NVIDIA NVDA latest stock market news")
	checkProvider(SearchAnySearch, "AnySearch", asKey, "Apple AAPL NVIDIA NVDA latest stock market news")

	// 2. Full Agent Web Research E2E (Turn 1 structured report + Turn 2 follow-up with citations)
	if dsKey == "" {
		return
	}
	agent := NewAgent(nil, nil)
	ds := domain.BuildDemoDataset(domain.LangZH, time.Now())
	provs := DefaultSearchProviders()
	for i := range provs {
		switch provs[i].ID {
		case SearchParallel:
			provs[i].Enabled = true
		case SearchTavily:
			provs[i].Enabled = tvKey != ""
		case SearchExa:
			provs[i].Enabled = exKey != ""
		case SearchAnySearch:
			provs[i].Enabled = asKey != ""
		}
	}
	pctx := PortfolioContext{
		Language:        domain.LangZH,
		Currency:        domain.CurrencyCNY,
		Positions:       ds.Positions,
		Summary:         analytics.ComputePortfolioSummary(ds.Positions, nil, nil),
		Guardrails:      domain.EvaluateAllGuardrails(ds.Positions, ds.RiskProfile, nil),
		RiskProfile:     ds.RiskProfile,
		UnifiedMemory:   "稳健偏成长风格，希望单只美股不超过 20%，保留至少 15% 现金缓冲。",
		SearchProviders: provs,
		SearchKeys: map[SearchProviderID]string{
			SearchTavily:    tvKey,
			SearchExa:       exKey,
			SearchAnySearch: asKey,
		},
		LLMAPIKey: dsKey,
	}
	cfg := DefaultConfig()
	cfg.Model = "deepseek-chat"
	cfg.Mode = ModeWebResearch

	cardMsg, err := agent.RunTurn(t.Context(), cfg, pctx, nil, "结合最新市场资讯，诊断我当前持仓结构与主要风险点。", ProgressCallbacks{})
	if err != nil {
		t.Fatalf("Full Web Research Turn 1 failed: %v", err)
	}
	if cardMsg.Kind != "card" || len(cardMsg.SourceLinks) == 0 {
		t.Fatalf("expected Web Research Turn 1 card with live SourceLinks, got kind=%q links=%d steps=%v",
			cardMsg.Kind, len(cardMsg.SourceLinks), cardMsg.Steps)
	}
	t.Logf("Web Research Turn 1 OK: steps=%v links=%d metrics=%d rebalances=%d",
		cardMsg.Steps, len(cardMsg.SourceLinks), len(cardMsg.Metrics), len(cardMsg.Rebalances))

	history := []ChatMessage{
		{Role: "user", Text: "结合最新市场资讯，诊断我当前持仓结构与主要风险点。"},
		cardMsg,
	}
	proseMsg, err := agent.RunTurn(t.Context(), cfg, pctx, history, "针对我持有的 AAPL 和 BTC，结合刚检索到的资讯给出 100 字以内的简明操作建议。", ProgressCallbacks{})
	if err != nil {
		t.Fatalf("Full Web Research Turn 2 failed: %v", err)
	}
	if proseMsg.Kind != "prose" || len(proseMsg.SourceLinks) == 0 {
		t.Fatalf("expected Web Research Turn 2 prose with live SourceLinks, got kind=%q links=%d", proseMsg.Kind, len(proseMsg.SourceLinks))
	}
	t.Logf("Web Research Turn 2 OK: steps=%v links=%d copy=%q", proseMsg.Steps, len(proseMsg.SourceLinks), proseMsg.CopyText)
}

func TestFetchModelsAndMarkdownBlockParsing(t *testing.T) {
	// 1. Live-format /v1/models parsing & priority ordering
	mockLLM := &LLMClient{
		client: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path != "/v1/models" {
					t.Fatalf("unexpected path: %s", r.URL.Path)
				}
				body := `{"object":"list","data":[{"id":"deepseek-v3.2"},{"id":"deepseek-chat"},{"id":"deepseek-reasoner"},{"id":"deepseek-chat"}]}`
				return &http.Response{
					StatusCode: 200,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			}),
		},
	}
	models, err := mockLLM.FetchModels(context.Background(), "https://api.deepseek.com", "sk-test")
	if err != nil {
		t.Fatalf("FetchModels failed: %v", err)
	}
	want := []string{"deepseek-reasoner", "deepseek-chat", "deepseek-v3.2"}
	if len(models) != len(want) || models[0] != want[0] || models[1] != want[1] || models[2] != want[2] {
		t.Fatalf("unexpected ordered models: got=%v want=%v", models, want)
	}

	// 2. Ordered Markdown block parsing (headings, numbered items, bullets, plain section titles)
	sample := strings.Join([]string{
		"### 结论",
		"这轮下跌由**多因素共振**导致，并非单一利空 [1]。",
		"暴跌的三个驱动因素",
		"- 1. 杠杆出清：市场结构脆弱 [3]。",
		"2. 资金面转弱：现货 ETF 净流出 [6]。",
		"**对你持仓的意义**",
		"- 你的 BTC 占比 12.3%，仍在护栏内。",
	}, "\n")
	blocks := ParseMarkdownBlocks(sample)
	if len(blocks) != 7 {
		t.Fatalf("expected 7 ordered blocks, got %d: %+v", len(blocks), blocks)
	}
	if blocks[0].Kind != "heading" || blocks[0].Text != "结论" {
		t.Fatalf("block 0 should be heading '结论', got %+v", blocks[0])
	}
	if blocks[1].Kind != "paragraph" || !strings.Contains(blocks[1].Text, "**多因素共振**") {
		t.Fatalf("block 1 should be paragraph preserving **bold**, got %+v", blocks[1])
	}
	if blocks[2].Kind != "heading" || blocks[2].Text != "暴跌的三个驱动因素" {
		t.Fatalf("block 2 plain section title must be heading (not bullet), got %+v", blocks[2])
	}
	if blocks[3].Kind != "ordered" || blocks[3].Marker != "1." {
		t.Fatalf("block 3 '- 1. ...' must normalize to ordered '1.', got %+v", blocks[3])
	}
	if blocks[4].Kind != "ordered" || blocks[4].Marker != "2." {
		t.Fatalf("block 4 '2. ...' must be ordered '2.', got %+v", blocks[4])
	}
	if blocks[5].Kind != "heading" || blocks[5].Text != "对你持仓的意义" {
		t.Fatalf("block 5 bold heading must be heading, got %+v", blocks[5])
	}
	if blocks[6].Kind != "bullet" {
		t.Fatalf("block 6 must be bullet, got %+v", blocks[6])
	}
}
