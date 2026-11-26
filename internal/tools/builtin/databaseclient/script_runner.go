// Package databaseclient SQL 脚本文件批次解析与流式调度执行引擎
package databaseclient

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// splitSQLStatements 将一段可能包含多条语句、行内注释 (--/#)、块级注释 (/* */) 与各类型引号字符串 ('/"/`) 的 SQL 脚本文本智能切分为独立的单句 SQL 切片
func splitSQLStatements(script string) []string {
	return splitSQLStatementsDialect(script, true)
}

func splitSQLStatementsDialect(script string, allowBackslashEscape bool) []string {
	var statements []string
	var current strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	inBacktick := false
	inLineComment := false
	inBlockComment := false
	runes := []rune(script)
	n := len(runes)

	for i := 0; i < n; i++ {
		r := runes[i]
		next := rune(0)
		if i+1 < n {
			next = runes[i+1]
		}

		// 单行注释 -- 或 #
		if inLineComment {
			if r == '\n' {
				inLineComment = false
			}
			continue
		}

		// 块注释 /* ... */
		if inBlockComment {
			if r == '*' && next == '/' {
				inBlockComment = false
				i++ // 跳过 '/' 字符
			}
			continue
		}

		// 单引号字符串内部（同时支持 SQL 标准 '' 转义与可选反斜杠转义）
		if inSingleQuote {
			current.WriteRune(r)
			if r == '\'' && next == '\'' {
				i++
				current.WriteRune(next)
			} else if allowBackslashEscape && r == '\\' && i+1 < n {
				i++
				current.WriteRune(runes[i])
			} else if r == '\'' {
				inSingleQuote = false
			}
			continue
		}

		// 双引号字符串/标识符内部
		if inDoubleQuote {
			current.WriteRune(r)
			if r == '"' && next == '"' {
				i++
				current.WriteRune(next)
			} else if allowBackslashEscape && r == '\\' && i+1 < n {
				i++
				current.WriteRune(runes[i])
			} else if r == '"' {
				inDoubleQuote = false
			}
			continue
		}

		// 反引号标识符内部（支持 `` 转义）
		if inBacktick {
			current.WriteRune(r)
			if r == '`' && next == '`' {
				i++
				current.WriteRune(next)
			} else if r == '`' {
				inBacktick = false
			}
			continue
		}

		// 检测单行注释开始标志
		if r == '-' && next == '-' {
			inLineComment = true
			i++
			continue
		}
		if r == '#' {
			inLineComment = true
			continue
		}

		// 检测多行块级注释开始标志
		if r == '/' && next == '*' {
			inBlockComment = true
			i++
			continue
		}

		// 检测字符串或反引号起始
		if r == '\'' {
			inSingleQuote = true
			current.WriteRune(r)
			continue
		}
		if r == '"' {
			inDoubleQuote = true
			current.WriteRune(r)
			continue
		}
		if r == '`' {
			inBacktick = true
			current.WriteRune(r)
			continue
		}

		// 分号作为单句 SQL 终结分隔符
		if r == ';' {
			stmt := strings.TrimSpace(current.String())
			if stmt != "" {
				statements = append(statements, stmt)
			}
			current.Reset()
			continue
		}

		current.WriteRune(r)
	}

	// 处理末尾未以分号结尾的最后一条语句
	if stmt := strings.TrimSpace(current.String()); stmt != "" {
		statements = append(statements, stmt)
	}

	return statements
}

// handleExecSQLScript 运行多条 SQL 脚本（如本地 .sql 还原脚本），按语句逐条执行并返回成功/失败行数与失败摘要
func (t *Tool) handleExecSQLScript(ctx context.Context, connID, database, scriptText string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	if !isSQLiteType(c.dbType) && database != "" {
		_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", escapeIdent(database)))
	}

	statements := splitSQLStatementsDialect(scriptText, !isSQLiteType(c.dbType))
	if len(statements) == 0 {
		return nil, errors.New("未检测到有效的 SQL 语句")
	}

	start := time.Now()
	successCount := 0
	errorCount := 0
	var errorDetails []string

	for idx, stmt := range statements {
		_, err := c.db.ExecContext(ctx, stmt)
		if err != nil {
			errorCount++
			preview := stmt
			if len(preview) > 60 {
				preview = preview[:60] + "..."
			}
			errorDetails = append(errorDetails, fmt.Sprintf("第 %d 条语句执行失败 [%s]: %v", idx+1, preview, err))
		} else {
			successCount++
		}
	}
	c.invalidateAllMeta()

	return map[string]any{
		"ok":          errorCount == 0,
		"total":       len(statements),
		"success":     successCount,
		"failed":      errorCount,
		"errors":      errorDetails,
		"executionMs": time.Since(start).Milliseconds(),
	}, nil
}
