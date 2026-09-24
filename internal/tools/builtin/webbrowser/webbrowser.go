// Package webbrowser 提供「内嵌网页浏览器」内置工具模块：
//
//   - 支持在工具箱内部内嵌网页、无缝刷网页（摸鱼、看热搜、查文档等）
//   - 内置轻量级反向代理服务器，自动剥离 X-Frame-Options 与 CSP frame-ancestors 标头，破解大多数主流网站防 iframe 嵌入限制
//   - HTML 智能注入 <base href="...">，确保页面内相对静态资源与超链接畅通无阻
//   - 支持桌面版 (Chrome) 与移动端 (iPhone Safari) User-Agent 智能切换
//   - 支持调用系统默认浏览器打开当前网址
package webbrowser

import (
	"compress/gzip"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"toolbox/internal/tools"
)

// 工具 Action 定义。
const (
	ActionStatus       = "status"        // 获取当前代理服务状态与端口
	ActionStart        = "start"         // 启动本地代理服务
	ActionStop         = "stop"          // 停止本地代理服务
	ActionOpenExternal = "open-external" // 调用系统默认浏览器打开网址
)

// ToolID 是该工具在注册中心中的唯一标识。
const ToolID = "web-browser"

// User-Agent 常量定义。
const (
	UADesktop = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"
	UAMobile  = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Mobile/15E148 Safari/604.1"
)

// DarkThemeCSS 原生注入的 One Dark 精准深色模式样式（#21252b 浑然一体无色差，GPU 硬件加速，保留网页版式）
const DarkThemeCSS = `
html, body {
  background-color: #21252b !important;
  color: #abb2bf !important;
}
p, span, li, dt, dd, blockquote, label {
  color: #abb2bf !important;
}
div, section, article, main, nav, header, footer, aside, ul, ol, table, tr, td, th {
  border-color: #2c313a !important;
}
/* 针对常见小说正文、主内容容器与卡片精准暗色渲染 */
.content, .main, .container, .box, .card, .article, .chapter, .list, .panel, .wrapper, 
.read-content, #content, #chaptercontent, #read-content, .novelcontent, .txtcontent, #htmlContent {
  background-color: #21252b !important;
  color: #abb2bf !important;
}
h1, h2, h3, h4, h5, h6 {
  color: #e5c07b !important;
}
a, a:link {
  color: #61afef !important;
}
a:visited {
  color: #c678dd !important;
}
input, textarea, select {
  background-color: #282c34 !important;
  color: #abb2bf !important;
  border: 1px solid #3e4451 !important;
}
img, video, canvas {
  opacity: 0.88 !important;
}
`

// Payload 前端传入的参数。
type Payload struct {
	Action string `json:"action"`
	URL    string `json:"url"`
	Mobile bool   `json:"mobile"`
}

// ProxyStatus 返回给前端的代理状态信息。
type ProxyStatus struct {
	Running  bool   `json:"running"`
	Port     int    `json:"port"`
	ProxyURL string `json:"proxyUrl"` // 代理基地址，例如 http://127.0.0.1:port/proxy?url=
}

// Tool 实现 tools.Tool 接口。
type Tool struct {
	mu         sync.RWMutex
	server     *http.Server
	listener   net.Listener
	running    bool
	port       int
	httpClient *http.Client
}

// New 创建「内嵌网页浏览器」工具实例。
func New() *Tool {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // 兼容自签名与证书异常站点
		Proxy:           http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("重定向次数过多")
			}
			return nil
		},
	}

	t := &Tool{
		httpClient: client,
	}

	// 自动启动本地代理网关
	_ = t.startServer()
	return t
}

// Info 返回工具元信息。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "内嵌网页浏览器",
		Description: "内置多功能网页浏览器：支持任意网页内嵌穿透浏览、手机小窗摸鱼模式、防嵌套限制解除、老板键伪装与常用热搜导航",
		Category:    tools.CatNetwork,
		Tags:        []string{"网页", "浏览器", "内嵌浏览器", "摸鱼", "WebView", "小窗浏览", "网页代理", "iframe"},
		Keywords: []string{
			"web", "browser", "iframe", "网页", "浏览器", "摸鱼", "看网页", "刷网页", "内嵌", "代理", "热搜", "小窗",
		},
		Icon:     "globe",
		Order:    8,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/内嵌网页浏览器使用说明.md",
		Degraded: "内置本地代理服务，自动剥离目标网页的 X-Frame-Options 与 CSP 限制",
	}
}

// Run 操作分发入口。
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if payload != "" && payload != "{}" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	} else {
		p.Action = ActionStatus
	}

	switch p.Action {
	case ActionStatus:
		return t.getStatus(), nil

	case ActionStart:
		if err := t.startServer(); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionStop:
		t.stopServer()
		return t.getStatus(), nil

	case ActionOpenExternal:
		if p.URL == "" {
			return nil, fmt.Errorf("目标网址不能为空")
		}
		return t.openExternal(p.URL)

	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

// getStatus 获取当前代理服务状态。
func (t *Tool) getStatus() ProxyStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()

	proxyURL := ""
	if t.running && t.port > 0 {
		proxyURL = fmt.Sprintf("http://127.0.0.1:%d/proxy?url=", t.port)
	}

	return ProxyStatus{
		Running:  t.running,
		Port:     t.port,
		ProxyURL: proxyURL,
	}
}

// startServer 启动本地穿透代理服务。
func (t *Tool) startServer() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		return nil
	}

	// 随机分配可用本地端口
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("代理服务端口监听失败: %w", err)
	}

	t.listener = listener
	t.port = listener.Addr().(*net.TCPAddr).Port

	mux := http.NewServeMux()
	mux.HandleFunc("/proxy", t.handleProxy)
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})

	srv := &http.Server{
		Handler:      mux,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
	}
	t.server = srv
	t.running = true

	go func(s *http.Server, l net.Listener) {
		_ = s.Serve(l)
		t.mu.Lock()
		if t.server == s {
			t.running = false
		}
		t.mu.Unlock()
	}(srv, listener)

	return nil
}

// stopServer 停止本地代理服务。
func (t *Tool) stopServer() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return
	}

	t.running = false
	if t.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = t.server.Shutdown(ctx)
	}
	if t.listener != nil {
		_ = t.listener.Close()
	}
	t.server = nil
	t.listener = nil
	t.port = 0
}

var headTagRegex = regexp.MustCompile(`(?i)<head(\s*[^>]*)>`)

// handleProxy 处理反向代理请求，负责拉取目标内容并剥离防内嵌安全头。
func (t *Tool) handleProxy(w http.ResponseWriter, r *http.Request) {
	rawTarget := r.URL.Query().Get("url")
	if rawTarget == "" {
		http.Error(w, "缺少目标网址参数 url", http.StatusBadRequest)
		return
	}

	// 智能补充协议
	if !strings.HasPrefix(rawTarget, "http://") && !strings.HasPrefix(rawTarget, "https://") {
		rawTarget = "https://" + rawTarget
	}

	targetURL, err := url.Parse(rawTarget)
	if err != nil || targetURL.Scheme == "" || targetURL.Host == "" {
		http.Error(w, "无效的目标网址", http.StatusBadRequest)
		return
	}

	// 创建向上游的目标请求
	outReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL.String(), r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("创建代理请求失败: %v", err), http.StatusInternalServerError)
		return
	}

	// 复制除 Host/Connection 外的请求头
	for k, vv := range r.Header {
		lowerK := strings.ToLower(k)
		if lowerK == "host" || lowerK == "connection" || lowerK == "accept-encoding" {
			continue
		}
		for _, v := range vv {
			outReq.Header.Add(k, v)
		}
	}

	// 注入 User-Agent
	isMobile := r.URL.Query().Get("mobile") == "1"
	if isMobile {
		outReq.Header.Set("User-Agent", UAMobile)
	} else {
		outReq.Header.Set("User-Agent", UADesktop)
	}

	// 传递 Referer 与 Host
	outReq.Host = targetURL.Host
	outReq.Header.Set("Referer", targetURL.Scheme+"://"+targetURL.Host+"/")

	// 发起请求
	resp, err := t.httpClient.Do(outReq)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = fmt.Fprintf(w, "<html><body style='font-family:sans-serif;padding:2rem;color:#e11d48;background:#fff1f2;'><h3>代理请求失败</h3><p>%v</p><p><a href='%s' target='_blank'>尝试使用系统浏览器直接打开</a></p></body></html>", err, rawTarget)
		return
	}
	defer resp.Body.Close()

	// 复制响应头，但坚决剥离阻止内嵌与 CSP 头
	for k, vv := range resp.Header {
		lowerK := strings.ToLower(k)
		// 剥离防 iframe 嵌套的响应头
		if lowerK == "x-frame-options" ||
			lowerK == "content-security-policy" ||
			lowerK == "content-security-policy-report-only" ||
			lowerK == "frame-options" ||
			lowerK == "x-content-type-options" {
			continue
		}

		for _, v := range vv {
			// 修正 Set-Cookie，放行 SameSite=None
			if lowerK == "set-cookie" {
				v = strings.ReplaceAll(v, "SameSite=Strict", "SameSite=None")
				v = strings.ReplaceAll(v, "SameSite=Lax", "SameSite=None")
			}
			w.Header().Add(k, v)
		}
	}

	// 允许跨域与被任何 frame 嵌套
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD")
	w.Header().Del("X-Frame-Options")

	contentType := resp.Header.Get("Content-Type")
	isHTML := strings.Contains(strings.ToLower(contentType), "text/html")

	// 处理 gzip 解压（若有）
	var bodyReader io.Reader = resp.Body
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Encoding")), "gzip") {
		w.Header().Del("Content-Encoding")
		gzReader, err := gzip.NewReader(resp.Body)
		if err == nil {
			defer gzReader.Close()
			bodyReader = gzReader
		}
	}

	if !isHTML {
		// 静态资源直接透传
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, bodyReader)
		return
	}

	// 读取 HTML 内容并注入 <base href="...">
	bodyBytes, err := io.ReadAll(bodyReader)
	if err != nil {
		w.WriteHeader(resp.StatusCode)
		return
	}

	// 获取最终响应的 URL（兼容 301/302 重定向后的真实路径）
	finalURL := resp.Request.URL
	if finalURL == nil {
		finalURL = targetURL
	}
	baseURL := finalURL.Scheme + "://" + finalURL.Host + finalURL.Path
	if !strings.HasSuffix(baseURL, "/") && !strings.Contains(finalURL.Path, ".") {
		baseURL += "/"
	}

	mobileFlag := "false"
	if isMobile {
		mobileFlag = "true"
	}

	isNoScrollbar := r.URL.Query().Get("noscrollbar") == "1"
	noScrollbarFlag := "false"
	if isNoScrollbar {
		noScrollbarFlag = "true"
	}

	isDark := r.URL.Query().Get("dark") == "1"
	darkFlag := "false"
	darkStyleTag := ""
	if isDark {
		darkFlag = "true"
		darkStyleTag = `<style id="tb-dark-style">` + DarkThemeCSS + `</style>`
	}

	// 基础滚动条美化样式：彻底根除难看的横向上下滚动条，重塑为 4px 极窄半透明圆角胶囊
	scrollbarBaseStyle := `<style id="tb-base-scrollbar">
html, body {
  overflow-x: hidden !important;
  max-width: 100vw !important;
}
::-webkit-scrollbar {
  width: 4px !important;
  height: 0px !important;
}
::-webkit-scrollbar:horizontal {
  display: none !important;
  width: 0 !important;
  height: 0 !important;
  opacity: 0 !important;
}
::-webkit-scrollbar-track {
  background: transparent !important;
}
::-webkit-scrollbar-thumb {
  background: rgba(135, 135, 135, 0.28) !important;
  border-radius: 999px !important;
}
::-webkit-scrollbar-thumb:hover {
  background: rgba(135, 135, 135, 0.58) !important;
}
::-webkit-scrollbar-button {
  display: none !important;
  width: 0 !important;
  height: 0 !important;
}
::-webkit-scrollbar-corner {
  display: none !important;
  background: transparent !important;
}
* {
  scrollbar-width: thin !important;
  scrollbar-color: rgba(135, 135, 135, 0.28) transparent !important;
}
</style>`

	// 代理基地址：必须使用绝对地址，防止被 <base> 标签误解析到目标服务器！
	t.mu.RLock()
	currentPort := t.port
	t.mu.RUnlock()
	proxyBase := fmt.Sprintf("http://127.0.0.1:%d/proxy?url=", currentPort)

	// 构造注入代码：
	// 1. 阻断防内嵌跳出 (Anti-Frame-Busting)：防止网页自身的 window.top != window.self 脚本跳出 iframe
	// 2. <base href="..."> 让图片、CSS、JS 相对路径自动指向目标服务器
	// 3. 坚不可摧的链接代理拦截器：不论相对链接还是绝对链接，全部转换为绝对本地代理地址，绝不跳回原网站
	// 4. 同步当前真实阅读 URL 给外层工具箱地址栏
	// 5. 动态监听外部发来的深色模式与滚动条指令（0ms 即刻生效）
	injection := fmt.Sprintf(`<base href="%s">%s%s<script>
(function() {
  try {
    // 阻断防内嵌跳出脚本
    window.onbeforeunload = null;
    try {
      Object.defineProperty(window, 'top', { get: function() { return window.self; } });
      Object.defineProperty(window, 'parent', { get: function() { return window.self; } });
    } catch(e){}

    var PROXY_BASE = %q;
    var isMobile = %s;
    var isNoScrollbar = %s;
    var isDark = %s;
    var mobileParam = isMobile ? '&mobile=1' : '';
    var noScrollbarParam = isNoScrollbar ? '&noscrollbar=1' : '';
    var darkParam = isDark ? '&dark=1' : '';
    var DARK_CSS = %q;

    // 动态深色模式样式切换监听（父窗口 postMessage 驱动，0ms 即刻生效，无需刷新）
    window.addEventListener('message', function(e) {
      if (e.data && e.data.type === 'toolbox_set_dark') {
        isDark = !!e.data.dark;
        darkParam = isDark ? '&dark=1' : '';
        var styleEl = document.getElementById('tb-dark-style');
        if (isDark) {
          if (!styleEl) {
            styleEl = document.createElement('style');
            styleEl.id = 'tb-dark-style';
            styleEl.textContent = DARK_CSS;
            document.head.appendChild(styleEl);
          }
        } else {
          if (styleEl) {
            styleEl.remove();
          }
        }
      }
    });

    // 动态滚动条样式切换监听（父窗口 postMessage 驱动，0ms 即刻生效）
    window.addEventListener('message', function(e) {
      if (e.data && e.data.type === 'toolbox_set_scrollbar') {
        var styleEl = document.getElementById('tb-scrollbar-mode');
        if (!styleEl) {
          styleEl = document.createElement('style');
          styleEl.id = 'tb-scrollbar-mode';
          document.head.appendChild(styleEl);
        }
        if (e.data.mode === 'hidden') {
          styleEl.textContent = '::-webkit-scrollbar { display: none !important; width: 0 !important; height: 0 !important; } * { scrollbar-width: none !important; }';
        } else {
          styleEl.textContent = '';
        }
      }
    });

    // 向宿主工具箱同步当前真实小说/网页 URL
    try {
      if (window.parent && window.parent !== window) {
        window.parent.postMessage({ type: 'toolbox_web_nav', url: %q }, '*');
      }
    } catch(e){}

    // 智能将任意链接（相对路径、绝对路径、动态路径）转为本地代理 URL
    function toProxyUrl(rawUrl) {
      if (!rawUrl) return '';
      try {
        if (rawUrl.indexOf(PROXY_BASE) === 0) {
          return rawUrl;
        }
        var resolved = new URL(rawUrl, document.baseURI).href;
        if (resolved.indexOf(PROXY_BASE) === 0) {
          return resolved;
        }
        if (/^https?:\/\//i.test(resolved)) {
          return PROXY_BASE + encodeURIComponent(resolved) + darkParam + mobileParam + noScrollbarParam;
        }
      } catch(e){}
      return rawUrl;
    }

    // 核心表单代理提交处理器（支持 GET 搜索与 POST 穿透，坚决不直连）
    function submitFormViaProxy(form) {
      if (!form) return false;
      try {
        var action = form.getAttribute('action') || '';
        var method = (form.getAttribute('method') || 'GET').toUpperCase();
        var resolvedAction = new URL(action, document.baseURI).href;

        // 手工遍历表单字段，绝不依赖易抛异常的 FormData API
        var inputs = form.querySelectorAll('input, select, textarea');
        var queryParts = [];
        for (var i = 0; i < inputs.length; i++) {
          var inp = inputs[i];
          var name = inp.name || inp.getAttribute('name');
          if (!name || inp.disabled) continue;
          if (inp.type === 'radio' || inp.type === 'checkbox') {
            if (!inp.checked) continue;
          }
          if (inp.type === 'submit' || inp.type === 'button' || inp.type === 'reset' || inp.type === 'image') {
            continue;
          }
          queryParts.push(encodeURIComponent(name) + '=' + encodeURIComponent(inp.value || ''));
        }

        if (method === 'GET') {
          var fullUrl = resolvedAction;
          if (queryParts.length > 0) {
            fullUrl += (fullUrl.indexOf('?') >= 0 ? '&' : '?') + queryParts.join('&');
          }
          var targetUrl = toProxyUrl(fullUrl);
          window.location.href = targetUrl;
          return true;
        } else {
          form.action = toProxyUrl(resolvedAction);
          return true;
        }
      } catch(err) {
        console.error('表单代理转发失败:', err);
      }
      return false;
    }

    // 1. 全局捕获点击事件（处理超链接 a，以及各类提交/搜索按钮）
    document.addEventListener('click', function(e) {
      var a = e.target && e.target.closest ? e.target.closest('a') : null;
      if (a && a.href) {
        var rawHref = a.getAttribute('href');
        if (!rawHref || rawHref.startsWith('javascript:') || rawHref.startsWith('#') || rawHref.startsWith('tel:') || rawHref.startsWith('mailto:')) {
          return;
        }
        e.preventDefault();
        e.stopPropagation();
        var targetUrl = toProxyUrl(a.href);
        window.location.href = targetUrl;
        return;
      }

      // 捕获搜索按钮或各类提交按钮
      var submitBtn = e.target && e.target.closest ? e.target.closest('button[type=submit], input[type=submit], button[name=submit], .search-btn, #search-btn') : null;
      if (submitBtn) {
        var form = submitBtn.form || (submitBtn.closest ? submitBtn.closest('form') : null);
        if (form) {
          e.preventDefault();
          e.stopPropagation();
          submitFormViaProxy(form);
        }
      }
    }, true);

    // 2. 全局捕获输入框回车事件（站内搜索回车即刻触发代理转发）
    document.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') {
        var target = e.target;
        if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA')) {
          var form = target.form || (target.closest ? target.closest('form') : null);
          if (form) {
            e.preventDefault();
            e.stopPropagation();
            submitFormViaProxy(form);
          }
        }
      }
    }, true);

    // 3. 全局捕获表单原生 submit 事件（第一优先级阻止冒泡，强制代理）
    document.addEventListener('submit', function(e) {
      e.preventDefault();
      e.stopPropagation();
      var form = e.target ? (e.target.closest ? e.target.closest('form') : e.target) : null;
      if (!form && e.target && e.target.form) form = e.target.form;
      submitFormViaProxy(form);
    }, true);

    // 4. 拦截代码内调用的 HTMLFormElement.prototype.submit
    var originalFormSubmit = HTMLFormElement.prototype.submit;
    HTMLFormElement.prototype.submit = function() {
      try {
        if (submitFormViaProxy(this)) {
          return;
        }
      } catch(e){}
      return originalFormSubmit.apply(this, arguments);
    };

    // 5. 拦截 window.open 弹窗
    window.open = function(url) {
      if (url) {
        var targetUrl = toProxyUrl(url);
        window.location.href = targetUrl;
      }
      return window;
    };

    // 预处理所有链接目标，禁止 _blank / _top 跳出当前 iframe
    function sanitizeLinks() {
      var links = document.querySelectorAll('a[href]');
      for (var i = 0; i < links.length; i++) {
        var link = links[i];
        if (link.target && link.target !== '_self') {
          link.target = '_self';
        }
      }
    }

    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', sanitizeLinks);
    } else {
      sanitizeLinks();
    }
  } catch(err) {
    console.error('代理注入脚本执行异常:', err);
  }
})();
</script>`, baseURL, darkStyleTag, scrollbarBaseStyle, proxyBase, mobileFlag, noScrollbarFlag, darkFlag, DarkThemeCSS, finalURL.String())

	htmlContent := string(bodyBytes)
	if headTagRegex.MatchString(htmlContent) {
		htmlContent = headTagRegex.ReplaceAllString(htmlContent, "$0"+injection)
	} else {
		htmlContent = injection + htmlContent
	}

	// 更新 Content-Length 并回写
	w.Header().Del("Content-Length")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write([]byte(htmlContent))
}

// openExternal 打开系统默认浏览器。
func (t *Tool) openExternal(targetURL string) (any, error) {
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "https://" + targetURL
	}

	cmd := exec.Command("cmd", "/c", "start", targetURL)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("调用系统浏览器失败: %w", err)
	}
	return map[string]string{"url": targetURL}, nil
}
