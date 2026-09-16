// Package regextester 提供「正则表达式测试」工具模块：
//   - 支持在线正则匹配调试、捕获组（含命名捕获组）拆解
//   - 支持正则表达式文本替换
//   - 支持匹配模式修饰符（大小写敏感/不敏感、多行模式、dotAll 单行模式）
package regextester

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"toolbox/internal/tools"
)

const ToolID = "regex-tester"

const (
	ActionMatch   = "match"
	ActionReplace = "replace"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "正则表达式测试",
		Description: "正则表达式在线测试、匹配高亮、捕获组拆解、正则文本替换与常用正则速查表",
		Category:    tools.CatDev, // 归入「开发辅助」分类
		Tags:        []string{"正则", "regex", "regexp", "匹配", "替换", "速查表", "捕获组"},
		Keywords: []string{
			"正则", "正则表达式", "regex", "regexp", "正则匹配", "正则替换",
			"手机号正则", "邮箱正则", "ip正则", "url正则", "捕获组",
		},
		Icon:     "code",
		Order:    30,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "",
		Degraded: "本地算法，离线完全正常使用",
	}
}

type Payload struct {
	Action      string `json:"action"`      // match | replace
	Pattern     string `json:"pattern"`     // 正则表达式
	Text        string `json:"text"`        // 待匹配文本
	ReplaceWith string `json:"replaceWith"` // 替换目标字符串
	Flags       string `json:"flags"`       // i, m, s
}

type MatchDetail struct {
	Index   int     `json:"index"`   // 匹配开始字节索引
	End     int     `json:"end"`     // 匹配结束字节索引
	Content string  `json:"content"` // 匹配到的完整文本
	Groups  []Group `json:"groups"`  // 捕获组列表
}

type Group struct {
	Index   int    `json:"index"`   // 捕获组序号 (1-based)
	Name    string `json:"name"`    // 命名捕获组名称
	Content string `json:"content"` // 捕获组内容
}

type MatchResult struct {
	Matched    bool          `json:"matched"`
	TotalCount int           `json:"totalCount"`
	Matches    []MatchDetail `json:"matches"`
	Replaced   string        `json:"replaced,omitempty"`
	ElapsedMs  float64       `json:"elapsedMs"`
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	if p.Pattern == "" {
		return nil, fmt.Errorf("正则表达式不能为空")
	}

	startTm := time.Now()

	expr := p.Pattern
	var prefix strings.Builder
	if strings.Contains(p.Flags, "i") && !strings.HasPrefix(expr, "(?i)") {
		prefix.WriteString("(?i)")
	}
	if strings.Contains(p.Flags, "m") && !strings.HasPrefix(expr, "(?m)") {
		prefix.WriteString("(?m)")
	}
	if strings.Contains(p.Flags, "s") && !strings.HasPrefix(expr, "(?s)") {
		prefix.WriteString("(?s)")
	}
	expr = prefix.String() + expr

	re, err := regexp.Compile(expr)
	if err != nil {
		return nil, fmt.Errorf("正则表达式语法错误: %v", err)
	}

	subNames := re.SubexpNames()

	if p.Action == ActionReplace {
		replaced := re.ReplaceAllString(p.Text, p.ReplaceWith)
		elapsed := time.Since(startTm).Seconds() * 1000
		return &MatchResult{
			Matched:   replaced != p.Text,
			Replaced:  replaced,
			ElapsedMs: elapsed,
		}, nil
	}

	// 匹配模式
	allIndices := re.FindAllStringSubmatchIndex(p.Text, -1)
	matches := make([]MatchDetail, 0, len(allIndices))

	for _, idxs := range allIndices {
		if len(idxs) < 2 {
			continue
		}
		matchStart, matchEnd := idxs[0], idxs[1]
		content := p.Text[matchStart:matchEnd]

		groups := make([]Group, 0)
		for g := 1; g < len(idxs)/2; g++ {
			gStart := idxs[g*2]
			gEnd := idxs[g*2+1]
			gContent := ""
			if gStart >= 0 && gEnd >= 0 && gEnd <= len(p.Text) {
				gContent = p.Text[gStart:gEnd]
			}
			gName := ""
			if g < len(subNames) {
				gName = subNames[g]
			}
			groups = append(groups, Group{
				Index:   g,
				Name:    gName,
				Content: gContent,
			})
		}

		matches = append(matches, MatchDetail{
			Index:   matchStart,
			End:     matchEnd,
			Content: content,
			Groups:  groups,
		})
	}

	elapsed := time.Since(startTm).Seconds() * 1000
	return &MatchResult{
		Matched:    len(matches) > 0,
		TotalCount: len(matches),
		Matches:    matches,
		ElapsedMs:  elapsed,
	}, nil
}
