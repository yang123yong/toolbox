package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync"
	"time"
)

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
	if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		detail := "无效的 URL 地址"
		if err != nil {
			detail = err.Error()
		}
		return &ResponseResult{
			Success:      false,
			ErrorMessage: fmt.Sprintf("无法解析 URL: %s", detail),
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
		req.Header.Set("User-Agent", "Toolbox-HTTP-Client/1.0")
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
		timeoutMs := p.TimeoutMs
		if timeoutMs > 600000 {
			timeoutMs = 600000
		}
		timeout = time.Duration(timeoutMs) * time.Millisecond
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

	// httptrace 毫秒计时统计（加锁避免重定向或并发连接下的时序竞争）
	var timingMu sync.Mutex
	var dnsStart, connStart, tlsStart, ttfbStart time.Time
	timing := ResponseTiming{}

	trace := &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) {
			timingMu.Lock()
			dnsStart = time.Now()
			timingMu.Unlock()
		},
		DNSDone: func(httptrace.DNSDoneInfo) {
			now := time.Now()
			timingMu.Lock()
			if !dnsStart.IsZero() {
				timing.DNSLookupMs = now.Sub(dnsStart).Milliseconds()
			}
			timingMu.Unlock()
		},
		ConnectStart: func(network, addr string) {
			timingMu.Lock()
			connStart = time.Now()
			timingMu.Unlock()
		},
		ConnectDone: func(network, addr string, err error) {
			now := time.Now()
			timingMu.Lock()
			if !connStart.IsZero() {
				timing.TCPConnectMs = now.Sub(connStart).Milliseconds()
			}
			timingMu.Unlock()
		},
		TLSHandshakeStart: func() {
			timingMu.Lock()
			tlsStart = time.Now()
			timingMu.Unlock()
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			now := time.Now()
			timingMu.Lock()
			if !tlsStart.IsZero() {
				timing.TLSHandshakeMs = now.Sub(tlsStart).Milliseconds()
			}
			timingMu.Unlock()
		},
		GotFirstResponseByte: func() {
			now := time.Now()
			timingMu.Lock()
			if !ttfbStart.IsZero() {
				timing.TTFBMs = now.Sub(ttfbStart).Milliseconds()
			}
			timingMu.Unlock()
		},
	}

	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	startOverall := time.Now()
	timingMu.Lock()
	ttfbStart = startOverall
	timingMu.Unlock()

	resp, err := client.Do(req)
	if err != nil {
		timingMu.Lock()
		finalTiming := timing
		timingMu.Unlock()
		finalTiming.TotalDurationMs = time.Since(startOverall).Milliseconds()
		errMsg := fmt.Sprintf("请求失败: %v", err)
		if ctx.Err() == context.Canceled || errors.Is(err, context.Canceled) {
			errMsg = "请求已被用户取消"
		}
		return &ResponseResult{
			Success:      false,
			ErrorMessage: errMsg,
			Timing:       finalTiming,
			ResolvedURL:  finalURL,
		}, nil
	}
	defer resp.Body.Close()

	readStart := time.Now()
	// 读取响应体 (限流 20MB 以内以保护客户端内存，并感知截断状态)
	const maxBodySize = 20 * 1024 * 1024
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize+1))
	if err != nil {
		errMsg := fmt.Sprintf("读取响应内容失败: %v", err)
		if ctx.Err() == context.Canceled || errors.Is(err, context.Canceled) {
			errMsg = "请求已被用户取消"
		}
		return &ResponseResult{
			Success:      false,
			ErrorMessage: errMsg,
			ResolvedURL:  finalURL,
		}, nil
	}
	bodyTruncated := false
	if len(bodyBytes) > maxBodySize {
		bodyBytes = bodyBytes[:maxBodySize]
		bodyTruncated = true
	}

	timingMu.Lock()
	finalTiming := timing
	timingMu.Unlock()
	finalTiming.ContentReadMs = time.Since(readStart).Milliseconds()
	finalTiming.TotalDurationMs = time.Since(startOverall).Milliseconds()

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
		Success:       true,
		StatusCode:    resp.StatusCode,
		StatusText:    resp.Status,
		Proto:         resp.Proto,
		Headers:       resp.Header,
		Cookies:       cookies,
		BodyText:      bodyText,
		BodyBase64:    bodyB64,
		BodyBytes:     int64(len(bodyBytes)),
		BodyTruncated: bodyTruncated,
		ContentType:   cType,
		Timing:        finalTiming,
		ResolvedURL:   finalURL,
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
