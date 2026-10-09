package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"
	"toolbox/internal/tools"
)

const (
	ID   = "http-client"
	Name = "HTTP 调试 (Apifox)"
)

// HTTPClientTool 实现 tools.Tool 接口。
type HTTPClientTool struct{}

// New 创建一个 HTTPClientTool 实例。
func New() *HTTPClientTool {
	return &HTTPClientTool{}
}

func (t *HTTPClientTool) Info() tools.Info {
	return tools.Info{
		ID:          ID,
		Name:        Name,
		Description: "仿 Apifox 高颜值 HTTP 接口请求调试工具，支持多项目多环境、树状目录管理、cURL 导入导出、时序耗时分析",
		Category:    tools.CatCommunication,
		Order:       82,
		Runtime:     tools.RuntimeBackend,
		Keywords:    []string{"http", "api", "rest", "apifox", "postman", "curl", "request", "debug", "接口调试", "网络请求"},
		Tags:        []string{"网络", "接口", "调试", "Apifox"},
	}
}

// RequestPayload 描述从前端传入的 HTTP 请求参数。
type RequestPayload struct {
	Method             string         `json:"method"`
	URL                string         `json:"url"`
	QueryParams        []KeyValuePair `json:"queryParams"`
	Headers            []KeyValuePair `json:"headers"`
	BodyType           string         `json:"bodyType"` // none, json, x-www-form-urlencoded, form-data, raw
	RawBody            string         `json:"rawBody"`
	FormData           []KeyValuePair `json:"formData"`
	UrlEncodedData     []KeyValuePair `json:"urlEncodedData"`
	AuthType           string         `json:"authType"` // none, bearer, basic, apikey
	BearerToken        string         `json:"bearerToken"`
	BasicUsername      string         `json:"basicUsername"`
	BasicPassword      string         `json:"basicPassword"`
	ApiKeyName         string         `json:"apiKeyName"`
	ApiKeyValue        string         `json:"apiKeyValue"`
	ApiKeyLocation     string         `json:"apiKeyLocation"` // header, query
	TimeoutMs          int            `json:"timeoutMs"`
	FollowRedirects    bool           `json:"followRedirects"`
	InsecureSkipVerify bool           `json:"insecureSkipVerify"`
}

type KeyValuePair struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
	Desc    string `json:"desc,omitempty"`
}

// ResponseTiming 详细记录网络各阶段毫秒耗时。
type ResponseTiming struct {
	DNSLookupMs     int64 `json:"dnsLookupMs"`
	TCPConnectMs    int64 `json:"tcpConnectMs"`
	TLSHandshakeMs  int64 `json:"tlsHandshakeMs"`
	TTFBMs          int64 `json:"ttfbMs"`          // 首字节耗时 (Time To First Byte)
	ContentReadMs   int64 `json:"contentReadMs"`   // 内容传输耗时
	TotalDurationMs int64 `json:"totalDurationMs"` // 完整请求总耗时
}

// ResponseCookie 提取的服务端 Cookie。
type ResponseCookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Path     string `json:"path"`
	Domain   string `json:"domain"`
	Expires  string `json:"expires"`
	Raw      string `json:"raw"`
	HttpOnly bool   `json:"httpOnly"`
	Secure   bool   `json:"secure"`
}

// ResponseResult 描述返回给前端的完整响应信息。
type ResponseResult struct {
	Success      bool                `json:"success"`
	ErrorMessage string              `json:"errorMessage,omitempty"`
	StatusCode   int                 `json:"statusCode"`
	StatusText   string              `json:"statusText"`
	Proto        string              `json:"proto"`
	Headers      map[string][]string `json:"headers"`
	Cookies      []ResponseCookie    `json:"cookies"`
	BodyText     string              `json:"bodyText"`
	BodyBase64   string              `json:"bodyBase64,omitempty"`
	BodyBytes    int64               `json:"bodyBytes"`
	ContentType  string              `json:"contentType"`
	Timing       ResponseTiming      `json:"timing"`
	ResolvedURL  string              `json:"resolvedUrl"`
}

func (t *HTTPClientTool) Run(ctx context.Context, payloadStr string) (any, error) {
	var payload RequestPayload
	if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
		return nil, fmt.Errorf("解析请求参数失败: %w", err)
	}

	return executeHTTPRequest(ctx, payload)
}

func executeHTTPRequest(ctx context.Context, p RequestPayload) (*ResponseResult, error) {
	targetURL := strings.TrimSpace(p.URL)
	if targetURL == "" {
		return &ResponseResult{
			Success:      false,
			ErrorMessage: "请求地址 (URL) 不能为空",
		}, nil
	}

	if !strings.HasPrefix(strings.ToLower(targetURL), "http://") && !strings.HasPrefix(strings.ToLower(targetURL), "https://") {
		targetURL = "http://" + targetURL
	}

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return &ResponseResult{
			Success:      false,
			ErrorMessage: fmt.Sprintf("无法解析 URL: %v", err),
		}, nil
	}

	// 拼接 QueryParams
	query := parsedURL.Query()
	for _, qp := range p.QueryParams {
		if qp.Enabled && qp.Key != "" {
			query.Add(qp.Key, qp.Value)
		}
	}
	if p.AuthType == "apikey" && p.ApiKeyLocation == "query" && p.ApiKeyName != "" {
		query.Set(p.ApiKeyName, p.ApiKeyValue)
	}
	parsedURL.RawQuery = query.Encode()

	finalURL := parsedURL.String()

	// 构造请求体
	var reqBody io.Reader
	var contentTypeHeader string

	method := strings.ToUpper(strings.TrimSpace(p.Method))
	if method == "" {
		method = http.MethodGet
	}

	switch p.BodyType {
	case "json":
		contentTypeHeader = "application/json; charset=utf-8"
		reqBody = strings.NewReader(p.RawBody)
	case "x-www-form-urlencoded":
		contentTypeHeader = "application/x-www-form-urlencoded"
		vals := url.Values{}
		for _, item := range p.UrlEncodedData {
			if item.Enabled && item.Key != "" {
				vals.Add(item.Key, item.Value)
			}
		}
		reqBody = strings.NewReader(vals.Encode())
	case "form-data":
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		for _, item := range p.FormData {
			if item.Enabled && item.Key != "" {
				_ = w.WriteField(item.Key, item.Value)
			}
		}
		_ = w.Close()
		contentTypeHeader = w.FormDataContentType()
		reqBody = &b
	case "raw":
		contentTypeHeader = "text/plain; charset=utf-8"
		reqBody = strings.NewReader(p.RawBody)
	default:
		// "none" 或空
		reqBody = nil
	}

	req, err := http.NewRequestWithContext(ctx, method, finalURL, reqBody)
	if err != nil {
		return &ResponseResult{
			Success:      false,
			ErrorMessage: fmt.Sprintf("创建 HTTP 请求对象失败: %v", err),
			ResolvedURL:  finalURL,
		}, nil
	}

	// 设置 Headers
	for _, h := range p.Headers {
		if h.Enabled && h.Key != "" {
			req.Header.Set(h.Key, h.Value)
		}
	}

	if contentTypeHeader != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", contentTypeHeader)
	}

	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "Toolbox-HTTP-Client/1.0 (Apifox-Style)")
	}

	// 处理 Auth
	switch p.AuthType {
	case "bearer":
		if p.BearerToken != "" {
			req.Header.Set("Authorization", "Bearer "+p.BearerToken)
		}
	case "basic":
		if p.BasicUsername != "" || p.BasicPassword != "" {
			req.SetBasicAuth(p.BasicUsername, p.BasicPassword)
		}
	case "apikey":
		if p.ApiKeyLocation == "header" && p.ApiKeyName != "" {
			req.Header.Set(p.ApiKeyName, p.ApiKeyValue)
		}
	}

	// 配置 Transport 与超时
	timeout := 30 * time.Second
	if p.TimeoutMs > 0 {
		timeout = time.Duration(p.TimeoutMs) * time.Millisecond
	}

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: p.InsecureSkipVerify,
		},
		DisableKeepAlives: true,
	}

	client := &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}

	if !p.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	// httptrace 毫秒计时统计
	var dnsStart, dnsDone time.Time
	var connStart, connDone time.Time
	var tlsStart, tlsDone time.Time
	var ttfbStart, ttfbDone time.Time

	timing := ResponseTiming{}

	trace := &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) {
			dnsStart = time.Now()
		},
		DNSDone: func(httptrace.DNSDoneInfo) {
			dnsDone = time.Now()
			if !dnsStart.IsZero() {
				timing.DNSLookupMs = dnsDone.Sub(dnsStart).Milliseconds()
			}
		},
		ConnectStart: func(network, addr string) {
			connStart = time.Now()
		},
		ConnectDone: func(network, addr string, err error) {
			connDone = time.Now()
			if !connStart.IsZero() {
				timing.TCPConnectMs = connDone.Sub(connStart).Milliseconds()
			}
		},
		TLSHandshakeStart: func() {
			tlsStart = time.Now()
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			tlsDone = time.Now()
			if !tlsStart.IsZero() {
				timing.TLSHandshakeMs = tlsDone.Sub(tlsStart).Milliseconds()
			}
		},
		GotFirstResponseByte: func() {
			ttfbDone = time.Now()
			if !ttfbStart.IsZero() {
				timing.TTFBMs = ttfbDone.Sub(ttfbStart).Milliseconds()
			}
		},
	}

	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	startOverall := time.Now()
	ttfbStart = time.Now()

	resp, err := client.Do(req)
	if err != nil {
		timing.TotalDurationMs = time.Since(startOverall).Milliseconds()
		return &ResponseResult{
			Success:      false,
			ErrorMessage: fmt.Sprintf("请求失败: %v", err),
			Timing:       timing,
			ResolvedURL:  finalURL,
		}, nil
	}
	defer resp.Body.Close()

	readStart := time.Now()
	// 读取响应体 (限流 20MB 以内以保护客户端内存)
	const maxBodySize = 20 * 1024 * 1024
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return &ResponseResult{
			Success:      false,
			ErrorMessage: fmt.Sprintf("读取响应内容失败: %v", err),
			ResolvedURL:  finalURL,
		}, nil
	}
	timing.ContentReadMs = time.Since(readStart).Milliseconds()
	timing.TotalDurationMs = time.Since(startOverall).Milliseconds()

	// 提取 Cookies
	var cookies []ResponseCookie
	for _, c := range resp.Cookies() {
		exp := ""
		if !c.Expires.IsZero() {
			exp = c.Expires.Format(time.RFC3339)
		}
		cookies = append(cookies, ResponseCookie{
			Name:     c.Name,
			Value:    c.Value,
			Path:     c.Path,
			Domain:   c.Domain,
			Expires:  exp,
			Raw:      c.Raw,
			HttpOnly: c.HttpOnly,
			Secure:   c.Secure,
		})
	}

	// 文本处理与 Base64（若是图片或媒体则提供 Base64 便于前端直接渲染 Preview）
	cType := resp.Header.Get("Content-Type")
	bodyText := string(bodyBytes)
	var bodyB64 string

	if isBinaryContentType(cType) {
		bodyB64 = base64.StdEncoding.EncodeToString(bodyBytes)
	}

	return &ResponseResult{
		Success:     true,
		StatusCode:  resp.StatusCode,
		StatusText:  resp.Status,
		Proto:       resp.Proto,
		Headers:     resp.Header,
		Cookies:     cookies,
		BodyText:    bodyText,
		BodyBase64:  bodyB64,
		BodyBytes:   int64(len(bodyBytes)),
		ContentType: cType,
		Timing:      timing,
		ResolvedURL: finalURL,
	}, nil
}

func isBinaryContentType(cType string) bool {
	ct := strings.ToLower(cType)
	return strings.Contains(ct, "image/") ||
		strings.Contains(ct, "audio/") ||
		strings.Contains(ct, "video/") ||
		strings.Contains(ct, "application/octet-stream") ||
		strings.Contains(ct, "application/pdf") ||
		strings.Contains(ct, "application/zip")
}
