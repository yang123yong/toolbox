// Package databaseclient 表结构与数据库 DDL 操作（重命名、复制表、清空表、删除表、新建/删除库）
package databaseclient

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func isSafeIdentifierToken(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
			return false
		}
	}
	return true
}

// handleRenameTable 重命名现有数据表 (ALTER TABLE ... RENAME TO 或 RENAME TABLE)
func (t *Tool) handleRenameTable(ctx context.Context, connID, database, oldTable, newTable string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	oldTable = strings.TrimSpace(oldTable)
	newTable = strings.TrimSpace(newTable)
	if oldTable == "" || newTable == "" {
		return nil, errors.New("原表名与新表名均不能为空")
	}

	var sqlText string
	if isSQLiteType(c.dbType) {
		sqlText = fmt.Sprintf("ALTER TABLE `%s` RENAME TO `%s`;", escapeIdent(oldTable), escapeIdent(newTable))
	} else {
		if database != "" {
			sqlText = fmt.Sprintf("RENAME TABLE `%s`.`%s` TO `%s`.`%s`;", escapeIdent(database), escapeIdent(oldTable), escapeIdent(database), escapeIdent(newTable))
		} else {
			sqlText = fmt.Sprintf("RENAME TABLE `%s` TO `%s`;", escapeIdent(oldTable), escapeIdent(newTable))
		}
	}

	if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
		return nil, fmt.Errorf("重命名表失败: %w", err)
	}
	c.invalidateTableMeta(database, oldTable)
	c.invalidateTableMeta(database, newTable)
	return map[string]any{"ok": true, "message": fmt.Sprintf("表已成功重命名为 %s", newTable)}, nil
}

// handleCopyTable 复制数据表（支持仅复制表结构，或复制表结构并完整同步数据）
func (t *Tool) handleCopyTable(ctx context.Context, connID, database, sourceTable, targetTable string, withData bool) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	sourceTable = strings.TrimSpace(sourceTable)
	targetTable = strings.TrimSpace(targetTable)
	if sourceTable == "" || targetTable == "" {
		return nil, errors.New("源表名与目标表名均不能为空")
	}

	if isSQLiteType(c.dbType) {
		var ddl string
		err := c.db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='table' AND name=?;", sourceTable).Scan(&ddl)
		if err != nil {
			return nil, fmt.Errorf("读取源表建表语句失败: %w", err)
		}
		quotedTarget := fmt.Sprintf("`%s`", escapeIdent(targetTable))
		doubleQuotedTarget := fmt.Sprintf("\"%s\"", strings.ReplaceAll(targetTable, "\"", "\"\""))
		newDDL := ddl
		for _, cand := range []struct{ old, new string }{
			{fmt.Sprintf("`%s`", escapeIdent(sourceTable)), quotedTarget},
			{fmt.Sprintf("\"%s\"", strings.ReplaceAll(sourceTable, "\"", "\"\"")), doubleQuotedTarget},
			{fmt.Sprintf("[%s]", sourceTable), fmt.Sprintf("[%s]", targetTable)},
		} {
			if strings.Contains(ddl, cand.old) {
				newDDL = strings.Replace(ddl, cand.old, cand.new, 1)
				break
			}
		}
		if newDDL == ddl {
			newDDL = strings.Replace(ddl, sourceTable, escapeIdent(targetTable), 1)
		}
		if newDDL == ddl {
			return nil, fmt.Errorf("无法从源表 DDL 中定位表名 %s，创建副本表失败", sourceTable)
		}
		if _, err := c.db.ExecContext(ctx, newDDL); err != nil {
			return nil, fmt.Errorf("创建副本表失败: %w", err)
		}
		if withData {
			copySQL := fmt.Sprintf("INSERT INTO `%s` SELECT * FROM `%s`;", escapeIdent(targetTable), escapeIdent(sourceTable))
			if _, err := c.db.ExecContext(ctx, copySQL); err != nil {
				// 数据复制失败时清理已创建的空副本表，避免遗留半成品
				_, _ = c.db.ExecContext(ctx, fmt.Sprintf("DROP TABLE IF EXISTS `%s`;", escapeIdent(targetTable)))
				return nil, fmt.Errorf("复制表数据失败: %w", err)
			}
		}
	} else {
		var createSQL, insertSQL string
		if database != "" {
			safeDB := escapeIdent(database)
			createSQL = fmt.Sprintf("CREATE TABLE `%s`.`%s` LIKE `%s`.`%s`;", safeDB, escapeIdent(targetTable), safeDB, escapeIdent(sourceTable))
			insertSQL = fmt.Sprintf("INSERT INTO `%s`.`%s` SELECT * FROM `%s`.`%s`;", safeDB, escapeIdent(targetTable), safeDB, escapeIdent(sourceTable))
		} else {
			createSQL = fmt.Sprintf("CREATE TABLE `%s` LIKE `%s`;", escapeIdent(targetTable), escapeIdent(sourceTable))
			insertSQL = fmt.Sprintf("INSERT INTO `%s` SELECT * FROM `%s`;", escapeIdent(targetTable), escapeIdent(sourceTable))
		}

		if _, err := c.db.ExecContext(ctx, createSQL); err != nil {
			return nil, fmt.Errorf("复制表结构失败: %w", err)
		}
		if withData {
			if _, err := c.db.ExecContext(ctx, insertSQL); err != nil {
				return nil, fmt.Errorf("复制表数据失败: %w", err)
			}
		}
	}

	return map[string]any{"ok": true, "message": fmt.Sprintf("成功创建副本表 %s", targetTable)}, nil
}

// handleTruncateTable 清空数据表中的所有数据并重置自增序列号 (TRUNCATE TABLE)
func (t *Tool) handleTruncateTable(ctx context.Context, connID, database, table string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	table = strings.TrimSpace(table)
	if table == "" {
		return nil, errors.New("表名不能为空")
	}

	if isSQLiteType(c.dbType) {
		_, err := c.db.ExecContext(ctx, fmt.Sprintf("DELETE FROM `%s`;", escapeIdent(table)))
		if err != nil {
			return nil, fmt.Errorf("清空表失败: %w", err)
		}
		_, _ = c.db.ExecContext(ctx, "DELETE FROM sqlite_sequence WHERE name = ?;", table)
	} else {
		var sqlText string
		if database != "" {
			sqlText = fmt.Sprintf("TRUNCATE TABLE `%s`.`%s`;", escapeIdent(database), escapeIdent(table))
		} else {
			sqlText = fmt.Sprintf("TRUNCATE TABLE `%s`;", escapeIdent(table))
		}
		if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
			return nil, fmt.Errorf("清空表失败: %w", err)
		}
	}

	return map[string]any{"ok": true, "message": fmt.Sprintf("表 %s 数据已清空", table)}, nil
}

// handleDropTable 彻底删除数据表 (DROP TABLE IF EXISTS)
func (t *Tool) handleDropTable(ctx context.Context, connID, database, table string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	table = strings.TrimSpace(table)
	if table == "" {
		return nil, errors.New("表名不能为空")
	}

	var sqlText string
	if isSQLiteType(c.dbType) {
		sqlText = fmt.Sprintf("DROP TABLE IF EXISTS `%s`;", escapeIdent(table))
	} else {
		if database != "" {
			sqlText = fmt.Sprintf("DROP TABLE IF EXISTS `%s`.`%s`;", escapeIdent(database), escapeIdent(table))
		} else {
			sqlText = fmt.Sprintf("DROP TABLE IF EXISTS `%s`;", escapeIdent(table))
		}
	}

	if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
		return nil, fmt.Errorf("删除表失败: %w", err)
	}
	c.invalidateTableMeta(database, table)
	return map[string]any{"ok": true, "message": fmt.Sprintf("表 %s 已成功删除", table)}, nil
}

// handleCreateDatabase 创建新的数据库并指定字符集与排序规则 (仅限 MySQL)
func (t *Tool) handleCreateDatabase(ctx context.Context, connID, database, charset, collation string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	if isSQLiteType(c.dbType) {
		return nil, errors.New("SQLite 数据库为单文件存储，不支持创建独立数据库")
	}
	database = strings.TrimSpace(database)
	if database == "" {
		return nil, errors.New("数据库名称不能为空")
	}
	charset = strings.TrimSpace(charset)
	if charset == "" {
		charset = "utf8mb4"
	}
	collation = strings.TrimSpace(collation)
	if collation == "" {
		collation = "utf8mb4_general_ci"
	}
	if !isSafeIdentifierToken(charset) || !isSafeIdentifierToken(collation) {
		return nil, errors.New("字符集或排序规则格式非法")
	}

	sqlText := fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET %s COLLATE %s;", escapeIdent(database), charset, collation)
	if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
		return nil, fmt.Errorf("创建数据库失败: %w", err)
	}
	return map[string]any{"ok": true, "database": database, "message": fmt.Sprintf("数据库 %s 创建成功", database)}, nil
}

// handleDropDatabase 彻底删除整个数据库 (仅限 MySQL，内置系统保护库防误删)
func (t *Tool) handleDropDatabase(ctx context.Context, connID, database string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	if isSQLiteType(c.dbType) {
		return nil, errors.New("SQLite 数据库不支持删除数据库操作")
	}
	database = strings.TrimSpace(database)
	if database == "" {
		return nil, errors.New("数据库名称不能为空")
	}
	lowerDb := strings.ToLower(database)
	if lowerDb == "information_schema" || lowerDb == "mysql" || lowerDb == "performance_schema" || lowerDb == "sys" {
		return nil, fmt.Errorf("禁止删除系统内置保护数据库: %s", database)
	}

	sqlText := fmt.Sprintf("DROP DATABASE `%s`;", escapeIdent(database))
	if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
		return nil, fmt.Errorf("删除数据库失败: %w", err)
	}
	c.invalidateAllMeta()
	return map[string]any{"ok": true, "database": database, "message": fmt.Sprintf("数据库 %s 已被彻底删除", database)}, nil
}
