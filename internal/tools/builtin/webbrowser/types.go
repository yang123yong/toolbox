// Package webbrowser types.go 定义内嵌网页浏览器的常量、动作指令与交互数据模型
package webbrowser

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

// ScrollbarBaseStyle 基础滚动条美化样式：彻底根除横向滚动条，重塑为 4px 极窄半透明圆角胶囊
const ScrollbarBaseStyle = `<style id="tb-base-scrollbar">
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
