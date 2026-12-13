package mcpserver

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/storage"
	"github.com/shopspring/decimal"
	_ "modernc.org/sqlite"
)

const (
	ProtocolVersion = "2025-03-26"
	ServerName      = "portfolix"
	ServerVersion   = "0.2.0"
)

type rpcRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id,omitempty"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Server serves read-only JSON-RPC 2.0 MCP requests over stdio against a Portfolix SQLite database.
type Server struct {
	dbPath string
}

func New(dbPath string) *Server {
	if dbPath == "" {
		dbPath = core.DefaultDatabasePath("app.portfolix.mac")
	}
	return &Server{dbPath: dbPath}
}

// ServeStdio reads newline-delimited JSON-RPC requests from in and writes responses to out.
func (s *Server) ServeStdio(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		resp := s.HandleMessage([]byte(line))
		if len(resp) == 0 {
			continue
		}
		if _, err := out.Write(append(resp, '\n')); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// HandleMessage processes one JSON-RPC message and returns the encoded response bytes (or nil for notifications).
func (s *Server) HandleMessage(data []byte) []byte {
	var req rpcRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return encodeResp(rpcResponse{
			JSONRPC: "2.0",
			Error:   &rpcError{Code: -32700, Message: "Parse error"},
		})
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		if req.ID == nil {
			return nil
		}
		return encodeResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32600, Message: "Invalid Request"},
		})
	}
	// Notifications have no ID.
	if req.ID == nil && strings.HasPrefix(req.Method, "notifications/") {
		return nil
	}

	switch req.Method {
	case "initialize":
		return encodeResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": ProtocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": ServerName, "version": ServerVersion},
			},
		})
	case "ping":
		return encodeResp(rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}})
	case "tools/list":
		return encodeResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": toolDefinitions()},
		})
	case "tools/call":
		name, _ := req.Params["name"].(string)
		args, _ := req.Params["arguments"].(map[string]any)
		if args == nil {
			args = map[string]any{}
		}
		res, err := s.callTool(name, args)
		if err != nil {
			return encodeResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"isError": true,
					"content": []map[string]any{{"type": "text", "text": err.Error()}},
				},
			})
		}
		rawText, _ := json.Marshal(res)
		return encodeResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content":           []map[string]any{{"type": "text", "text": string(rawText)}},
				"structuredContent": res,
			},
		})
	default:
		return encodeResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "Method not found"},
		})
	}
}

func encodeResp(r rpcResponse) []byte {
	b, _ := json.Marshal(r)
	return b
}

func (s *Server) openReadOnly() (*sql.DB, error) {
	dsn := "file:" + s.dbPath + "?mode=ro&_pragma=busy_timeout(500)&_pragma=query_only(ON)&_pragma=trusted_schema(OFF)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, errors.New("Local portfolio data is unavailable. Open Portfolix and retry.")
	}
	if _, err := db.Exec(`PRAGMA query_only = ON; PRAGMA trusted_schema = OFF;`); err != nil {
		_ = db.Close()
		return nil, errors.New("Local portfolio data is unavailable. Open Portfolix and retry.")
	}
	var enabled string
	err = db.QueryRow(`SELECT value FROM app_settings WHERE key = ?`, core.MCPAccessSettingKey).Scan(&enabled)
	if err != nil || enabled != "true" {
		_ = db.Close()
		return nil, errors.New("Read access is disabled. Enable MCP Server in Portfolix settings first.")
	}
	return db, nil
}

func (s *Server) callTool(name string, args map[string]any) (map[string]any, error) {
	db, err := s.openReadOnly()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	switch name {
	case "get_data_status":
		return s.toolDataStatus(ctx, db)
	case "get_portfolio_summary":
		return s.toolPortfolioSummary(ctx, db)
	case "list_holdings":
		return s.toolListHoldings(ctx, db, args)
	case "list_transactions":
		return s.toolListTransactions(ctx, db, args)
	case "list_closed_holdings":
		return s.toolListClosedHoldings(ctx, db, args)
	case "get_daily_profit":
		return s.toolDailyProfit(ctx, db, args)
	case "get_portfolio_history":
		return s.toolPortfolioHistory(ctx, db, args)
	case "get_asset_price_history":
		return s.toolAssetPriceHistory(ctx, db, args)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

func (s *Server) toolDataStatus(ctx context.Context, db *sql.DB) (map[string]any, error) {
	var minPort, maxPort, lastFetch sql.NullString
	var holdingCount int
	_ = db.QueryRowContext(ctx, `SELECT MIN(snapshot_date), MAX(snapshot_date) FROM portfolio_snapshots`).Scan(&minPort, &maxPort)
	_ = db.QueryRowContext(ctx, `SELECT MAX(fetched_at) FROM latest_quotes`).Scan(&lastFetch)
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM positions`).Scan(&holdingCount)
	now := time.Now()
	zone, _ := now.Zone()
	return map[string]any{
		"local_date":                  now.Format("2006-01-02"),
		"time_zone":                   zone,
		"holding_count":               holdingCount,
		"portfolio_history_start":     nullStr(minPort),
		"portfolio_history_end":       nullStr(maxPort),
		"last_quote_fetched_at":       nullStr(lastFetch),
		"refreshes_prices":            false,
	}, nil
}

func (s *Server) toolPortfolioSummary(ctx context.Context, db *sql.DB) (map[string]any, error) {
	var holdingCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM positions`).Scan(&holdingCount)
	var snapDate, tv, tc, tp, pr, uAt string
	err := db.QueryRowContext(ctx, `SELECT snapshot_date, total_value_cny, total_cost_cny, total_profit_cny, profit_rate, updated_at FROM portfolio_snapshots ORDER BY snapshot_date DESC LIMIT 1`).
		Scan(&snapDate, &tv, &tc, &tp, &pr, &uAt)
	if errors.Is(err, sql.ErrNoRows) {
		return map[string]any{
			"holding_count": holdingCount,
			"snapshot":      nil,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"holding_count":    holdingCount,
		"snapshot_date":    snapDate,
		"total_value_cny":  tv,
		"total_cost_cny":   tc,
		"total_profit_cny": tp,
		"profit_rate":      pr,
		"updated_at":       uAt,
	}, nil
}

func (s *Server) toolListHoldings(ctx context.Context, db *sql.DB, args map[string]any) (map[string]any, error) {
	limit := intArg(args, "limit", 50, 1, 200)
	offset := intArg(args, "offset", 0, 0, 10000)
	query := strings.TrimSpace(strArg(args, "query"))

	sqlStr := `
		SELECT p.id, a.name, a.symbol, a.category, a.quote_currency,
		       p.quantity, p.total_cost, p.average_cost,
		       COALESCE(q.price, p.average_cost), COALESCE(q.source, ''), COALESCE(q.freshness, ''), COALESCE(q.fetched_at, p.updated_at)
		FROM positions p
		INNER JOIN assets a ON a.id = p.asset_id
		LEFT JOIN latest_quotes q ON q.asset_id = a.id
	`
	var params []any
	if query != "" {
		like := "%" + query + "%"
		sqlStr += ` WHERE a.name LIKE ? OR a.symbol LIKE ? `
		params = append(params, like, like)
	}
	sqlStr += ` ORDER BY p.created_at ASC LIMIT ? OFFSET ?`
	params = append(params, limit, offset)

	rows, err := db.QueryContext(ctx, sqlStr, params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []map[string]any{}
	for rows.Next() {
		var id, name, sym, cat, cur, qty, tc, ac, price, src, fresh, fetched string
		if err := rows.Scan(&id, &name, &sym, &cat, &cur, &qty, &tc, &ac, &price, &src, &fresh, &fetched); err != nil {
			return nil, err
		}
		qDec, _ := decimal.NewFromString(qty)
		pDec, _ := decimal.NewFromString(price)
		rate := core.RateFromCNY(cur)
		mvCNY := decimal.Zero
		if rate.IsPositive() {
			mvCNY = qDec.Mul(pDec).Div(rate)
		}
		items = append(items, map[string]any{
			"asset_id":         id,
			"name":             name,
			"symbol":           sym,
			"category":         cat,
			"quote_currency":   cur,
			"quantity":         qty,
			"total_cost":       tc,
			"average_cost":     ac,
			"latest_price":     price,
			"market_value_cny": mvCNY.StringFixed(2),
			"source":           src,
			"freshness":        fresh,
			"fetched_at":       fetched,
		})
	}
	return map[string]any{
		"items":  items,
		"count":  len(items),
		"limit":  limit,
		"offset": offset,
	}, nil
}

func (s *Server) toolListTransactions(ctx context.Context, db *sql.DB, args map[string]any) (map[string]any, error) {
	limit := intArg(args, "limit", 50, 1, 200)
	offset := intArg(args, "offset", 0, 0, 10000)
	query := strings.ToLower(strings.TrimSpace(strArg(args, "query")))

	rows, err := db.QueryContext(ctx, `SELECT payload_json FROM position_trades ORDER BY trade_date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	all := []map[string]any{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			continue
		}
		var m map[string]any
		if json.Unmarshal([]byte(raw), &m) != nil {
			continue
		}
		if m["reversedAt"] != nil {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(raw), query) {
			continue
		}
		all = append(all, m)
	}
	start := min(offset, len(all))
	end := min(start+limit, len(all))
	return map[string]any{
		"items":  all[start:end],
		"total":  len(all),
		"limit":  limit,
		"offset": offset,
	}, nil
}

func (s *Server) toolListClosedHoldings(ctx context.Context, db *sql.DB, args map[string]any) (map[string]any, error) {
	limit := intArg(args, "limit", 50, 1, 200)
	offset := intArg(args, "offset", 0, 0, 10000)
	query := strings.ToLower(strings.TrimSpace(strArg(args, "query")))

	rows, err := db.QueryContext(ctx, `SELECT payload_json FROM position_closures WHERE reversed_at IS NULL ORDER BY trade_date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	all := []map[string]any{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			continue
		}
		var m map[string]any
		if json.Unmarshal([]byte(raw), &m) != nil {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(raw), query) {
			continue
		}
		all = append(all, m)
	}
	start := min(offset, len(all))
	end := min(start+limit, len(all))
	return map[string]any{
		"items":  all[start:end],
		"total":  len(all),
		"limit":  limit,
		"offset": offset,
	}, nil
}

func (s *Server) toolDailyProfit(ctx context.Context, db *sql.DB, args map[string]any) (map[string]any, error) {
	startDate, endDate, err := dateRangeArg(args)
	if err != nil {
		return nil, err
	}
	repo, err := storage.Open(s.dbPath)
	if err != nil {
		return nil, err
	}
	defer repo.Close()

	pts, err := repo.ComputeDailyProfitHistory()
	if err != nil {
		return nil, err
	}
	items := []map[string]any{}
	for _, p := range pts {
		if p.Date >= startDate && p.Date <= endDate {
			items = append(items, map[string]any{
				"date":       p.Date,
				"profit_cny": p.ProfitCNY.StringFixed(2),
				"incomplete": p.Incomplete,
			})
		}
	}
	return map[string]any{
		"start_date":  startDate,
		"end_date":    endDate,
		"items":       items,
		"calculation": "Recorded unit-value changes with buy/sell timing and fee adjustments. Includes FX changes; not time-weighted account returns. Missing price baselines are not inferred.",
	}, nil
}

func (s *Server) toolPortfolioHistory(ctx context.Context, db *sql.DB, args map[string]any) (map[string]any, error) {
	startDate, endDate, err := dateRangeArg(args)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx,
		`SELECT snapshot_date, total_value_cny, total_cost_cny, total_profit_cny, profit_rate, updated_at
		 FROM portfolio_snapshots WHERE snapshot_date >= ? AND snapshot_date <= ? ORDER BY snapshot_date ASC`,
		startDate, endDate,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []map[string]any{}
	for rows.Next() {
		var d, tv, tc, tp, pr, uAt string
		if err := rows.Scan(&d, &tv, &tc, &tp, &pr, &uAt); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{
			"date":             d,
			"total_value_cny":  tv,
			"total_cost_cny":   tc,
			"total_profit_cny": tp,
			"profit_rate":      pr,
			"updated_at":       uAt,
		})
	}
	return map[string]any{
		"start_date": startDate,
		"end_date":   endDate,
		"items":      items,
	}, nil
}

func (s *Server) toolAssetPriceHistory(ctx context.Context, db *sql.DB, args map[string]any) (map[string]any, error) {
	assetID := strings.TrimSpace(strArg(args, "asset_id"))
	if assetID == "" {
		return nil, errors.New("Invalid arguments. asset_id is required.")
	}
	startDate, endDate, err := dateRangeArg(args)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx,
		`SELECT snapshot_date, name, symbol, category, quote_currency, quantity, average_cost, latest_price, market_value_cny, source, freshness
		 FROM asset_price_snapshots WHERE asset_id = ? AND snapshot_date >= ? AND snapshot_date <= ? ORDER BY snapshot_date ASC`,
		assetID, startDate, endDate,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []map[string]any{}
	for rows.Next() {
		var d, name, sym, cat, cur, qty, ac, lp, mv, src, fresh string
		if err := rows.Scan(&d, &name, &sym, &cat, &cur, &qty, &ac, &lp, &mv, &src, &fresh); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{
			"date":             d,
			"name":             name,
			"symbol":           sym,
			"category":         cat,
			"quote_currency":   cur,
			"quantity":         qty,
			"average_cost":     ac,
			"latest_price":     lp,
			"market_value_cny": mv,
			"source":           src,
			"freshness":        fresh,
		})
	}
	return map[string]any{
		"asset_id":   assetID,
		"start_date": startDate,
		"end_date":   endDate,
		"items":      items,
	}, nil
}

func dateRangeArg(args map[string]any) (string, string, error) {
	now := time.Now()
	endStr := strings.TrimSpace(strArg(args, "end_date"))
	if endStr == "" {
		endStr = now.Format("2006-01-02")
	}
	startStr := strings.TrimSpace(strArg(args, "start_date"))
	if startStr == "" {
		startStr = now.AddDate(0, 0, -30).Format("2006-01-02")
	}
	sTime, err1 := time.Parse("2006-01-02", startStr)
	eTime, err2 := time.Parse("2006-01-02", endStr)
	if err1 != nil || err2 != nil || eTime.Before(sTime) || eTime.Sub(sTime) > 366*24*time.Hour {
		return "", "", errors.New("Invalid arguments. Use YYYY-MM-DD dates spanning at most 366 days.")
	}
	return startStr, endStr, nil
}

func strArg(args map[string]any, key string) string {
	v, _ := args[key].(string)
	return v
}

func intArg(args map[string]any, key string, fallback, lo, hi int) int {
	raw, ok := args[key]
	if !ok {
		return fallback
	}
	var v int
	switch n := raw.(type) {
	case float64:
		v = int(n)
	case int:
		v = n
	default:
		return fallback
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func nullStr(ns sql.NullString) any {
	if !ns.Valid {
		return nil
	}
	return ns.String
}

func toolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "get_data_status",
			"description": "Start here: local date/time zone, available history date ranges and last quote fetch time. Does not refresh prices.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "get_portfolio_summary",
			"description": "Latest persisted CNY portfolio snapshot and holding count. Does not refresh prices.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "list_holdings",
			"description": "Find holdings by optional name/symbol query; paginated current quantities, costs and cached quotes with currency and freshness.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":  map[string]any{"type": "string"},
					"limit":  map[string]any{"type": "integer"},
					"offset": map[string]any{"type": "integer"},
				},
			},
		},
		{
			"name":        "list_transactions",
			"description": "Read-only paginated transactions (additions, cash-funded purchases, partial/full sales, cash withdrawals). No writes or trading.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":  map[string]any{"type": "string"},
					"limit":  map[string]any{"type": "integer"},
					"offset": map[string]any{"type": "integer"},
				},
			},
		},
		{
			"name":        "list_closed_holdings",
			"description": "Read-only sale records for assets no longer held. Paginated name/symbol query.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":  map[string]any{"type": "string"},
					"limit":  map[string]any{"type": "integer"},
					"offset": map[string]any{"type": "integer"},
				},
			},
		},
		{
			"name":        "get_daily_profit",
			"description": "Daily CNY P/L using the same price-change calculation as Portfolix. Not account cash-flow returns.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"start_date": map[string]any{"type": "string"},
					"end_date":   map[string]any{"type": "string"},
				},
			},
		},
		{
			"name":        "get_portfolio_history",
			"description": "Stored daily CNY portfolio snapshots. Missing dates are omitted, not filled with zero.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"start_date": map[string]any{"type": "string"},
					"end_date":   map[string]any{"type": "string"},
				},
			},
		},
		{
			"name":        "get_asset_price_history",
			"description": "Stored daily price snapshots for a single asset_id over a date range (max 366 days).",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"asset_id"},
				"properties": map[string]any{
					"asset_id":   map[string]any{"type": "string"},
					"start_date": map[string]any{"type": "string"},
					"end_date":   map[string]any{"type": "string"},
				},
			},
		},
	}
}
