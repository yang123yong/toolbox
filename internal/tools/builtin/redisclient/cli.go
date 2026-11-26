// Package redisclient 负责 Redis 交互式 CLI 命令解析、分词执行与纯文本结果集格式化
package redisclient

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// handleExecCmd 执行命令行控制台原始命令
func (t *Tool) handleExecCmd(ctx context.Context, command string) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	command = strings.TrimSpace(command)
	if command == "" {
		return nil, errors.New("命令不能为空")
	}

	args, err := parseCommandLine(command)
	if err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, errors.New("无效的命令参数")
	}

	start := time.Now()
	iArgs := make([]any, len(args))
	for i, a := range args {
		iArgs[i] = a
	}

	cmdResult := client.Do(ctx, iArgs...)
	duration := float64(time.Since(start).Microseconds()) / 1000.0

	if err := cmdResult.Err(); err != nil {
		return map[string]any{
			"success":    false,
			"error":      err.Error(),
			"durationMs": duration,
		}, nil
	}

	val := cmdResult.Val()
	formatted := formatRedisOutput(val)

	return map[string]any{
		"success":    true,
		"result":     formatted,
		"raw":        val,
		"durationMs": duration,
	}, nil
}

// parseCommandLine 解析 CLI 命令（支持引号与反斜杠转义参数）
func parseCommandLine(s string) ([]string, error) {
	var args []string
	var current strings.Builder
	inQuote := false
	quoteChar := rune(0)
	escaped := false

	for _, r := range s {
		switch {
		case escaped:
			switch r {
			case 'n':
				current.WriteByte('\n')
			case 'r':
				current.WriteByte('\r')
			case 't':
				current.WriteByte('\t')
			default:
				current.WriteRune(r)
			}
			escaped = false
		case r == '\\':
			escaped = true
		case inQuote:
			if r == quoteChar {
				inQuote = false
			} else {
				current.WriteRune(r)
			}
		case r == '\'' || r == '"':
			inQuote = true
			quoteChar = r
		case r == ' ' || r == '\t' || r == '\r' || r == '\n':
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if escaped {
		return nil, errors.New("命令末尾存在未完成的反斜杠转义")
	}
	if inQuote {
		return nil, errors.New("命令中存在未闭合的引号")
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args, nil
}

// formatRedisOutput 格式化 Redis 任意返回类型为清晰的输出字符串
func formatRedisOutput(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case int64:
		return fmt.Sprintf("(integer) %d", val)
	case []any:
		var sb strings.Builder
		for i, item := range val {
			sb.WriteString(fmt.Sprintf("%d) %s\n", i+1, formatRedisOutput(item)))
		}
		return strings.TrimRight(sb.String(), "\n")
	case nil:
		return "(nil)"
	default:
		return fmt.Sprintf("%v", val)
	}
}
