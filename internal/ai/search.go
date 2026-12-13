package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo/netproxy"
	"github.com/google/uuid"
)

const maxSearchBodyBytes = 2 * 1024 * 1024

// SearchResult is a normalized web search hit from any of the 6 providers.
type SearchResult struct {
	Title   string
	URL     string
	Domain  string
	Snippet string
}

// SearchClient executes web searches across all 6 supported providers using macOS system proxies.
type SearchClient struct {
	client      *http.Client
	parallelURL string
	tavilyURL   string
	bochaURL    string
	exaURL      string
	anyURL      string
}

func NewSearchClient() *SearchClient {
	return &SearchClient{
		client: &http.Client{
			Transport: netproxy.Transport(),
			Timeout:   22 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse // Block cross-origin credential leakage on redirects.
			},
		},
		parallelURL: "https://search.parallel.ai/mcp",
		tavilyURL:   "https://api.tavily.com/search",
		bochaURL:    "https://api.bochaai.com/v1/web-search",
		exaURL:      "https://api.exa.ai/search",
		anyURL:      "https://api.anysearch.com/v1/search",
	}
}

// Search queries one search provider and returns deduplicated safe HTTPS results.
func (s *SearchClient) Search(ctx context.Context, provider SearchProviderID, query, apiKey string) ([]SearchResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, errors.New("搜索词为空")
	}
	if len([]rune(q)) > 160 {
		q = string([]rune(q)[:160])
	}
	switch provider {
	case SearchParallel:
		return s.searchParallel(ctx, q)
	case SearchTavily:
		return s.searchTavily(ctx, q, apiKey)
	case SearchBocha:
		return s.searchBocha(ctx, q, apiKey)
	case SearchExa:
		return s.searchExa(ctx, q, apiKey)
	case SearchAnySearch:
		return s.searchAnySearch(ctx, q, apiKey)
	case SearchDeepSeek:
		return nil, nil // Handled via DeepSeek built-in search capability when enabled.
	default:
		return nil, fmt.Errorf("unsupported search provider: %s", provider)
	}
}

func (s *SearchClient) searchParallel(ctx context.Context, query string) ([]SearchResult, error) {
	initBody := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "Portfolix", "version": "0.2"},
		},
	}
	_, hdr, err := s.postJSON(ctx, s.parallelURL, initBody, map[string]string{
		"Accept": "application/json, text/event-stream",
	})
	if err != nil {
		return nil, err
	}
	sessionID := hdr.Get("Mcp-Session-Id")
	if sessionID == "" {
		return nil, errors.New("Parallel MCP 未返回 Session ID")
	}
	mcpHeaders := map[string]string{
		"Accept":               "application/json, text/event-stream",
		"Mcp-Session-Id":       sessionID,
		"MCP-Protocol-Version": "2025-06-18",
	}
	_, _, _ = s.postJSON(ctx, s.parallelURL, map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	}, mcpHeaders)

	callBody := map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "web_search",
			"arguments": map[string]any{
				"objective":      query,
				"search_queries": []string{query},
				"session_id":     strings.ToLower(uuid.NewString()),
			},
		},
	}
	raw, _, err := s.postJSON(ctx, s.parallelURL, callBody, mcpHeaders)
	if err != nil {
		return nil, err
	}
	return extractGenericResults(raw), nil
}

func (s *SearchClient) searchTavily(ctx context.Context, query, apiKey string) ([]SearchResult, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("尚未配置 Tavily API Key")
	}
	raw, _, err := s.postJSON(ctx, s.tavilyURL, map[string]any{
		"api_key":      strings.TrimSpace(apiKey),
		"query":        query,
		"search_depth": "basic",
		"max_results":  6,
	}, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	var out []SearchResult
	for _, r := range resp.Results {
		if sr, ok := sanitizeResult(r.Title, r.URL, r.Content); ok {
			out = append(out, sr)
		}
	}
	return dedupeResults(out), nil
}

func (s *SearchClient) searchBocha(ctx context.Context, query, apiKey string) ([]SearchResult, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("尚未配置博查 API Key")
	}
	raw, _, err := s.postJSON(ctx, s.bochaURL, map[string]any{
		"query":   query,
		"summary": true,
		"count":   6,
	}, map[string]string{
		"Authorization": "Bearer " + strings.TrimSpace(apiKey),
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data struct {
			WebPages struct {
				Value []struct {
					Name    string `json:"name"`
					URL     string `json:"url"`
					Snippet string `json:"snippet"`
					Summary string `json:"summary"`
				} `json:"value"`
			} `json:"webPages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	var out []SearchResult
	for _, r := range resp.Data.WebPages.Value {
		snip := r.Summary
		if snip == "" {
			snip = r.Snippet
		}
		if sr, ok := sanitizeResult(r.Name, r.URL, snip); ok {
			out = append(out, sr)
		}
	}
	return dedupeResults(out), nil
}

func (s *SearchClient) searchExa(ctx context.Context, query, apiKey string) ([]SearchResult, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("尚未配置 Exa API Key")
	}
	raw, _, err := s.postJSON(ctx, s.exaURL, map[string]any{
		"query":      query,
		"type":       "auto",
		"numResults": 6,
		"contents":   map[string]any{"highlights": true},
	}, map[string]string{
		"x-api-key": strings.TrimSpace(apiKey),
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Results []struct {
			Title      string   `json:"title"`
			URL        string   `json:"url"`
			Highlights []string `json:"highlights"`
			Summary    string   `json:"summary"`
			Text       string   `json:"text"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	var out []SearchResult
	for _, r := range resp.Results {
		snip := strings.Join(r.Highlights, " ")
		if snip == "" {
			snip = r.Summary
		}
		if snip == "" {
			snip = r.Text
		}
		if sr, ok := sanitizeResult(r.Title, r.URL, snip); ok {
			out = append(out, sr)
		}
	}
	return dedupeResults(out), nil
}

func (s *SearchClient) searchAnySearch(ctx context.Context, query, apiKey string) ([]SearchResult, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("尚未配置 AnySearch API Key")
	}
	raw, _, err := s.postJSON(ctx, s.anyURL, map[string]any{
		"query":       query,
		"max_results": 6,
	}, map[string]string{
		"Authorization": "Bearer " + strings.TrimSpace(apiKey),
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Code int `json:"code"`
		Data *struct {
			Results []struct {
				Title   string `json:"title"`
				URL     string `json:"url"`
				Snippet string `json:"snippet"`
				Content string `json:"content"`
			} `json:"results"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Code != 0 || resp.Data == nil {
		return nil, errors.New("AnySearch 返回数据无法解析")
	}
	var out []SearchResult
	for _, r := range resp.Data.Results {
		snip := r.Snippet
		if snip == "" {
			snip = r.Content
		}
		if sr, ok := sanitizeResult(r.Title, r.URL, snip); ok {
			out = append(out, sr)
		}
	}
	return dedupeResults(out), nil
}

func (s *SearchClient) postJSON(ctx context.Context, endpoint string, body any, headers map[string]string) ([]byte, http.Header, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Portfolix/0.2")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		// Intentionally do NOT echo raw error bodies (e.g., AnySearch 402 may leak credentials).
		return nil, resp.Header, fmt.Errorf("搜索服务返回状态 %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSearchBodyBytes+1))
	if err != nil {
		return nil, resp.Header, err
	}
	if len(data) > maxSearchBodyBytes {
		return nil, resp.Header, errors.New("搜索响应超出安全大小限制")
	}
	return data, resp.Header, nil
}

func extractGenericResults(raw []byte) []SearchResult {
	var out []SearchResult
	var obj any
	if err := json.Unmarshal(raw, &obj); err != nil {
		// Handle SSE wrapped JSON lines ("data: {...}")
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "data:") {
				var sub any
				if json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data:"))), &sub) == nil {
					walkResults(sub, &out)
				}
			}
		}
		return dedupeResults(out)
	}
	walkResults(obj, &out)
	return dedupeResults(out)
}

func walkResults(v any, out *[]SearchResult) {
	switch node := v.(type) {
	case map[string]any:
		u, _ := node["url"].(string)
		title, _ := node["title"].(string)
		snip, _ := node["snippet"].(string)
		if snip == "" {
			snip, _ = node["content"].(string)
		}
		if u != "" {
			if sr, ok := sanitizeResult(title, u, snip); ok {
				*out = append(*out, sr)
			}
		}
		if text, ok := node["text"].(string); ok && strings.HasPrefix(strings.TrimSpace(text), "{") {
			var nested any
			if json.Unmarshal([]byte(text), &nested) == nil {
				walkResults(nested, out)
			}
		}
		for _, child := range node {
			walkResults(child, out)
		}
	case []any:
		for _, child := range node {
			walkResults(child, out)
		}
	}
}

func sanitizeResult(title, rawURL, snippet string) (SearchResult, bool) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return SearchResult{}, false
	}
	domain := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	t := strings.TrimSpace(title)
	if t == "" {
		t = domain
	}
	sn := strings.TrimSpace(snippet)
	if len([]rune(sn)) > 260 {
		sn = string([]rune(sn)[:260]) + "…"
	}
	return SearchResult{
		Title:   t,
		URL:     u.String(),
		Domain:  domain,
		Snippet: sn,
	}, true
}

func dedupeResults(in []SearchResult) []SearchResult {
	seen := make(map[string]bool)
	var out []SearchResult
	for _, r := range in {
		if seen[r.URL] {
			continue
		}
		seen[r.URL] = true
		out = append(out, r)
		if len(out) >= 8 {
			break
		}
	}
	return out
}
