package market

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/egoist/mygo/netproxy"
	"github.com/shopspring/decimal"
	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	maxResponseBytes = 4 * 1024 * 1024
	browserUA        = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

var (
	re6Digits = regexp.MustCompile(`^\d{6}$`)
	reBShare  = regexp.MustCompile(`^(900|200)\d{3}$`)
	reHK      = regexp.MustCompile(`^\d{1,5}(\.HK)?$`)
	reUS      = regexp.MustCompile(`^[A-Z][A-Z0-9.-]{0,11}$`)
	reCrypto  = regexp.MustCompile(`^[A-Z0-9]{1,20}[-/][A-Z0-9]{1,20}$`)
	reETF     = regexp.MustCompile(`^(159|510|511|512|513|515|516|517|518|520|560|561|562|563|564|588|589)\d{3}$`)
)

// AssetCandidate represents a resolved or searchable market asset candidate.
type AssetCandidate struct {
	Name           string
	Symbol         string
	Category       domain.AssetCategory
	QuoteCurrency  domain.DisplayCurrency
	LatestPrice    *decimal.Decimal
	UpstreamSource string
	QuoteTime      string
}

// Adapter fetches quotes and searches assets across EastMoney, Tencent, Fund APIs, and OKX using macOS system proxies.
type Adapter struct {
	client       *http.Client
	emBaseURL    string
	tencentBase  string
	okxBaseURL   string
	fundGZBase   string
	fundLSJZBase string

	mu            sync.Mutex
	okxCache      []okxInstrument
	okxCacheUntil time.Time
}

type okxInstrument struct {
	InstID   string `json:"instId"`
	BaseCcy  string `json:"baseCcy"`
	QuoteCcy string `json:"quoteCcy"`
	State    string `json:"state"`
}

// NewAdapter constructs a production market data adapter honoring macOS system proxy settings.
func NewAdapter() *Adapter {
	return &Adapter{
		client: &http.Client{
			Transport: netproxy.Transport(),
			Timeout:   12 * time.Second,
		},
		emBaseURL:    "https://push2.eastmoney.com",
		tencentBase:  "https://qt.gtimg.cn",
		okxBaseURL:   "https://www.okx.com",
		fundGZBase:   "https://fundgz.1234567.com.cn",
		fundLSJZBase: "https://api.fund.eastmoney.com",
	}
}

// SupportsAutomaticQuote reports whether an asset supports live quote refresh.
func SupportsAutomaticQuote(pos domain.Position) bool {
	sym := strings.ToUpper(strings.TrimSpace(pos.Symbol))
	switch pos.Category {
	case domain.CategoryCash:
		return false
	case domain.CategoryCrypto:
		return reCrypto.MatchString(sym)
	case domain.CategoryFund:
		return re6Digits.MatchString(sym)
	case domain.CategoryHKStock:
		return reHK.MatchString(sym) && EastMoneySECID(sym, pos.Category) != ""
	default:
		return EastMoneySECID(sym, pos.Category) != ""
	}
}

// EastMoneySECID maps a symbol + category into EastMoney's secid format (e.g. 105.AAPL, 116.00700, 1.600036).
func EastMoneySECID(symbol string, cat domain.AssetCategory) string {
	norm := strings.ToUpper(strings.TrimSpace(symbol))
	switch cat {
	case domain.CategoryCNStock:
		if !re6Digits.MatchString(norm) {
			return ""
		}
		if reETF.MatchString(norm) {
			if strings.HasPrefix(norm, "5") {
				return "1." + norm
			}
			return "0." + norm
		}
		if strings.HasPrefix(norm, "6") {
			return "1." + norm
		}
		if strings.HasPrefix(norm, "0") || strings.HasPrefix(norm, "3") || strings.HasPrefix(norm, "4") || strings.HasPrefix(norm, "8") || strings.HasPrefix(norm, "9") {
			return "0." + norm
		}
		return ""
	case domain.CategoryBStock:
		if !reBShare.MatchString(norm) {
			return ""
		}
		if strings.HasPrefix(norm, "900") {
			return "1." + norm
		}
		return "0." + norm
	case domain.CategoryHKStock:
		code := strings.TrimLeft(strings.TrimSuffix(norm, ".HK"), "0")
		if code == "" {
			code = "0"
		}
		if len(code) > 5 {
			code = code[len(code)-5:]
		}
		return fmt.Sprintf("116.%05s", code)
	case domain.CategoryUSStock:
		sym := core.NormalizeUSSymbol(norm)
		if !reUS.MatchString(sym) {
			return ""
		}
		return "105." + sym
	case domain.CategoryFund:
		if !reETF.MatchString(norm) {
			return ""
		}
		if strings.HasPrefix(norm, "5") {
			return "1." + norm
		}
		return "0." + norm
	default:
		return ""
	}
}

// SearchAssets searches matching assets by keyword and optional category filter.
func (a *Adapter) SearchAssets(ctx context.Context, rawKeyword string, cat domain.AssetCategory) ([]AssetCandidate, error) {
	kw := strings.TrimSpace(rawKeyword)
	if kw == "" || len([]rune(kw)) > 64 {
		return nil, errors.New("搜索关键字长度无效")
	}

	if cat == domain.CategoryCash {
		return searchCashCandidates(kw), nil
	}
	if cat == domain.CategoryCrypto {
		return a.searchOKX(ctx, kw)
	}

	var results []AssetCandidate

	if em, err := a.searchEastMoney(ctx, kw, cat); err == nil {
		results = append(results, em...)
	}
	if cat == "" || cat == domain.CategoryFund || cat == domain.CategoryCNStock {
		if funds, err := a.searchEastMoneyFunds(ctx, kw, cat); err == nil {
			results = append(results, funds...)
		}
	}
	if cat == "" || cat == domain.CategoryCrypto {
		if shouldSearchOKX(kw) {
			if okxItems, err := a.searchOKX(ctx, kw); err == nil {
				results = append(okxItems, results...)
			}
		}
	}
	// Only append curated real US aliases (e.g. "NVIDIA" -> NVDA, "Bilibili" -> BILI) when EastMoney Suggest
	// does not surface the primary ticker by English name; never fabricate unverified tickers from arbitrary text.
	results = append(results, verifiedAliasCandidates(kw, cat)...)

	seen := make(map[string]bool)
	var dedup []AssetCandidate
	for _, c := range results {
		if cat != "" && c.Category != cat {
			continue
		}
		key := string(c.Category) + ":" + strings.ToUpper(c.Symbol)
		if seen[key] {
			continue
		}
		seen[key] = true
		dedup = append(dedup, c)
		if len(dedup) >= 12 {
			break
		}
	}
	return dedup, nil
}

// ResolveQuote fetches the latest market quote for a candidate.
func (a *Adapter) ResolveQuote(ctx context.Context, cand AssetCandidate) (AssetCandidate, error) {
	switch cand.Category {
	case domain.CategoryCash:
		one := decimal.NewFromInt(1)
		cand.LatestPrice = &one
		cand.UpstreamSource = "面值"
		cand.QuoteTime = time.Now().Format("2006-01-02 15:04")
		return cand, nil
	case domain.CategoryCrypto:
		return a.resolveOKXQuote(ctx, cand)
	case domain.CategoryFund:
		if reETF.MatchString(strings.ToUpper(strings.TrimSpace(cand.Symbol))) {
			if q, err := a.resolveStockQuote(ctx, cand); err == nil {
				return q, nil
			}
		}
		return a.resolveFundQuote(ctx, cand)
	default:
		return a.resolveStockQuote(ctx, cand)
	}
}

// resolveStockQuote tries EastMoney first and automatically falls back to Tencent qt.gtimg.cn
// (handles networks/proxies where push2.eastmoney.com drops connections with EOF).
func (a *Adapter) resolveStockQuote(ctx context.Context, cand AssetCandidate) (AssetCandidate, error) {
	q, emErr := a.resolveEastMoneyQuote(ctx, cand)
	if emErr == nil {
		return q, nil
	}
	if tq, tErr := a.resolveTencentQuote(ctx, cand); tErr == nil {
		return tq, nil
	}
	return cand, emErr
}

// TencentQuoteCode maps a symbol + category into Tencent qt.gtimg.cn code (e.g. sz300308, sh600036, hk00700, usAAPL).
func TencentQuoteCode(symbol string, cat domain.AssetCategory) string {
	norm := strings.ToUpper(strings.TrimSpace(symbol))
	switch cat {
	case domain.CategoryCNStock:
		if !re6Digits.MatchString(norm) {
			return ""
		}
		if reETF.MatchString(norm) {
			if strings.HasPrefix(norm, "5") {
				return "sh" + norm
			}
			return "sz" + norm
		}
		if strings.HasPrefix(norm, "6") {
			return "sh" + norm
		}
		if strings.HasPrefix(norm, "0") || strings.HasPrefix(norm, "3") {
			return "sz" + norm
		}
		if strings.HasPrefix(norm, "4") || strings.HasPrefix(norm, "8") || strings.HasPrefix(norm, "92") {
			return "bj" + norm
		}
		return ""
	case domain.CategoryBStock:
		if !reBShare.MatchString(norm) {
			return ""
		}
		if strings.HasPrefix(norm, "900") {
			return "sh" + norm
		}
		return "sz" + norm
	case domain.CategoryHKStock:
		code := strings.TrimLeft(strings.TrimSuffix(norm, ".HK"), "0")
		if code == "" {
			code = "0"
		}
		if len(code) > 5 {
			code = code[len(code)-5:]
		}
		return fmt.Sprintf("hk%05s", code)
	case domain.CategoryUSStock:
		sym := core.NormalizeUSSymbol(norm)
		if !reUS.MatchString(sym) {
			return ""
		}
		return "us" + sym
	case domain.CategoryFund:
		if !reETF.MatchString(norm) {
			return ""
		}
		if strings.HasPrefix(norm, "5") {
			return "sh" + norm
		}
		return "sz" + norm
	default:
		return ""
	}
}

func (a *Adapter) resolveTencentQuote(ctx context.Context, cand AssetCandidate) (AssetCandidate, error) {
	qCode := TencentQuoteCode(cand.Symbol, cand.Category)
	if qCode == "" {
		return cand, errors.New("无法识别腾讯行情代码")
	}
	base := a.tencentBase
	if base == "" {
		base = "https://qt.gtimg.cn"
	}
	endpoint := fmt.Sprintf("%s/q=%s", strings.TrimRight(base, "/"), url.QueryEscape(qCode))
	body, err := a.get(ctx, endpoint, map[string]string{
		"User-Agent": browserUA,
		"Referer":    "https://gu.qq.com/",
	})
	if err != nil {
		return cand, err
	}
	// Decode GBK payload cleanly to UTF-8.
	decoded, decErr := simplifiedchinese.GBK.NewDecoder().Bytes(body)
	text := string(body)
	if decErr == nil {
		text = string(decoded)
	}
	qStart := strings.Index(text, `"`)
	qEnd := strings.LastIndex(text, `"`)
	if qStart < 0 || qEnd <= qStart+1 {
		return cand, errors.New("腾讯行情返回内容为空")
	}
	fields := strings.Split(text[qStart+1:qEnd], "~")
	if len(fields) < 5 {
		return cand, errors.New("腾讯行情字段不完整")
	}
	price, err := decimal.NewFromString(strings.TrimSpace(fields[3]))
	if err != nil || !price.IsPositive() {
		price, err = decimal.NewFromString(strings.TrimSpace(fields[4]))
		if err != nil || !price.IsPositive() {
			return cand, errors.New("腾讯行情未返回有效最新价")
		}
	}
	cand.LatestPrice = &price
	cand.UpstreamSource = "腾讯行情"
	if nm := strings.TrimSpace(fields[1]); nm != "" && cand.Name == "" {
		cand.Name = nm
	}
	cand.QuoteTime = time.Now().Format("2006-01-02 15:04")
	if len(fields) > 30 {
		if ts := parseTencentQuoteTime(strings.TrimSpace(fields[30])); ts != "" {
			cand.QuoteTime = ts
		}
	}
	return cand, nil
}

func parseTencentQuoteTime(raw string) string {
	if raw == "" {
		return ""
	}
	for _, layout := range []string{"20061207150405", "20060102150405", "2006-01-02 15:04:05", "2006/01/02 15:04:05"} {
		if layout == "20061207150405" {
			continue
		}
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t.Format("2006-01-02 15:04")
		}
	}
	return ""
}

// RefreshPosition fetches the latest quote for a holding and returns the updated Position.
func (a *Adapter) RefreshPosition(ctx context.Context, pos domain.Position, now time.Time) (domain.Position, error) {
	if !SupportsAutomaticQuote(pos) {
		return pos, nil
	}
	resolved, err := a.ResolveQuote(ctx, AssetCandidate{
		Name:          pos.Name,
		Symbol:        pos.Symbol,
		Category:      pos.Category,
		QuoteCurrency: pos.QuoteCurrency,
	})
	if err != nil || resolved.LatestPrice == nil || !resolved.LatestPrice.IsPositive() {
		if err == nil {
			err = errors.New("未获取到有效行情价格")
		}
		return pos, err
	}

	prevFetched := pos.FetchedAt
	var prevPtr *time.Time
	if !prevFetched.IsZero() {
		prevPtr = &prevFetched
	}
	pf, _ := resolved.LatestPrice.Float64()

	updated := pos
	updated.LatestPrice = *resolved.LatestPrice
	if resolved.UpstreamSource != "" {
		updated.Source = resolved.UpstreamSource
	}
	if resolved.QuoteTime != "" {
		updated.QuoteTime = resolved.QuoteTime
	} else {
		updated.QuoteTime = now.Format("2006-01-02 15:04")
	}
	updated.FetchedAt = now
	updated.UpdatedAt = now
	updated.Freshness = domain.FreshnessUpdated
	updated.WeeklyTrend = core.MergeDailyPriceTrend(pos.WeeklyTrend, pf, prevPtr, now, 7, now.Location())
	return updated, nil
}

func (a *Adapter) resolveEastMoneyQuote(ctx context.Context, cand AssetCandidate) (AssetCandidate, error) {
	secid := EastMoneySECID(cand.Symbol, cand.Category)
	if secid == "" {
		return cand, errors.New("无法识别资产代码")
	}
	base := a.emBaseURL
	if base == "" {
		base = "https://push2.eastmoney.com"
	}
	endpoint := fmt.Sprintf("%s/api/qt/stock/get?secid=%s&fields=f43,f57,f58,f59,f60,f86", strings.TrimRight(base, "/"), url.QueryEscape(secid))
	body, err := a.get(ctx, endpoint, map[string]string{
		"User-Agent": browserUA,
		"Referer":    "https://quote.eastmoney.com/",
	})
	if err != nil {
		return cand, err
	}
	var resp struct {
		Data *struct {
			F43 json.RawMessage `json:"f43"`
			F57 string          `json:"f57"`
			F58 string          `json:"f58"`
			F59 int             `json:"f59"`
			F60 json.RawMessage `json:"f60"`
			F86 int64           `json:"f86"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || resp.Data == nil {
		return cand, errors.New("东方财富返回数据无效")
	}
	rawPrice := parseEMPrice(resp.Data.F43)
	if !rawPrice.IsPositive() {
		rawPrice = parseEMPrice(resp.Data.F60)
	}
	if !rawPrice.IsPositive() {
		return cand, errors.New("未返回有效最新价")
	}
	prec := resp.Data.F59
	if prec < 0 || prec > 6 {
		prec = 2
	}
	price := rawPrice.Shift(int32(-prec))
	cand.LatestPrice = &price
	cand.UpstreamSource = "东方财富"
	if resp.Data.F58 != "" && cand.Name == "" {
		cand.Name = resp.Data.F58
	}
	if resp.Data.F86 > 1_000_000_000 {
		cand.QuoteTime = time.Unix(resp.Data.F86, 0).Format("2006-01-02 15:04")
	} else {
		cand.QuoteTime = time.Now().Format("2006-01-02 15:04")
	}
	return cand, nil
}

func (a *Adapter) resolveFundQuote(ctx context.Context, cand AssetCandidate) (AssetCandidate, error) {
	code := strings.TrimSpace(cand.Symbol)
	if !re6Digits.MatchString(code) {
		return cand, errors.New("基金代码格式无效")
	}

	// Tier 1: Official EastMoney Historical NAV API (reliable for all mutual funds including bond funds where fundgz 404s).
	var firstErr error
	if q, err := a.resolveFundLatestNetValue(ctx, cand); err == nil {
		return q, nil
	} else {
		firstErr = err
	}

	// Tier 2: Tiantian Fund intraday estimate JSONP (strictly validate jsonpgz(...) envelope so HTML 404 pages never parse as JSON).
	if q, err := a.resolveFundGZQuote(ctx, cand); err == nil {
		return q, nil
	}

	// Tier 3: EastMoney FundSearchAPI fallback (returns DWJZ for exact 6-digit fund code).
	if matches, err := a.searchEastMoneyFunds(ctx, code, domain.CategoryFund); err == nil {
		for _, m := range matches {
			if m.Symbol == code && m.LatestPrice != nil && m.LatestPrice.IsPositive() {
				cand.LatestPrice = m.LatestPrice
				if cand.Name == "" && m.Name != "" {
					cand.Name = m.Name
				}
				cand.UpstreamSource = "东方财富"
				if m.QuoteTime != "" {
					cand.QuoteTime = m.QuoteTime
				} else {
					cand.QuoteTime = time.Now().Format("2006-01-02 15:04")
				}
				return cand, nil
			}
		}
	}

	if firstErr != nil {
		return cand, firstErr
	}
	return cand, errors.New("未能获取基金最新净值")
}

func (a *Adapter) resolveFundLatestNetValue(ctx context.Context, cand AssetCandidate) (AssetCandidate, error) {
	code := strings.TrimSpace(cand.Symbol)
	base := a.fundLSJZBase
	if base == "" {
		base = "https://api.fund.eastmoney.com"
	}
	endpoint := fmt.Sprintf("%s/f10/lsjz?fundCode=%s&pageIndex=1&pageSize=3", strings.TrimRight(base, "/"), url.QueryEscape(code))
	body, err := a.get(ctx, endpoint, map[string]string{
		"Referer":    "https://fundf10.eastmoney.com/",
		"User-Agent": browserUA,
	})
	if err != nil {
		return cand, err
	}
	var payload struct {
		ErrCode int `json:"ErrCode"`
		Data    *struct {
			LSJZList []struct {
				FSRQ string `json:"FSRQ"`
				DWJZ string `json:"DWJZ"`
			} `json:"LSJZList"`
		} `json:"Data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.ErrCode != 0 || payload.Data == nil || len(payload.Data.LSJZList) == 0 {
		return cand, errors.New("东方财富基金净值返回无效")
	}
	for _, row := range payload.Data.LSJZList {
		p, err := decimal.NewFromString(strings.TrimSpace(row.DWJZ))
		if err == nil && p.IsPositive() {
			cand.LatestPrice = &p
			cand.UpstreamSource = "东方财富"
			if strings.TrimSpace(row.FSRQ) != "" {
				cand.QuoteTime = strings.TrimSpace(row.FSRQ)
			} else {
				cand.QuoteTime = time.Now().Format("2006-01-02 15:04")
			}
			return cand, nil
		}
	}
	return cand, errors.New("基金历史净值列表无有效价格")
}

func (a *Adapter) resolveFundGZQuote(ctx context.Context, cand AssetCandidate) (AssetCandidate, error) {
	code := strings.TrimSpace(cand.Symbol)
	base := a.fundGZBase
	if base == "" {
		base = "https://fundgz.1234567.com.cn"
	}
	endpoint := fmt.Sprintf("%s/js/%s.js", strings.TrimRight(base, "/"), url.PathEscape(code))
	body, err := a.get(ctx, endpoint, map[string]string{
		"User-Agent": browserUA,
		"Referer":    "https://fund.eastmoney.com/",
	})
	if err != nil {
		return cand, err
	}
	txt := strings.TrimSpace(string(body))
	// Strictly require jsonpgz({...}) envelope so HTML 404 pages never match "(" inside CSS url(http://...).
	if !strings.HasPrefix(txt, "jsonpgz(") {
		return cand, errors.New("天天基金估值暂不可用")
	}
	inner := strings.TrimPrefix(txt, "jsonpgz(")
	inner = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(inner), ";"), ")")
	inner = strings.TrimSpace(inner)
	if !strings.HasPrefix(inner, "{") || !strings.HasSuffix(inner, "}") {
		return cand, errors.New("基金估值返回格式无效")
	}
	var payload struct {
		FundCode string `json:"fundcode"`
		Name     string `json:"name"`
		DWJZ     string `json:"dwjz"`
		GSZ      string `json:"gsz"`
		GZTime   string `json:"gztime"`
		JZRQ     string `json:"jzrq"`
	}
	if err := json.Unmarshal([]byte(inner), &payload); err != nil {
		return cand, errors.New("基金估值解析失败")
	}
	priceStr := payload.GSZ
	if priceStr == "" {
		priceStr = payload.DWJZ
	}
	price, err := decimal.NewFromString(priceStr)
	if err != nil || !price.IsPositive() {
		return cand, errors.New("基金净值无效")
	}
	cand.LatestPrice = &price
	if payload.Name != "" && cand.Name == "" {
		cand.Name = payload.Name
	}
	cand.UpstreamSource = "天天基金"
	if payload.GZTime != "" {
		cand.QuoteTime = payload.GZTime
	} else if payload.JZRQ != "" {
		cand.QuoteTime = payload.JZRQ
	}
	return cand, nil
}

func (a *Adapter) resolveOKXQuote(ctx context.Context, cand AssetCandidate) (AssetCandidate, error) {
	instID := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(cand.Symbol), "/", "-"))
	base := a.okxBaseURL
	if base == "" {
		base = "https://www.okx.com"
	}
	endpoint := fmt.Sprintf("%s/api/v5/market/ticker?instId=%s", strings.TrimRight(base, "/"), url.QueryEscape(instID))
	body, err := a.get(ctx, endpoint, map[string]string{"User-Agent": browserUA})
	if err != nil {
		return cand, err
	}
	var env struct {
		Code string `json:"code"`
		Data []struct {
			Last string `json:"last"`
			TS   string `json:"ts"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil || len(env.Data) == 0 {
		return cand, errors.New("OKX 返回数据无效")
	}
	price, err := decimal.NewFromString(env.Data[0].Last)
	if err != nil || !price.IsPositive() {
		return cand, errors.New("OKX 价格无效")
	}
	cand.LatestPrice = &price
	cand.UpstreamSource = "OKX"
	if ms, err := strconv.ParseInt(env.Data[0].TS, 10, 64); err == nil && ms > 0 {
		cand.QuoteTime = time.UnixMilli(ms).Format("2006-01-02 15:04")
	} else {
		cand.QuoteTime = time.Now().Format("2006-01-02 15:04")
	}
	return cand, nil
}

func (a *Adapter) searchOKX(ctx context.Context, kw string) ([]AssetCandidate, error) {
	a.mu.Lock()
	cached := a.okxCache
	valid := time.Now().Before(a.okxCacheUntil) && len(cached) > 0
	a.mu.Unlock()

	if !valid {
		base := a.okxBaseURL
		if base == "" {
			base = "https://www.okx.com"
		}
		endpoint := strings.TrimRight(base, "/") + "/api/v5/public/instruments?instType=SPOT"
		body, err := a.get(ctx, endpoint, map[string]string{"User-Agent": browserUA})
		if err != nil {
			return nil, err
		}
		var env struct {
			Data []okxInstrument `json:"data"`
		}
		if err := json.Unmarshal(body, &env); err != nil {
			return nil, err
		}
		a.mu.Lock()
		a.okxCache = env.Data
		a.okxCacheUntil = time.Now().Add(7 * 24 * time.Hour)
		cached = env.Data
		a.mu.Unlock()
	}

	norm := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(kw), "/", "-"))
	var out []AssetCandidate
	for _, inst := range cached {
		if inst.QuoteCcy != "USDT" && inst.QuoteCcy != "USD" {
			continue
		}
		if strings.Contains(strings.ToUpper(inst.InstID), norm) || strings.Contains(strings.ToUpper(inst.BaseCcy), norm) {
			cur := domain.CurrencyUSDT
			if inst.QuoteCcy == "USD" {
				cur = domain.CurrencyUSD
			}
			out = append(out, AssetCandidate{
				Name:           inst.BaseCcy,
				Symbol:         strings.ReplaceAll(inst.InstID, "-", "/"),
				Category:       domain.CategoryCrypto,
				QuoteCurrency:  cur,
				UpstreamSource: "OKX",
			})
			if len(out) >= 12 {
				break
			}
		}
	}
	return out, nil
}

func (a *Adapter) searchEastMoney(ctx context.Context, kw string, cat domain.AssetCategory) ([]AssetCandidate, error) {
	endpoint := fmt.Sprintf("https://searchapi.eastmoney.com/api/suggest/get?input=%s&type=14&token=44c9d251add88e27b65ed86506f6e5da&count=12", url.QueryEscape(kw))
	body, err := a.get(ctx, endpoint, map[string]string{"User-Agent": browserUA})
	if err != nil {
		return nil, err
	}
	var payload struct {
		QuotationCodeTable struct {
			Data []struct {
				Code         string `json:"Code"`
				Name         string `json:"Name"`
				Classify     string `json:"Classify"`
				MarketType   string `json:"MarketType"`
				MktNum       string `json:"MktNum"`
				SecurityType string `json:"SecurityType"`
				SecurityName string `json:"SecurityTypeName"`
				TypeUS       string `json:"TypeUS"`
			} `json:"Data"`
		} `json:"QuotationCodeTable"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	var out []AssetCandidate
	for _, row := range payload.QuotationCodeTable.Data {
		mappedCat, cur, sym := classifyEMRow(row.Code, row.Name, row.Classify, row.MarketType, row.MktNum, row.SecurityType, row.TypeUS, cat)
		if mappedCat == "" {
			continue
		}
		if cat != "" && mappedCat != cat {
			continue
		}
		out = append(out, AssetCandidate{
			Name:           row.Name,
			Symbol:         sym,
			Category:       mappedCat,
			QuoteCurrency:  cur,
			UpstreamSource: "东方财富",
		})
	}
	return out, nil
}

func (a *Adapter) searchEastMoneyFunds(ctx context.Context, kw string, cat domain.AssetCategory) ([]AssetCandidate, error) {
	endpoint := fmt.Sprintf("https://fundsuggest.eastmoney.com/FundSearch/api/FundSearchAPI.ashx?m=1&key=%s", url.QueryEscape(kw))
	body, err := a.get(ctx, endpoint, map[string]string{"User-Agent": browserUA})
	if err != nil {
		return nil, err
	}
	var payload struct {
		ErrCode int `json:"ErrCode"`
		Datas   []struct {
			Code         string `json:"CODE"`
			Name         string `json:"NAME"`
			Category     int    `json:"CATEGORY"`
			FundBaseInfo *struct {
				DWJZ      json.RawMessage `json:"DWJZ"`
				FSRQ      string          `json:"FSRQ"`
				ShortName string          `json:"SHORTNAME"`
			} `json:"FundBaseInfo"`
		} `json:"Datas"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.ErrCode != 0 {
		return nil, err
	}
	var out []AssetCandidate
	for _, row := range payload.Datas {
		if row.Category != 700 || strings.TrimSpace(row.Code) == "" {
			continue
		}
		code := strings.ToUpper(strings.TrimSpace(row.Code))
		name := strings.TrimSpace(row.Name)
		var pricePtr *decimal.Decimal
		quoteTime := ""
		if row.FundBaseInfo != nil {
			if sn := strings.TrimSpace(row.FundBaseInfo.ShortName); sn != "" {
				name = sn
			}
			if p := parseEMPrice(row.FundBaseInfo.DWJZ); p.IsPositive() {
				pricePtr = &p
			}
			quoteTime = row.FundBaseInfo.FSRQ
		}
		mappedCat := domain.CategoryFund
		if cat == domain.CategoryCNStock && reETF.MatchString(code) {
			mappedCat = domain.CategoryCNStock
		}
		if cat != "" && mappedCat != cat {
			continue
		}
		out = append(out, AssetCandidate{
			Name:           name,
			Symbol:         code,
			Category:       mappedCat,
			QuoteCurrency:  domain.CurrencyCNY,
			LatestPrice:    pricePtr,
			UpstreamSource: "东方财富",
			QuoteTime:      quoteTime,
		})
	}
	return out, nil
}

func isLikelyUSCorporateNote(code, name string) bool {
	nu := strings.ToUpper(name)
	if strings.Contains(nu, "NOTES") || strings.Contains(nu, "BOND") || strings.Contains(nu, "DEBENTURE") {
		return true
	}
	// Tickers ending with 2+ digits like AAPL22 / AAPL24 are corporate notes, not US equities.
	n := len(code)
	return n >= 4 && code[n-1] >= '0' && code[n-1] <= '9' && code[n-2] >= '0' && code[n-2] <= '9'
}

func classifyEMRow(code, name, classify, marketType, mktNum, securityType, typeUS string, reqCat domain.AssetCategory) (domain.AssetCategory, domain.DisplayCurrency, string) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return "", domain.CurrencyCNY, ""
	}
	switch strings.ToUpper(strings.TrimSpace(classify)) {
	case "ASTOCK", "NEEQ", "A":
		if reBShare.MatchString(code) {
			cur := domain.CurrencyUSD
			if strings.HasPrefix(code, "200") {
				cur = domain.CurrencyHKD
			}
			return domain.CategoryBStock, cur, code
		}
		return domain.CategoryCNStock, domain.CurrencyCNY, code
	case "BSTOCK":
		cur := domain.CurrencyUSD
		if strings.HasPrefix(code, "200") {
			cur = domain.CurrencyHKD
		}
		return domain.CategoryBStock, cur, code
	case "HK", "HKSTOCK":
		trimmed := strings.TrimLeft(strings.TrimSuffix(code, ".HK"), "0")
		if trimmed == "" {
			trimmed = "0"
		}
		if len(trimmed) < 4 {
			trimmed = strings.Repeat("0", 4-len(trimmed)) + trimmed
		}
		return domain.CategoryHKStock, domain.CurrencyHKD, trimmed + ".HK"
	case "USSTOCK", "US", "USA":
		// EastMoney TypeUS: "1"=US equity, "3"=ADR (e.g. BILI), "5"=US ETF (e.g. QQQ), "6"=corporate notes/bonds.
		if typeUS == "6" || isLikelyUSCorporateNote(code, name) {
			return "", domain.CurrencyUSD, ""
		}
		return domain.CategoryUSStock, domain.CurrencyUSD, core.NormalizeUSSymbol(code)
	case "FUND":
		if reqCat == domain.CategoryCNStock && reETF.MatchString(code) {
			return domain.CategoryCNStock, domain.CurrencyCNY, code
		}
		return domain.CategoryFund, domain.CurrencyCNY, code
	default:
		if (mktNum == "105" || mktNum == "106" || mktNum == "107" || marketType == "105" || marketType == "106" || marketType == "107") &&
			typeUS != "6" && !isLikelyUSCorporateNote(code, name) {
			return domain.CategoryUSStock, domain.CurrencyUSD, core.NormalizeUSSymbol(code)
		}
		if mktNum == "116" || marketType == "116" {
			trimmed := strings.TrimLeft(strings.TrimSuffix(code, ".HK"), "0")
			if len(trimmed) < 4 {
				trimmed = strings.Repeat("0", 4-len(trimmed)) + trimmed
			}
			return domain.CategoryHKStock, domain.CurrencyHKD, trimmed + ".HK"
		}
		return "", domain.CurrencyCNY, code
	}
}

var usStockAliases = [][3]string{
	{"APPLE", "AAPL", "Apple"},
	{"NVIDIA", "NVDA", "NVIDIA"},
	{"TESLA", "TSLA", "Tesla"},
	{"MICROSOFT", "MSFT", "Microsoft"},
	{"GOOGLE", "GOOGL", "Alphabet (Google)"},
	{"ALPHABET", "GOOGL", "Alphabet"},
	{"AMAZON", "AMZN", "Amazon"},
	{"META", "META", "Meta Platforms"},
	{"NETFLIX", "NFLX", "Netflix"},
	{"BILIBILI", "BILI", "Bilibili"},
	{"BERKSHIRE", "BRK.B", "Berkshire Hathaway"},
	{"TSMC", "TSM", "TSMC"},
	{"AMD", "AMD", "AMD"},
	{"BROADCOM", "AVGO", "Broadcom"},
	{"QQQ", "QQQ", "Invesco QQQ Trust"},
	{"SPY", "SPY", "SPDR S&P 500 ETF"},
	{"VOO", "VOO", "Vanguard S&P 500 ETF"},
}

// verifiedAliasCandidates matches only curated real US stock names/tickers (strict prefix match, >= 2 chars),
// never fabricating arbitrary non-existent symbols.
func verifiedAliasCandidates(kw string, cat domain.AssetCategory) []AssetCandidate {
	if cat != "" && cat != domain.CategoryUSStock {
		return nil
	}
	norm := strings.ToUpper(strings.TrimSpace(kw))
	if len(norm) < 2 {
		return nil
	}
	var out []AssetCandidate
	for _, al := range usStockAliases {
		if strings.HasPrefix(al[0], norm) || strings.HasPrefix(al[1], norm) {
			out = append(out, AssetCandidate{Name: al[2], Symbol: al[1], Category: domain.CategoryUSStock, QuoteCurrency: domain.CurrencyUSD, UpstreamSource: "东方财富"})
		}
	}
	return out
}

func searchCashCandidates(kw string) []AssetCandidate {
	one := decimal.NewFromInt(1)
	all := []AssetCandidate{
		{Name: "人民币现金", Symbol: "CNY", Category: domain.CategoryCash, QuoteCurrency: domain.CurrencyCNY, LatestPrice: &one, UpstreamSource: "面值"},
		{Name: "美元现金", Symbol: "USD", Category: domain.CategoryCash, QuoteCurrency: domain.CurrencyUSD, LatestPrice: &one, UpstreamSource: "面值"},
		{Name: "港币现金", Symbol: "HKD", Category: domain.CategoryCash, QuoteCurrency: domain.CurrencyHKD, LatestPrice: &one, UpstreamSource: "面值"},
		{Name: "USDT 稳定币", Symbol: "USDT", Category: domain.CategoryCash, QuoteCurrency: domain.CurrencyUSDT, LatestPrice: &one, UpstreamSource: "面值"},
	}
	q := strings.ToLower(strings.TrimSpace(kw))
	if q == "" {
		return all
	}
	var out []AssetCandidate
	for _, c := range all {
		if strings.Contains(strings.ToLower(c.Name), q) || strings.Contains(strings.ToLower(c.Symbol), q) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return all
	}
	return out
}

func shouldSearchOKX(kw string) bool {
	u := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(kw), "/", "-"))
	if strings.Contains(u, "USDT") || strings.Contains(u, "USDC") || strings.Contains(u, "-") {
		return true
	}
	switch u {
	case "BTC", "ETH", "SOL", "BNB", "XRP", "DOGE", "ADA", "TRX", "AVAX", "DOT", "LINK", "LTC", "BCH", "TON", "OKB":
		return true
	}
	return false
}

func parseEMPrice(raw json.RawMessage) decimal.Decimal {
	s := strings.Trim(strings.TrimSpace(string(raw)), `"`)
	if s == "" || s == "-" || s == "null" {
		return decimal.Zero
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero
	}
	return d
}

func (a *Adapter) get(ctx context.Context, rawURL string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxResponseBytes {
		return nil, errors.New("行情数据返回内容超出限制")
	}
	return data, nil
}
