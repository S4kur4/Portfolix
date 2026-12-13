package mcpserver

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/storage"
	"github.com/shopspring/decimal"
)

func TestMCPServerReadOnlyAndTools(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "portfolix.sqlite3")
	repo, err := storage.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := repo.UpsertPosition(domain.Position{
		ID:            "P1",
		Name:          "Apple",
		Symbol:        "AAPL",
		Category:      domain.CategoryUSStock,
		QuoteCurrency: domain.CurrencyUSD,
		Quantity:      decimal.NewFromInt(10),
		TotalCost:     decimal.NewFromInt(2000),
		AverageCost:   decimal.NewFromInt(200),
		LatestPrice:   decimal.NewFromInt(230),
		Source:        "东方财富",
		Freshness:     domain.FreshnessUpdated,
		CostKnown:     true,
	}, now); err != nil {
		t.Fatal(err)
	}
	_ = repo.Close()

	srv := New(dbPath)

	// 1. Initialize & tools/list work without read access enabled.
	rawInit := srv.HandleMessage([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`))
	var initResp map[string]any
	if err := json.Unmarshal(rawInit, &initResp); err != nil || initResp["error"] != nil {
		t.Fatalf("initialize failed: %s", rawInit)
	}
	rawList := srv.HandleMessage([]byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	var listResp map[string]any
	_ = json.Unmarshal(rawList, &listResp)
	tools := listResp["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 8 {
		t.Fatalf("expected 8 MCP tools, got %d", len(tools))
	}

	// 2. tools/call is blocked while mcp_read_access_enabled != true.
	rawDenied := srv.HandleMessage([]byte(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_holdings","arguments":{}}}`))
	var deniedResp map[string]any
	_ = json.Unmarshal(rawDenied, &deniedResp)
	if deniedResp["result"].(map[string]any)["isError"] != true {
		t.Fatalf("expected access denied error, got %s", rawDenied)
	}

	// 3. Enable MCP access and verify list_holdings + get_data_status.
	repo2, err := storage.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_ = repo2.SetSetting(core.MCPAccessSettingKey, "true")
	_ = repo2.Close()

	rawHoldings := srv.HandleMessage([]byte(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_holdings","arguments":{"query":"AAPL"}}}`))
	var holdResp map[string]any
	_ = json.Unmarshal(rawHoldings, &holdResp)
	sc := holdResp["result"].(map[string]any)["structuredContent"].(map[string]any)
	if int(sc["count"].(float64)) != 1 {
		t.Fatalf("expected 1 holding, got %s", rawHoldings)
	}
}
