package market

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/shopspring/decimal"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestEastMoneySECIDAndQuotes(t *testing.T) {
	cases := []struct {
		sym  string
		cat  domain.AssetCategory
		want string
	}{
		{"AAPL", domain.CategoryUSStock, "105.AAPL"},
		{"US.BRK.B", domain.CategoryUSStock, "105.BRK.B"},
		{"0700.HK", domain.CategoryHKStock, "116.00700"},
		{"600036", domain.CategoryCNStock, "1.600036"},
		{"000001", domain.CategoryCNStock, "0.000001"},
		{"510300", domain.CategoryFund, "1.510300"},
	}
	for _, tc := range cases {
		if got := EastMoneySECID(tc.sym, tc.cat); got != tc.want {
			t.Fatalf("EastMoneySECID(%q,%q) = %q, want %q", tc.sym, tc.cat, got, tc.want)
		}
	}

	mockClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			var body string
			switch {
			case strings.Contains(r.URL.Host, "eastmoney"):
				body = `{"data":{"f43":23460,"f57":"AAPL","f58":"Apple","f59":2,"f86":1733400000}}`
			case strings.Contains(r.URL.Host, "okx"):
				body = `{"code":"0","data":[{"last":"92500.5","ts":"1733400000000"}]}`
			default:
				body = `{}`
			}
			return &http.Response{
				StatusCode: 200,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	}

	adapter := &Adapter{
		client:     mockClient,
		emBaseURL:  "https://push2.eastmoney.com",
		okxBaseURL: "https://www.okx.com",
	}

	pos := domain.Position{
		ID: "P1", Name: "Apple", Symbol: "AAPL", Category: domain.CategoryUSStock, QuoteCurrency: domain.CurrencyUSD,
		Quantity: decimal.NewFromInt(10), TotalCost: decimal.NewFromInt(2000), AverageCost: decimal.NewFromInt(200),
		LatestPrice: decimal.NewFromInt(220),
	}
	updated, err := adapter.RefreshPosition(context.Background(), pos, time.Now())
	if err != nil {
		t.Fatalf("RefreshPosition AAPL: %v", err)
	}
	if updated.LatestPrice.String() != "234.6" {
		t.Fatalf("AAPL latestPrice = %s, want 234.6", updated.LatestPrice.String())
	}

	btc := domain.Position{
		ID: "P2", Name: "Bitcoin", Symbol: "BTC/USDT", Category: domain.CategoryCrypto, QuoteCurrency: domain.CurrencyUSDT,
		Quantity: decimal.RequireFromString("0.1"), TotalCost: decimal.NewFromInt(8500), AverageCost: decimal.NewFromInt(85000),
	}
	updatedBTC, err := adapter.RefreshPosition(context.Background(), btc, time.Now())
	if err != nil {
		t.Fatalf("RefreshPosition BTC: %v", err)
	}
	if updatedBTC.LatestPrice.String() != "92500.5" {
		t.Fatalf("BTC latestPrice = %s, want 92500.5", updatedBTC.LatestPrice.String())
	}
}

func TestEastMoneySearchClassification(t *testing.T) {
	mockClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			var body string
			switch {
			case strings.Contains(r.URL.Host, "searchapi.eastmoney.com"):
				if strings.Contains(r.URL.RawQuery, "AAPL") {
					body = `{"QuotationCodeTable":{"Data":[
						{"Code":"AAPL","Name":"苹果","Classify":"UsStock","MarketType":"7","MktNum":"105","SecurityType":"20","SecurityTypeName":"美股"},
						{"Code":"AAPL22","Name":"Apple Inc Notes 2022","Classify":"UsStock","MarketType":"7","MktNum":"105","SecurityType":"7","SecurityTypeName":"美股"}
					]}}`
				} else if strings.Contains(r.URL.RawQuery, "600519") {
					body = `{"QuotationCodeTable":{"Data":[
						{"Code":"600519","Name":"贵州茅台","Classify":"AStock","MarketType":"1","MktNum":"1","SecurityType":"1","SecurityTypeName":"沪A"}
					]}}`
				} else {
					body = `{"QuotationCodeTable":{"Data":[
						{"Code":"00700","Name":"腾讯控股","Classify":"HK","MarketType":"5","MktNum":"116","SecurityType":"3","SecurityTypeName":"港股"}
					]}}`
				}
			case strings.Contains(r.URL.Host, "fundsuggest.eastmoney.com"):
				body = `{"ErrCode":0,"Datas":[{"CODE":"004672","NAME":"中证短债基金","CATEGORY":700,"FundBaseInfo":{"DWJZ":1.0842,"FSRQ":"2026-12-05","SHORTNAME":"中证短债A"}}]}`
			default:
				body = `{}`
			}
			return &http.Response{
				StatusCode: 200,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	}
	adapter := &Adapter{client: mockClient}

	// 1. US Stock search filters out SecurityType "7" bonds and keeps SecurityType "20" equity
	usCands, err := adapter.SearchAssets(context.Background(), "AAPL", domain.CategoryUSStock)
	if err != nil || len(usCands) == 0 {
		t.Fatalf("expected US stock candidates for AAPL, got %v err=%v", usCands, err)
	}
	if usCands[0].Symbol != "AAPL" || usCands[0].Name != "苹果" {
		t.Fatalf("expected top AAPL candidate '苹果 (AAPL)', got %+v", usCands[0])
	}
	for _, c := range usCands {
		if c.Symbol == "AAPL22" {
			t.Fatalf("expected corporate bond AAPL22 (SecurityType 7) to be filtered out")
		}
	}

	// 2. A-Share search parses Classify="AStock"
	cnCands, err := adapter.SearchAssets(context.Background(), "600519", domain.CategoryCNStock)
	if err != nil || len(cnCands) == 0 || cnCands[0].Name != "贵州茅台" || cnCands[0].Symbol != "600519" {
		t.Fatalf("expected AStock candidate 贵州茅台 (600519), got %+v err=%v", cnCands, err)
	}

	// 3. Public Fund search parses FundSearchAPI CATEGORY=700
	fundCands, err := adapter.SearchAssets(context.Background(), "004672", domain.CategoryFund)
	if err != nil || len(fundCands) == 0 || fundCands[0].Symbol != "004672" || fundCands[0].Name != "中证短债A" {
		t.Fatalf("expected Fund candidate 中证短债A (004672), got %+v err=%v", fundCands, err)
	}
}

func TestNoFakeUSSearchCandidatesAndRealADRMatching(t *testing.T) {
	mockClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			var body string
			switch {
			case strings.Contains(r.URL.RawQuery, "ASDFGHJKL"):
				body = `{"QuotationCodeTable":{"Data":null,"Status":0,"TotalCount":0}}`
			case strings.Contains(r.URL.RawQuery, "BILI"):
				body = `{"QuotationCodeTable":{"Data":[
					{"Code":"BILI","Name":"哔哩哔哩","Classify":"UsStock","MarketType":"7","MktNum":"105","SecurityType":"7","TypeUS":"3","SecurityTypeName":"美股"},
					{"Code":"BILI26","Name":"Bilibili Notes 2026","Classify":"UsStock","MarketType":"7","MktNum":"105","SecurityType":"7","TypeUS":"6","SecurityTypeName":"美股"}
				]}}`
			default:
				body = `{"QuotationCodeTable":{"Data":null}}`
			}
			return &http.Response{
				StatusCode: 200,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	}
	adapter := &Adapter{client: mockClient}

	// Random non-existent US ticker MUST return zero candidates (no fabricated direct candidate)
	fakeCands, err := adapter.SearchAssets(context.Background(), "ASDFGHJKL", domain.CategoryUSStock)
	if err != nil {
		t.Fatalf("unexpected error searching ASDFGHJKL: %v", err)
	}
	if len(fakeCands) != 0 {
		t.Fatalf("expected 0 candidates for non-existent US string ASDFGHJKL, got %+v", fakeCands)
	}

	// Real US ADR (SecurityType=7, TypeUS=3) MUST be returned while corporate note (TypeUS=6) is excluded
	biliCands, err := adapter.SearchAssets(context.Background(), "BILI", domain.CategoryUSStock)
	if err != nil || len(biliCands) != 1 || biliCands[0].Symbol != "BILI" || biliCands[0].Name != "哔哩哔哩" {
		t.Fatalf("expected single real US ADR candidate BILI (哔哩哔哩), got %+v err=%v", biliCands, err)
	}
}

func TestQuoteRefreshTencentFallbackAndFundHTML404Safety(t *testing.T) {
	mockClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch {
			case strings.Contains(r.URL.Host, "push2.eastmoney.com"):
				// Simulate EastMoney push2 EOF drop seen under proxy/TUN environments
				return nil, io.EOF
			case strings.Contains(r.URL.Host, "qt.gtimg.cn"):
				if strings.Contains(r.URL.Path, "sz300308") {
					return &http.Response{
						StatusCode: 200,
						Header:     make(http.Header),
						Body:       io.NopCloser(strings.NewReader(`v_sz300308="51~ZhongJi~300308~409.60~440.00~430.22~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~20261207161430~-30.40";`)),
					}, nil
				}
				return &http.Response{
					StatusCode: 200,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(`v_usAAPL="200~Apple~AAPL.OQ~345.87~346.85~349.76~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~0~2026-12-04 16:00:01~-0.98";`)),
				}, nil
			case strings.Contains(r.URL.Host, "api.fund.eastmoney.com"):
				return &http.Response{
					StatusCode: 200,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(`{"ErrCode":0,"Data":{"LSJZList":[{"FSRQ":"2026-12-04","DWJZ":"1.1272"}]}}`)),
				}, nil
			case strings.Contains(r.URL.Host, "fundgz.1234567.com.cn"):
				// Simulate HTML 404 page containing CSS url(http://...) that previously triggered "invalid character 'h'"
				html404 := `<!doctype html><html><style>.x{background:url(http://g1.dfcfw.com/404.png);}</style></html>`
				return &http.Response{
					StatusCode: 200,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(html404)),
				}, nil
			default:
				return &http.Response{
					StatusCode: 200,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(`{}`)),
				}, nil
			}
		}),
	}
	adapter := &Adapter{
		client:       mockClient,
		emBaseURL:    "https://push2.eastmoney.com",
		tencentBase:  "https://qt.gtimg.cn",
		fundLSJZBase: "https://api.fund.eastmoney.com",
		fundGZBase:   "https://fundgz.1234567.com.cn",
	}

	// 1. A-share 300308 falls back from EastMoney EOF to Tencent qt.gtimg.cn cleanly
	cnPos := domain.Position{
		ID: "CN1", Name: "中际旭创", Symbol: "300308", Category: domain.CategoryCNStock, QuoteCurrency: domain.CurrencyCNY,
		Quantity: decimal.NewFromInt(100),
	}
	updCN, err := adapter.RefreshPosition(context.Background(), cnPos, time.Now())
	if err != nil {
		t.Fatalf("expected 300308 Tencent fallback to succeed after EastMoney EOF, got err=%v", err)
	}
	if updCN.LatestPrice.String() != "409.6" || updCN.Source != "腾讯行情" {
		t.Fatalf("expected 300308 price=409.6 source=腾讯行情, got price=%s source=%q", updCN.LatestPrice, updCN.Source)
	}

	// 2. US stock AAPL falls back from EastMoney EOF to Tencent qt.gtimg.cn cleanly
	usPos := domain.Position{
		ID: "US1", Name: "Apple", Symbol: "AAPL", Category: domain.CategoryUSStock, QuoteCurrency: domain.CurrencyUSD,
		Quantity: decimal.NewFromInt(10),
	}
	updUS, err := adapter.RefreshPosition(context.Background(), usPos, time.Now())
	if err != nil || updUS.LatestPrice.String() != "345.87" {
		t.Fatalf("expected AAPL Tencent fallback price=345.87, got price=%s err=%v", updUS.LatestPrice, err)
	}

	// 3. Mutual fund 004672 uses EastMoney LSJZ API (1.1272) even though fundgz returns HTML 404
	fundPos := domain.Position{
		ID: "F1", Name: "中证短债A", Symbol: "004672", Category: domain.CategoryFund, QuoteCurrency: domain.CurrencyCNY,
		Quantity: decimal.NewFromInt(10000),
	}
	updFund, err := adapter.RefreshPosition(context.Background(), fundPos, time.Now())
	if err != nil || updFund.LatestPrice.String() != "1.1272" {
		t.Fatalf("expected fund 004672 LSJZ price=1.1272, got price=%s err=%v", updFund.LatestPrice, err)
	}

	// 4. Directly hitting resolveFundGZQuote on HTML 404 must NEVER leak "invalid character 'h'"
	if _, gzErr := adapter.resolveFundGZQuote(context.Background(), AssetCandidate{Symbol: "004672", Category: domain.CategoryFund}); gzErr == nil || strings.Contains(gzErr.Error(), "invalid character") {
		t.Fatalf("expected clean rejection on HTML 404 fundgz response, got %v", gzErr)
	}
}
