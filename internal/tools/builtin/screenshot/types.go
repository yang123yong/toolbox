// Package screenshot 提供「屏幕截图」工具模块：
//   - Windows 原生 Win32 冻结全屏选区截图（支持多显示器、负坐标与高分屏混合 DPI 物理像素捕捉）
//   - 全屏与指定显示器截图、自动隐藏主窗体、延迟倒计时
//   - 截图图像写入系统剪贴板 (CF_DIB) 与本地 PNG/JPEG 文件保存
package screenshot

const ToolID = "screenshot"

const (
	ActionCaptureRegion     = "capture-region"
	ActionCaptureFullscreen = "capture-fullscreen"
	ActionCaptureScroll     = "capture-scroll"
	ActionListDisplays      = "list-displays"
	ActionCopyImage         = "copy-image"
	ActionSaveImage         = "save-image"
	ActionPinImage          = "pin-image"
	ActionRecognizeOCR      = "ocr-image"
	ActionLoadCapture       = "load-capture"
	ActionReleaseCapture    = "release-capture"
)

// Payload 定义前端传入截图工具的 JSON 请求参数
type Payload struct {
	Action       string `json:"action"`
	HideWindow   bool   `json:"hideWindow,omitempty"`
	DelayMs      int    `json:"delayMs,omitempty"`
	AutoCopy     bool   `json:"autoCopy,omitempty"`
	AutoConfirm  bool   `json:"autoConfirm,omitempty"`
	OverlayEdit  bool   `json:"overlayEdit,omitempty"`
	Color        string `json:"color,omitempty"`
	StrokeWidth  int    `json:"strokeWidth,omitempty"`
	ScrollMode   string `json:"scrollMode,omitempty"`   // auto | manual
	DisplayIndex int    `json:"displayIndex,omitempty"` // -1 表示全部虚拟桌面，>=0 表示指定显示器序号
	DataURL      string `json:"dataUrl,omitempty"`
	CacheID      string `json:"cacheId,omitempty"`
	Format       string `json:"format,omitempty"` // png | jpeg
	FileName     string `json:"fileName,omitempty"`
}

// DisplayInfo 描述单个物理显示器的几何信息
type DisplayInfo struct {
	Index     int    `json:"index"`
	Name      string `json:"name"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	IsPrimary bool   `json:"isPrimary"`
}

// CaptureResult 返回截图编码结果或取消状态
type CaptureResult struct {
	Cancelled       bool          `json:"cancelled"`
	DataURL         string        `json:"dataUrl,omitempty"`
	CacheID         string        `json:"cacheId,omitempty"`
	Width           int           `json:"width"`
	Height          int           `json:"height"`
	X               int           `json:"x"`
	Y               int           `json:"y"`
	FrameCount      int           `json:"frameCount,omitempty"`
	DurationMs      int64         `json:"durationMs"`
	ClipboardCopied bool          `json:"clipboardCopied"`
	SavedFileName   string        `json:"savedFileName,omitempty"`
	SavedPath       string        `json:"savedPath,omitempty"`
	Pinned          bool          `json:"pinned,omitempty"`
	SkipHistory     bool          `json:"skipHistory,omitempty"`
	Displays        []DisplayInfo `json:"displays,omitempty"`
}
