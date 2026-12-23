// Package databaseclient 数据网格原地增删改（行更新/插入、单事务批量提交、主键删除与值类型归一化）
package databaseclient

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// getTableColumnDataTypes 获取指定表各列的数据类型小写映射 (例如 "deleted" -> "bit")
func (t *Tool) getTableColumnDataTypes(ctx context.Context, c *activeConnection, database, table string) map[string]string {
	if c == nil || c.db == nil {
		return make(map[string]string)
	}
	if cached, ok := c.getCachedMeta(database, table); ok && cached.hasColTypes {
		cp := make(map[string]string, len(cached.colTypes))
		for k, v := range cached.colTypes {
			cp[k] = v
		}
		return cp
	}

	colTypes := make(map[string]string)
	if isSQLiteType(c.dbType) {
		rows, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(`%s`);", escapeIdent(table)))
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var cid, notnull, pk int
				var name, dType string
				var dflt *string
				if err := rows.Scan(&cid, &name, &dType, &notnull, &dflt, &pk); err == nil {
					colTypes[name] = strings.ToLower(strings.TrimSpace(dType))
				}
			}
		}
	} else {
		query := `SELECT COLUMN_NAME, DATA_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?;`
		rows, err := c.db.QueryContext(ctx, query, database, table)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var name, dType string
				if err := rows.Scan(&name, &dType); err == nil {
					colTypes[name] = strings.ToLower(strings.TrimSpace(dType))
				}
			}
		}
	}
	c.setColTypesCache(database, table, colTypes)
	return colTypes
}

// normalizeColumnValue 对特殊类型（如 BIT/BOOLEAN 等）字段的值进行入库前类型兼容转换，
// 避免 MySQL 参数化查询将 "0"/"1" 字符串当做 ASCII 字符（48/49）存入 BIT 列导致溢出或解析异常。
func normalizeColumnValue(val any, colType string) any {
	if val == nil {
		return nil
	}
	lowerType := strings.ToLower(colType)
	if strings.Contains(lowerType, "bit") {
		switch v := val.(type) {
		case bool:
			if v {
				return int64(1)
			}
			return int64(0)
		case float64:
			return int64(v)
		case int:
			return int64(v)
		case int64:
			return v
		case uint64:
			return int64(v)
		case string:
			s := strings.TrimSpace(strings.ToLower(v))
			if s == "1" || s == "true" || s == "b'1'" || s == "\x01" {
				return int64(1)
			}
			if s == "0" || s == "false" || s == "b'0'" || s == "\x00" {
				return int64(0)
			}
			if s == "" {
				return nil
			}
			if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				return n
			}
			if strings.HasPrefix(s, "b'") && strings.HasSuffix(s, "'") {
				bitStr := strings.TrimSuffix(strings.TrimPrefix(s, "b'"), "'")
				if n, err := strconv.ParseUint(bitStr, 2, 64); err == nil {
					return int64(n)
				}
			}
		}
	}
	return val
}

func resolveTableIdent(dbType, database, table string) string {
	safeTable := strings.ReplaceAll(table, "`", "``")
	if strings.EqualFold(dbType, "sqlite") || strings.EqualFold(dbType, "sqlite3") || database == "" {
		return fmt.Sprintf("`%s`", safeTable)
	}
	safeDB := strings.ReplaceAll(database, "`", "``")
	return fmt.Sprintf("`%s`.`%s`", safeDB, safeTable)
}

func sortedMapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func buildUpdateStatement(tableName string, rowData, pkValues map[string]any, colTypes map[string]string) (string, []any) {
	setKeys := sortedMapKeys(rowData)
	pkKeys := sortedMapKeys(pkValues)
	setClauses := make([]string, 0, len(setKeys))
	whereClauses := make([]string, 0, len(pkKeys))
	args := make([]any, 0, len(setKeys)+len(pkKeys))

	for _, k := range setKeys {
		setClauses = append(setClauses, fmt.Sprintf("`%s` = ?", strings.ReplaceAll(k, "`", "``")))
		args = append(args, normalizeColumnValue(rowData[k], colTypes[k]))
	}
	for _, k := range pkKeys {
		whereClauses = append(whereClauses, fmt.Sprintf("`%s` = ?", strings.ReplaceAll(k, "`", "``")))
		args = append(args, normalizeColumnValue(pkValues[k], colTypes[k]))
	}

	sqlText := fmt.Sprintf("UPDATE %s SET %s WHERE %s;", tableName, strings.Join(setClauses, ", "), strings.Join(whereClauses, " AND "))
	return sqlText, args
}

func buildInsertStatement(tableName string, rowData map[string]any, colTypes map[string]string) (string, []any) {
	keys := sortedMapKeys(rowData)
	cols := make([]string, 0, len(keys))
	placeholders := make([]string, 0, len(keys))
	args := make([]any, 0, len(keys))

	for _, k := range keys {
		cols = append(cols, fmt.Sprintf("`%s`", strings.ReplaceAll(k, "`", "``")))
		placeholders = append(placeholders, "?")
		args = append(args, normalizeColumnValue(rowData[k], colTypes[k]))
	}

	sqlText := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s);", tableName, strings.Join(cols, ", "), strings.Join(placeholders, ", "))
	return sqlText, args
}

// handleUpdateRow 就地编辑单元格后根据主键条件执行单行 UPDATE 更新
func (t *Tool) handleUpdateRow(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}
	if len(req.RowData) == 0 || len(req.PKValues) == 0 {
		return nil, errors.New("缺少更新数据或主键定位信息")
	}

	tableName := resolveTableIdent(c.dbType, req.Database, req.Table)
	colTypes := t.getTableColumnDataTypes(ctx, c, req.Database, req.Table)
	sqlText, args := buildUpdateStatement(tableName, req.RowData, req.PKValues, colTypes)

	res, err := c.db.ExecContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("更新数据失败: %w", err)
	}
	affected, _ := res.RowsAffected()
	return map[string]any{"ok": true, "affectedRows": affected}, nil
}

// handleInsertRow 插入一条全新的数据行 (INSERT INTO)
func (t *Tool) handleInsertRow(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}
	if len(req.RowData) == 0 {
		return nil, errors.New("插入数据不能为空")
	}

	tableName := resolveTableIdent(c.dbType, req.Database, req.Table)
	colTypes := t.getTableColumnDataTypes(ctx, c, req.Database, req.Table)
	sqlText, args := buildInsertStatement(tableName, req.RowData, colTypes)

	res, err := c.db.ExecContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("插入行失败: %w", err)
	}
	lastID, _ := res.LastInsertId()
	return map[string]any{"ok": true, "affectedRows": 1, "lastInsertId": lastID}, nil
}

// handleBatchCommit 在单个数据库事务中原子性批量提交全部修改行 (UPDATE) 与新增行 (INSERT)，任一失败即整批回滚
func (t *Tool) handleBatchCommit(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}
	if len(req.Updates) == 0 && len(req.Inserts) == 0 {
		return nil, errors.New("没有待提交的修改或新增数据")
	}

	tableName := resolveTableIdent(c.dbType, req.Database, req.Table)
	colTypes := t.getTableColumnDataTypes(ctx, c, req.Database, req.Table)

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("开启批量提交事务失败: %w", err)
	}

	rollbackWith := func(msg string, cause error) (any, error) {
		_ = tx.Rollback()
		return nil, fmt.Errorf("%s（事务已整体回滚）: %w", msg, cause)
	}

	var updatedCount int
	var insertedCount int
	var totalAffected int64

	for i, item := range req.Updates {
		if len(item.RowData) == 0 || len(item.PKValues) == 0 {
			_ = tx.Rollback()
			return nil, fmt.Errorf("第 %d 条更新缺少更新字段或主键定位信息（事务已整体回滚）", i+1)
		}
		sqlText, args := buildUpdateStatement(tableName, item.RowData, item.PKValues, colTypes)
		res, err := tx.ExecContext(ctx, sqlText, args...)
		if err != nil {
			return rollbackWith(fmt.Sprintf("第 %d 条更新失败", i+1), err)
		}
		aff, _ := res.RowsAffected()
		totalAffected += aff
		updatedCount++
	}

	for i, rowData := range req.Inserts {
		if len(rowData) == 0 {
			continue
		}
		sqlText, args := buildInsertStatement(tableName, rowData, colTypes)
		res, err := tx.ExecContext(ctx, sqlText, args...)
		if err != nil {
			return rollbackWith(fmt.Sprintf("第 %d 条新增行插入失败", i+1), err)
		}
		aff, _ := res.RowsAffected()
		totalAffected += aff
		insertedCount++
	}

	if err := tx.Commit(); err != nil {
		return rollbackWith("提交事务失败", err)
	}

	return map[string]any{
		"ok":            true,
		"updatedCount":  updatedCount,
		"insertedCount": insertedCount,
		"affectedRows":  totalAffected,
	}, nil
}

// handleDeleteRows 依据传入的一组主键集合批量或单条删除数据行（整批在同一事务中执行，任一失败整体回滚）
func (t *Tool) handleDeleteRows(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}

	targets := req.PKList
	if len(targets) == 0 && len(req.PKValues) > 0 {
		targets = []map[string]any{req.PKValues}
	}
	if len(targets) == 0 {
		return nil, errors.New("未指定要删除的行主键")
	}

	tableName := resolveTableIdent(c.dbType, req.Database, req.Table)
	colTypes := t.getTableColumnDataTypes(ctx, c, req.Database, req.Table)

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("开启删除事务失败: %w", err)
	}
	rollbackWith := func(msg string, cause error) (any, error) {
		_ = tx.Rollback()
		return nil, fmt.Errorf("%s（事务已整体回滚）: %w", msg, cause)
	}

	var totalAffected int64
	for _, pkMap := range targets {
		var whereClauses []string
		var args []any
		for _, k := range sortedMapKeys(pkMap) {
			whereClauses = append(whereClauses, fmt.Sprintf("`%s` = ?", escapeIdent(k)))
			args = append(args, normalizeColumnValue(pkMap[k], colTypes[k]))
		}
		if len(whereClauses) == 0 {
			continue
		}
		sqlText := fmt.Sprintf("DELETE FROM %s WHERE %s LIMIT 1;", tableName, strings.Join(whereClauses, " AND "))
		if isSQLiteType(c.dbType) {
			sqlText = fmt.Sprintf("DELETE FROM %s WHERE %s;", tableName, strings.Join(whereClauses, " AND "))
		}
		res, err := tx.ExecContext(ctx, sqlText, args...)
		if err != nil {
			return rollbackWith("删除失败", err)
		}
		aff, _ := res.RowsAffected()
		totalAffected += aff
	}

	if err := tx.Commit(); err != nil {
		return rollbackWith("提交删除事务失败", err)
	}

	return map[string]any{"ok": true, "affectedRows": totalAffected, "deletedCount": totalAffected}, nil
}
