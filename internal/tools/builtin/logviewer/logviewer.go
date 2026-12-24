// Package logviewer 提供「大文件日志查看器」工具模块：
//   - 按块从文件尾部向前读取（tail / before），不把整个文件载入内存
//   - 流式扫描统计总行数（带按路径+大小+修改时间的结果缓存）并支持关键字 / 正则搜索
//   - 实时跟踪（since）按字节偏移增量读取新增内容，检测文件截断/轮转
//   - 自动识别 UTF-8（含 BOM）与 GBK 编码，逐行解码展示
//   - 单行超长时截断展示，避免一行几十 MB 的日志撑爆前端
package logviewer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"toolbox/internal/tools"
)

const ToolID = "log-viewer"

// 支持的前端动作。
const (
	ActionSelectFile = "select-file" // 打开系统文件选择对话框
	ActionOpen       = "open"        // 打开文件：元信息 + 编码识别 + 行数统计
	ActionTail       = "tail"        // 读取文件末尾 N 行
	ActionBefore     = "before"      // 读取指定字节偏移之前的 N 行（向上翻页）
	ActionAround     = "around"      // 读取指定字节偏移附近的上下文行（搜索结果定位）
	ActionSince      = "since"       // 实时跟踪：从字节偏移增量读取新增行
	ActionSearch     = "search"      // 流式关键字 / 正则搜索
)

// Payload 是前端传入的请求参数（统一 JSON 字符串）。
type Payload struct {
	Action        string `json:"action"`
	Path          string `json:"path"`
	Lines         int    `json:"lines"`         // tail / before 读取行数
	Offset        int64  `json:"offset"`        // since / around 的字节偏移；search 的起始扫描偏移
	EndOffset     int64  `json:"endOffset"`     // before 的结束字节偏移（不含）
	EndLine       int64  `json:"endLine"`       // before 结束偏移对应行的行号
	LineNo        int64  `json:"lineNo"`        // around 定位行号；search 起始行号
	Before        int    `json:"before"`        // around 向上保留行数
	After         int    `json:"after"`         // around 向下保留行数
	Keyword       string `json:"keyword"`       // 搜索关键字
	Regex         bool   `json:"regex"`         // 是否按正则表达式匹配
	CaseSensitive bool   `json:"caseSensitive"` // 是否区分大小写
	MaxResults    int    `json:"maxResults"`    // 单次搜索最多返回的匹配条数
	Encoding      string `json:"encoding"`      // 强制编码：utf-8 | gbk；为空则自动识别
}

// LogLine 是一行日志的展示结构。
type LogLine struct {
	No        int64  `json:"no"`                  // 行号（从 1 开始，0 表示未知）
	Text      string `json:"text"`                // 解码后的行文本（不含行尾换行符）
	Off       int64  `json:"off"`                 // 该行起始字节偏移，用于定位与翻页
	Truncated bool   `json:"truncated,omitempty"` // 行超长被截断
}

// FileMeta 是 open 动作返回的文件元信息。
type FileMeta struct {
	Path        string `json:"path"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	ModifiedAt  int64  `json:"modifiedAt"` // 毫秒时间戳
	Encoding    string `json:"encoding"`   // 展示用编码名
	EncodingKey string `json:"encodingKey"`
	TotalLines  int64  `json:"totalLines"`
}

// ChunkResult 是 tail / before / around 动作返回的行块。
type ChunkResult struct {
	Lines       []LogLine `json:"lines"`
	TotalLines  int64     `json:"totalLines"`
	StartLine   int64     `json:"startLine"`
	HasMore     bool      `json:"hasMore"` // 当前块之前是否还有更早的行
	FromOffset  int64     `json:"fromOffset"`
	ToOffset    int64     `json:"toOffset"`
	Size        int64     `json:"size"`
	ModifiedAt  int64     `json:"modifiedAt"`
	Encoding    string    `json:"encoding"`
	EncodingKey string    `json:"encodingKey"`
	Truncated   bool      `json:"truncated"` // 是否有行因超长被截断
}

// SinceResult 是 since 动作（实时跟踪）返回的增量结果。
type SinceResult struct {
	Lines       []LogLine `json:"lines"`
	NextOffset  int64     `json:"nextOffset"`
	NextLine    int64     `json:"nextLine"`
	Size        int64     `json:"size"`
	ModifiedAt  int64     `json:"modifiedAt"`
	Reset       bool      `json:"reset"`   // 文件被截断/轮转，前端应重新加载末尾
	HasMore     bool      `json:"hasMore"` // 单次增量超过上限，仍有未读完内容
	Encoding    string    `json:"encoding"`
	EncodingKey string    `json:"encodingKey"`
}

// SearchResult 是 search 动作返回的匹配结果。
type SearchResult struct {
	Matches      []LogLine `json:"matches"`
	NextOffset   int64     `json:"nextOffset"`
	NextLine     int64     `json:"nextLine"`
	HasMore      bool      `json:"hasMore"`
	ScannedLines int64     `json:"scannedLines"`
	ScannedBytes int64     `json:"scannedBytes"`
	Size         int64     `json:"size"`
	Encoding     string    `json:"encoding"`
	EncodingKey  string    `json:"encodingKey"`
}

// lineCountEntry 缓存文件行数统计结果。
type lineCountEntry struct {
	size      int64
	modNano   int64
	lineCount int64
}

// Tool 实现 tools.Tool 接口，仅缓存行数统计，不持有文件句柄。
type Tool struct {
	mu         sync.Mutex
	lineCounts map[string]lineCountEntry
}

// New 创建大文件日志查看器工具实例。
func New() *Tool {
	return &Tool{lineCounts: make(map[string]lineCountEntry)}
}

// Info 返回工具元信息。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "大文件日志查看器",
		Description: "GB 级日志流式查看：按块从文件尾部读取，支持关键字/正则搜索、实时跟踪与 UTF-8/GBK 编码识别",
		Category:    tools.CatText,
		Tags:        []string{"日志", "大文件", "查看", "tail", "搜索", "grep", "GBK", "UTF-8", "实时跟踪"},
		Keywords: []string{
			"log", "logs", "log viewer", "tail", "grep", "search", "large file",
			"日志", "日志查看", "日志查看器", "大文件", "大日志", "实时日志", "日志搜索", "查看日志",
		},
		Icon:     "file",
		Order:    25,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/大文件日志查看器使用说明.md",
		Degraded: "纯本地离线读取，按块流式访问，不整文件载入内存",
	}
}

// Run 分发前端请求。
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(payload) == "" {
		return nil, fmt.Errorf("参数解析失败: 请求参数不能为空")
	}
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionSelectFile:
		return t.handleSelectFile(ctx, p)
	case ActionOpen:
		return t.handleOpen(ctx, p)
	case ActionTail:
		return t.handleTail(ctx, p)
	case ActionBefore:
		return t.handleBefore(ctx, p)
	case ActionAround:
		return t.handleAround(ctx, p)
	case ActionSince:
		return t.handleSince(ctx, p)
	case ActionSearch:
		return t.handleSearch(ctx, p)
	case "":
		return nil, fmt.Errorf("缺少 action 参数")
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}
