// Package textdiff 提供「文本对比 (Diff)」工具模块：
//   - 基于最长公共子序列（LCS）算法计算两段文本的差异
//   - 提供并排（Side-by-Side）与行内（Unified）两套行级对齐结构
//   - 支持忽略大小写、忽略行首尾空白字符
//   - 统计新增行数、删除行数与相同行数
package textdiff

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"toolbox/internal/tools"
)

const ToolID = "text-diff"

const ActionDiff = "diff"

type Payload struct {
	Action           string `json:"action"`
	Original         string `json:"original"`
	Modified         string `json:"modified"`
	IgnoreWhitespace bool   `json:"ignoreWhitespace"`
	IgnoreCase       bool   `json:"ignoreCase"`
}

type DiffLine struct {
	Type    string `json:"type"` // "equal" | "delete" | "insert"
	OldLine int    `json:"oldLine"`
	NewLine int    `json:"newLine"`
	Text    string `json:"text"`
}

type SideBySideRow struct {
	LeftType  string `json:"leftType"` // "normal" | "delete" | "empty"
	LeftNum   int    `json:"leftNum"`
	LeftText  string `json:"leftText"`
	RightType string `json:"rightType"` // "normal" | "insert" | "empty"
	RightNum  int    `json:"rightNum"`
	RightText string `json:"rightText"`
}

type DiffStats struct {
	Additions int `json:"additions"`
	Deletions int `json:"deletions"`
	Unchanged int `json:"unchanged"`
}

type DiffResult struct {
	Stats      DiffStats       `json:"stats"`
	Unified    []DiffLine      `json:"unified"`
	SideBySide []SideBySideRow `json:"sideBySide"`
}

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "文本对比",
		Description: "文本与代码差异对比工具：支持并排与行内视图、行号对齐、差异统计及忽略空白字符",
		Category:    tools.CatText,
		Tags:        []string{"Diff", "对比", "文本比对", "代码对比", "差异", "LCS"},
		Keywords: []string{
			"diff", "compare", "text diff", "文本对比", "代码对比", "差异对比", "找不同",
		},
		Icon:     "text",
		Order:    30,
		DocPath:  "docs/文本对比使用说明.md",
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		Degraded: "纯本地离线文本对比，无数据外传",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	if strings.TrimSpace(payload) == "" {
		return nil, fmt.Errorf("参数不能为空")
	}
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}
	if p.Action != "" && p.Action != ActionDiff {
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}

	return t.computeDiff(ctx, p.Original, p.Modified, p.IgnoreWhitespace, p.IgnoreCase)
}

const maxDPMatrixCells = 4_000_000

func (t *Tool) computeDiff(ctx context.Context, original, modified string, ignoreWs, ignoreCase bool) (DiffResult, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return DiffResult{}, err
		}
	}
	linesA := splitLines(original)
	linesB := splitLines(modified)

	// 1. 裁剪公共前缀与后缀，大幅缩小 LCS 矩阵规模
	prefixLen := 0
	for prefixLen < len(linesA) && prefixLen < len(linesB) && lineEquals(linesA[prefixLen], linesB[prefixLen], ignoreWs, ignoreCase) {
		prefixLen++
	}

	suffixLen := 0
	for suffixLen < len(linesA)-prefixLen && suffixLen < len(linesB)-prefixLen &&
		lineEquals(linesA[len(linesA)-1-suffixLen], linesB[len(linesB)-1-suffixLen], ignoreWs, ignoreCase) {
		suffixLen++
	}

	midA := linesA[prefixLen : len(linesA)-suffixLen]
	midB := linesB[prefixLen : len(linesB)-suffixLen]

	if len(midA)*len(midB) > maxDPMatrixCells {
		return DiffResult{}, fmt.Errorf("差异区间过大（%d × %d 行），超出安全矩阵上限，请分段后再进行对比", len(midA), len(midB))
	}

	unified := make([]DiffLine, 0, len(linesA)+len(linesB))
	for k := 0; k < prefixLen; k++ {
		unified = append(unified, DiffLine{
			Type:    "equal",
			OldLine: k + 1,
			NewLine: k + 1,
			Text:    linesB[k],
		})
	}

	if len(midA) > 0 || len(midB) > 0 {
		lcs := computeLCSMatrix(midA, midB, ignoreWs, ignoreCase)
		midUnified := backtrackUnified(lcs, midA, midB, ignoreWs, ignoreCase, prefixLen, prefixLen)
		unified = append(unified, midUnified...)
	}

	for k := 0; k < suffixLen; k++ {
		oldNum := len(linesA) - suffixLen + k + 1
		newNum := len(linesB) - suffixLen + k + 1
		unified = append(unified, DiffLine{
			Type:    "equal",
			OldLine: oldNum,
			NewLine: newNum,
			Text:    linesB[newNum-1],
		})
	}

	// 生成并排对齐行
	sideBySide, stats := buildSideBySide(unified)

	return DiffResult{
		Stats:      stats,
		Unified:    unified,
		SideBySide: sideBySide,
	}, nil
}

func splitLines(s string) []string {
	// 规范化 CRLF -> LF
	norm := strings.ReplaceAll(s, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	if norm == "" {
		return []string{}
	}
	return strings.Split(norm, "\n")
}

func lineEquals(a, b string, ignoreWs, ignoreCase bool) bool {
	if ignoreWs {
		a = strings.TrimSpace(a)
		b = strings.TrimSpace(b)
	}
	if ignoreCase {
		a = strings.ToLower(a)
		b = strings.ToLower(b)
	}
	return a == b
}

func computeLCSMatrix(a, b []string, ignoreWs, ignoreCase bool) [][]int {
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if lineEquals(a[i], b[j], ignoreWs, ignoreCase) {
				dp[i+1][j+1] = dp[i][j] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i+1][j+1] = dp[i+1][j]
			} else {
				dp[i+1][j+1] = dp[i][j+1]
			}
		}
	}
	return dp
}

func backtrackUnified(dp [][]int, a, b []string, ignoreWs, ignoreCase bool, oldOffset, newOffset int) []DiffLine {
	i, j := len(a), len(b)
	rev := make([]DiffLine, 0, i+j)

	for i > 0 || j > 0 {
		if i > 0 && j > 0 && lineEquals(a[i-1], b[j-1], ignoreWs, ignoreCase) {
			rev = append(rev, DiffLine{
				Type:    "equal",
				OldLine: oldOffset + i,
				NewLine: newOffset + j,
				Text:    b[j-1],
			})
			i--
			j--
		} else if j > 0 && (i == 0 || dp[i][j-1] >= dp[i-1][j]) {
			rev = append(rev, DiffLine{
				Type:    "insert",
				OldLine: 0,
				NewLine: newOffset + j,
				Text:    b[j-1],
			})
			j--
		} else if i > 0 && (j == 0 || dp[i][j-1] < dp[i-1][j]) {
			rev = append(rev, DiffLine{
				Type:    "delete",
				OldLine: oldOffset + i,
				NewLine: 0,
				Text:    a[i-1],
			})
			i--
		}
	}

	// 反转
	out := make([]DiffLine, len(rev))
	for idx, item := range rev {
		out[len(rev)-1-idx] = item
	}
	return out
}

func buildSideBySide(unified []DiffLine) ([]SideBySideRow, DiffStats) {
	rows := make([]SideBySideRow, 0, len(unified))
	var stats DiffStats

	idx := 0
	n := len(unified)

	for idx < n {
		curr := unified[idx]

		if curr.Type == "equal" {
			stats.Unchanged++
			rows = append(rows, SideBySideRow{
				LeftType:  "normal",
				LeftNum:   curr.OldLine,
				LeftText:  curr.Text,
				RightType: "normal",
				RightNum:  curr.NewLine,
				RightText: curr.Text,
			})
			idx++
		} else {
			// 聚合一段连续的 delete 和 insert
			delBuffer := make([]DiffLine, 0)
			insBuffer := make([]DiffLine, 0)

			for idx < n && unified[idx].Type != "equal" {
				if unified[idx].Type == "delete" {
					delBuffer = append(delBuffer, unified[idx])
					stats.Deletions++
				} else if unified[idx].Type == "insert" {
					insBuffer = append(insBuffer, unified[idx])
					stats.Additions++
				}
				idx++
			}

			maxLen := len(delBuffer)
			if len(insBuffer) > maxLen {
				maxLen = len(insBuffer)
			}

			for k := 0; k < maxLen; k++ {
				var row SideBySideRow
				if k < len(delBuffer) {
					row.LeftType = "delete"
					row.LeftNum = delBuffer[k].OldLine
					row.LeftText = delBuffer[k].Text
				} else {
					row.LeftType = "empty"
					row.LeftNum = 0
					row.LeftText = ""
				}

				if k < len(insBuffer) {
					row.RightType = "insert"
					row.RightNum = insBuffer[k].NewLine
					row.RightText = insBuffer[k].Text
				} else {
					row.RightType = "empty"
					row.RightNum = 0
					row.RightText = ""
				}
				rows = append(rows, row)
			}
		}
	}

	return rows, stats
}
