package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/netproxy"
)

// LLMMessage is a standard role/content chat turn sent to the LLM API.
type LLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// LLMClient streams chat completions from DeepSeek or any OpenAI-compatible endpoint using macOS system proxies.
type LLMClient struct {
	client *http.Client
}

func NewLLMClient() *LLMClient {
	return &LLMClient{
		client: &http.Client{
			Transport: netproxy.Transport(),
			Timeout:   120 * time.Second,
		},
	}
}

func normalizeChatEndpoint(baseURL string) string {
	u := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if u == "" {
		u = "https://api.deepseek.com"
	}
	if strings.HasSuffix(u, "/chat/completions") {
		return u
	}
	if strings.HasSuffix(u, "/v1") {
		return u + "/chat/completions"
	}
	return u + "/v1/chat/completions"
}

// FetchModels fetches the live list of available models from GET <baseURL>/v1/models
// and returns them ordered cleanly with deepseek-reasoner / deepseek-chat prioritized.
func (c *LLMClient) FetchModels(ctx context.Context, baseURL, apiKey string) ([]string, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return nil, errors.New("API Key 不能为空")
	}
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = "https://api.deepseek.com"
	}
	modelsURL := base + "/v1/models"
	if strings.HasSuffix(base, "/v1") {
		modelsURL = base + "/models"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接验证失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, errors.New("API Key 无效或已失效")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("服务返回状态码 %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil, err
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, nil // 2xx auth OK, even if endpoint omits /models list body
	}
	seen := make(map[string]bool)
	var models []string
	for _, m := range payload.Data {
		id := strings.TrimSpace(m.ID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		models = append(models, id)
	}
	sort.SliceStable(models, func(i, j int) bool {
		pi, pj := modelPriority(models[i]), modelPriority(models[j])
		if pi != pj {
			return pi < pj
		}
		return models[i] < models[j]
	})
	return models, nil
}

func modelPriority(id string) int {
	switch id {
	case "deepseek-reasoner":
		return 0
	case "deepseek-chat":
		return 1
	default:
		return 2
	}
}

// VerifyKey validates an API key with a lightweight GET /v1/models request.
func (c *LLMClient) VerifyKey(ctx context.Context, baseURL, model, apiKey string) error {
	_, err := c.FetchModels(ctx, baseURL, apiKey)
	return err
}

// StreamChat streams assistant tokens via SSE, invoking onDelta for each content chunk and respecting ctx cancellation.
func (c *LLMClient) StreamChat(
	ctx context.Context,
	baseURL, model, apiKey string,
	messages []LLMMessage,
	onDelta func(chunk string),
) (string, error) {
	return c.StreamChatWithReasoning(ctx, baseURL, model, apiKey, messages, nil, onDelta)
}

// StreamChatWithReasoning streams SSE chunks from DeepSeek (supporting both deepseek-reasoner reasoning_content and content).
func (c *LLMClient) StreamChatWithReasoning(
	ctx context.Context,
	baseURL, model, apiKey string,
	messages []LLMMessage,
	onReasoning func(chunk string),
	onDelta func(chunk string),
) (string, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return "", errors.New("尚未配置 DeepSeek API Key")
	}
	if model == "" {
		model = "deepseek-reasoner"
	}

	reqBody := map[string]any{
		"model":    model,
		"messages": messages,
		"stream":   true,
	}
	rawBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, normalizeChatEndpoint(baseURL), bytes.NewReader(rawBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+key)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		switch resp.StatusCode {
		case 401, 403:
			return "", errors.New("DeepSeek API Key 无效或无权限")
		case 402:
			return "", errors.New("API 账户余额不足，请检查额度")
		case 429:
			return "", errors.New("请求频率达到上限，请稍后重试")
		default:
			return "", fmt.Errorf("模型服务暂时不可用（HTTP %d）", resp.StatusCode)
		}
	}

	var full strings.Builder
	reader := bufio.NewReaderSize(resp.Body, 64*1024)
	for {
		if ctx.Err() != nil {
			return full.String(), ctx.Err()
		}
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "data:") {
				data := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
				if data == "[DONE]" {
					break
				}
				var chunk struct {
					Choices []struct {
						Delta struct {
							ReasoningContent string `json:"reasoning_content"`
							Content          string `json:"content"`
						} `json:"delta"`
					} `json:"choices"`
				}
				if json.Unmarshal([]byte(data), &chunk) == nil && len(chunk.Choices) > 0 {
					if rc := chunk.Choices[0].Delta.ReasoningContent; rc != "" && onReasoning != nil {
						onReasoning(rc)
					}
					delta := chunk.Choices[0].Delta.Content
					if delta != "" {
						full.WriteString(delta)
						if onDelta != nil {
							onDelta(delta)
						}
					}
				}
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return full.String(), err
		}
	}
	return full.String(), nil
}
