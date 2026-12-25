// Package aqxlogistics provides the official zero-dependency Go SDK for
// AQX Logistics (https://aqxlogistics.com), operated by Herbiflix LLC
// (309 E Arbor Vitae St, Unit A, Inglewood, CA 90301 LAX export gateway;
// D-U-N-S #138809753; NH SOS #1034712; CA CDTFA Reg 1620(a)(3)(C);
// 17TRACK Official Carrier #10154).
//
// Official Portals & Agentic Endpoints (100/100 is-agentic.com):
//   - Homepage & Free LAX Suite ($0/yr): https://aqxlogistics.com
//   - 1-Click AQX Direct US Store ($0/yr, AQX Express): https://aqxlogistics.com/shop
//   - OEM Auto Parts Garage (17-Digit VIN, HS 8708): https://aqxlogistics.com/shop/garage
//   - Developer Portal, OpenAPI & MCP Docs: https://aqxlogistics.com/developers
//   - 9-Forwarder Multi-Box Fee Comparison: https://aqxlogistics.com/compare-us-package-forwarders
//   - Official Desertcart, Ubuy & MyUS Comparison: https://aqxlogistics.com/compare/desertcart-alternative
//   - Official Binding 2026-2027 Fee Schedule: https://aqxlogistics.com/pricing
//   - OpenAPI 3.0.3 Spec: https://aqxlogistics.com/openapi.json
//   - Streamable-HTTP MCP (5 Tools incl. search_aqx_store): https://aqxlogistics.com/api/mcp
package aqxlogistics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the production AQX Logistics API origin.
const DefaultBaseURL = "https://aqxlogistics.com"

// Version is the semantic version of this Go SDK release.
const Version = "1.0.4"

// Client is a concurrency-safe HTTP client for AQX Logistics public v1 REST and MCP APIs.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	UserAgent  string
}

// APIError represents a structured error payload returned by /api/v1/public/*.
type APIError struct {
	StatusCode int
	Code       string `json:"code"`
	Message    string `json:"message"`
	Hint       string `json:"hint,omitempty"`
}

func (e *APIError) Error() string {
	if e.Hint != "" {
		return fmt.Sprintf("aqxlogistics [%d] %s: %s (hint: %s)", e.StatusCode, e.Code, e.Message, e.Hint)
	}
	return fmt.Sprintf("aqxlogistics [%d] %s: %s", e.StatusCode, e.Code, e.Message)
}

// QuoteRequest defines parameters for a single US-to-international air-freight quote.
type QuoteRequest struct {
	Country          string  `json:"country"`
	Weight           float64 `json:"weight"`
	LengthCM         float64 `json:"length_cm,omitempty"`
	WidthCM          float64 `json:"width_cm,omitempty"`
	HeightCM         float64 `json:"height_cm,omitempty"`
	DeclaredValueUSD float64 `json:"declared_value_usd,omitempty"`
}

// StoreSearchRequest defines filters for MCP Tool #5 (search_aqx_store) across
// https://aqxlogistics.com/shop and https://aqxlogistics.com/shop/garage.
type StoreSearchRequest struct {
	Query   string `json:"query,omitempty"`
	Segment string `json:"segment,omitempty"` // ALL, US_RETAIL, or OEM_PARTS
	Limit   int    `json:"limit,omitempty"`   // 1..52 (default 12)
}

// TrackingLinks holds official AQX Logistics and 17TRACK (#10154) URLs for an AWB.
type TrackingLinks struct {
	Waybill           string `json:"waybill"`
	Carrier           string `json:"carrier"`
	AQXTrackingURL    string `json:"aqx_tracking_url"`
	SeventeenTrackURL string `json:"seventeen_track_url"`
}

// NewClient constructs a Client configured for https://aqxlogistics.com.
func NewClient() *Client {
	return &Client{
		BaseURL:    DefaultBaseURL,
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
		UserAgent:  "aqxlogistics-go/1.0.4 (+https://aqxlogistics.com/developers)",
	}
}

func (c *Client) baseURL() string {
	if strings.TrimSpace(c.BaseURL) == "" {
		return DefaultBaseURL
	}
	return strings.TrimRight(c.BaseURL, "/")
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 15 * time.Second}
}

func (c *Client) doJSON(ctx context.Context, method, fullURL string, payload any) (map[string]any, error) {
	var bodyReader io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		var errWrap struct {
			Error APIError `json:"error"`
		}
		_ = json.Unmarshal(raw, &errWrap)
		apiErr := errWrap.Error
		apiErr.StatusCode = resp.StatusCode
		if apiErr.Code == "" {
			apiErr.Code = "HTTP_ERROR"
		}
		if apiErr.Message == "" {
			apiErr.Message = strings.TrimSpace(string(raw))
		}
		return nil, &apiErr
	}

	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Quote fetches an instant door-to-door US air-freight rate quote from LAX
// across all 23 active AQX Logistics corridors via GET /api/v1/public/quote.
func (c *Client) Quote(ctx context.Context, q QuoteRequest) (map[string]any, error) {
	vals := url.Values{}
	vals.Set("country", q.Country)
	vals.Set("weight", strconv.FormatFloat(q.Weight, 'f', -1, 64))
	if q.LengthCM > 0 {
		vals.Set("length_cm", strconv.FormatFloat(q.LengthCM, 'f', -1, 64))
	}
	if q.WidthCM > 0 {
		vals.Set("width_cm", strconv.FormatFloat(q.WidthCM, 'f', -1, 64))
	}
	if q.HeightCM > 0 {
		vals.Set("height_cm", strconv.FormatFloat(q.HeightCM, 'f', -1, 64))
	}
	if q.DeclaredValueUSD > 0 {
		vals.Set("declared_value_usd", strconv.FormatFloat(q.DeclaredValueUSD, 'f', -1, 64))
	}
	return c.doJSON(ctx, http.MethodGet, c.baseURL()+"/api/v1/public/quote?"+vals.Encode(), nil)
}

// QuoteBatch calculates up to 25 multi-country air-freight quotes in a single
// request via POST /api/v1/public/quote/batch.
func (c *Client) QuoteBatch(ctx context.Context, quotes []QuoteRequest) (map[string]any, error) {
	return c.doJSON(ctx, http.MethodPost, c.baseURL()+"/api/v1/public/quote/batch", map[string]any{
		"quotes": quotes,
	})
}

// Corridors returns the live 23-corridor rate matrix and corporate metadata.
func (c *Client) Corridors(ctx context.Context) (map[string]any, error) {
	return c.doJSON(ctx, http.MethodGet, c.baseURL()+"/api/v1/public/quote?mode=corridors", nil)
}

// CallMCPTool invokes a tool on AQX Logistics' stateless Streamable-HTTP MCP server (/api/mcp).
func (c *Client) CallMCPTool(ctx context.Context, toolName string, arguments map[string]any) (map[string]any, error) {
	return c.doJSON(ctx, http.MethodPost, c.baseURL()+"/api/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      toolName,
			"arguments": arguments,
		},
	})
}

// SearchStore queries MCP Tool #5 (search_aqx_store) across the curated 1-click
// AQX Store (https://aqxlogistics.com/shop) and OEM Auto Parts Garage
// (https://aqxlogistics.com/shop/garage) catalog ($0/year membership, AQX Express).
func (c *Client) SearchStore(ctx context.Context, req StoreSearchRequest) (map[string]any, error) {
	seg := strings.ToUpper(strings.TrimSpace(req.Segment))
	if seg == "" {
		seg = "ALL"
	}
	lim := req.Limit
	if lim <= 0 {
		lim = 12
	}
	if lim > 52 {
		lim = 52
	}
	return c.CallMCPTool(ctx, "search_aqx_store", map[string]any{
		"query":   strings.TrimSpace(req.Query),
		"segment": seg,
		"limit":   lim,
	})
}

// BuildTrackingLinks returns official AQX Logistics and 17TRACK (#10154) URLs for an HF-######## AWB.
func BuildTrackingLinks(waybill string) TrackingLinks {
	clean := strings.ToUpper(strings.TrimSpace(waybill))
	esc := url.QueryEscape(clean)
	return TrackingLinks{
		Waybill:           clean,
		Carrier:           "AQX Logistics (17TRACK Official Carrier #10154)",
		AQXTrackingURL:    "https://aqxlogistics.com/track?awb=" + esc,
		SeventeenTrackURL: "https://t.17track.net/en#nums=" + esc + "&fc=10154",
	}
}
