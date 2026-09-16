// Package urlencoder 提供「URL 编解码与 Query 参数解析器」工具模块：
//   - URL 字符串 Encode / Decode
//   - 完整 URL 结构拆解（协议、主机、端口、路径、Query 参数、哈希锚点）
//   - Query 查询参数可视拆解表与组装构建完整 URL
package urlencoder

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"toolbox/internal/tools"
)

const ToolID = "url-encoder"

const (
	ActionEncode = "encode"
	ActionDecode = "decode"
	ActionParse  = "parse"
	ActionBuild  = "build"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "URL 编解码与参数解析",
		Description: "URL 编码解码、全量/组件编解码，以及完整 URL 结构拆解与 Query 查询参数解析重组表",
		Category:    tools.CatEncoding, // 归入「编码转换」分类
		Tags:        []string{"url", "encode", "decode", "url编码", "url解码", "query", "url解析", "uri"},
		Keywords: []string{
			"url", "uri", "urlencode", "urldecode", "url编码", "url解码",
			"query", "url解析", "域名", "参数拆解", "http", "https",
		},
		Icon:     "binary",
		Order:    40,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "",
		Degraded: "本地算法，离线完全正常使用",
	}
}

type Payload struct {
	Action   string       `json:"action"`   // encode | decode | parse | build
	Raw      string       `json:"raw"`      // 输入的 URL 或字符串
	Mode     string       `json:"mode"`     // query | component | path
	BuildReq BuildRequest `json:"buildReq"` // 组装 URL 参数
}

type BuildRequest struct {
	Scheme   string      `json:"scheme"`   // http | https
	Host     string      `json:"host"`     // example.com
	Port     string      `json:"port"`     // 8080
	Path     string      `json:"path"`     // /api/v1/user
	Params   []QueryItem `json:"params"`   // [{key: "id", value: "1001"}]
	Fragment string      `json:"fragment"` // hash
}

type QueryItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ParseURLResult struct {
	FullURL  string      `json:"fullUrl"`  // 完整 URL
	Scheme   string      `json:"scheme"`   // 协议
	Host     string      `json:"host"`     // 域名
	Port     string      `json:"port"`     // 端口
	Path     string      `json:"path"`     // 路径
	RawQuery string      `json:"rawQuery"` // 原始 Query
	Params   []QueryItem `json:"params"`   // 解析出的 key-value 参数列表
	Fragment string      `json:"fragment"` // 哈希 #
}

type CodecResult struct {
	Result string          `json:"result"`
	Parsed *ParseURLResult `json:"parsed,omitempty"`
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	switch p.Action {
	case ActionEncode:
		var res string
		switch p.Mode {
		case "component", "path":
			res = url.PathEscape(p.Raw)
		default: // "query"
			res = url.QueryEscape(p.Raw)
		}
		return &CodecResult{Result: res}, nil

	case ActionDecode:
		res, err := url.QueryUnescape(p.Raw)
		if err != nil {
			res, err = url.PathUnescape(p.Raw)
			if err != nil {
				return nil, fmt.Errorf("URL 解码失败: %v", err)
			}
		}
		return &CodecResult{Result: res}, nil

	case ActionParse:
		return parseURL(p.Raw)

	case ActionBuild:
		return buildURL(&p.BuildReq)

	default:
		return parseURL(p.Raw)
	}
}

func parseURL(rawInput string) (*ParseURLResult, error) {
	rawInput = strings.TrimSpace(rawInput)
	if rawInput == "" {
		return nil, fmt.Errorf("请输入要解析的 URL 字符串")
	}

	// 自动补齐协议头以便 net/url 能解析
	parseStr := rawInput
	if !strings.Contains(parseStr, "://") && !strings.HasPrefix(parseStr, "//") {
		parseStr = "http://" + parseStr
	}

	u, err := url.Parse(parseStr)
	if err != nil {
		return nil, fmt.Errorf("无法解析 URL: %v", err)
	}

	hostName := u.Hostname()
	portStr := u.Port()

	// 提取 Query 参数
	var params []QueryItem
	qMap := u.Query()
	for k, vals := range qMap {
		for _, v := range vals {
			params = append(params, QueryItem{Key: k, Value: v})
		}
	}

	scheme := u.Scheme
	if !strings.Contains(rawInput, "://") {
		scheme = "" // 如果原输入没有协议头，返回空
	}

	return &ParseURLResult{
		FullURL:  rawInput,
		Scheme:   scheme,
		Host:     hostName,
		Port:     portStr,
		Path:     u.Path,
		RawQuery: u.RawQuery,
		Params:   params,
		Fragment: u.Fragment,
	}, nil
}

func buildURL(req *BuildRequest) (*CodecResult, error) {
	var sb strings.Builder

	scheme := strings.TrimSpace(req.Scheme)
	if scheme == "" {
		scheme = "https"
	}
	sb.WriteString(scheme)
	sb.WriteString("://")

	host := strings.TrimSpace(req.Host)
	if host == "" {
		host = "localhost"
	}
	sb.WriteString(host)

	port := strings.TrimSpace(req.Port)
	if port != "" {
		if _, err := strconv.Atoi(port); err == nil {
			sb.WriteString(":")
			sb.WriteString(port)
		}
	}

	path := strings.TrimSpace(req.Path)
	if path != "" {
		if !strings.HasPrefix(path, "/") {
			sb.WriteString("/")
		}
		sb.WriteString(path)
	}

	if len(req.Params) > 0 {
		sb.WriteString("?")
		qValues := url.Values{}
		for _, item := range req.Params {
			if item.Key != "" {
				qValues.Add(item.Key, item.Value)
			}
		}
		sb.WriteString(qValues.Encode())
	}

	if req.Fragment != "" {
		sb.WriteString("#")
		sb.WriteString(strings.TrimPrefix(req.Fragment, "#"))
	}

	full := sb.String()
	parsed, _ := parseURL(full)

	return &CodecResult{
		Result: full,
		Parsed: parsed,
	}, nil
}
