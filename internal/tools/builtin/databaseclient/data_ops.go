// Package databaseclient 数据网格操作（数据分页/排序/过滤查询、原地行增删改、SQL 控制台执行）
package databaseclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// handleGetTableData 获取指定数据表的高性能分页数据、字段类型、主键约束与总行数
func (t *Tool) handleGetTableData(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 500 {
		pageSize = 500
	}
	offset := (page - 1) * pageSize

	dbType := strings.ToLower(c.dbType)
	var tableName string
	if dbType == "sqlite" || dbType == "sqlite3" {
		tableName = fmt.Sprintf("`%s`", req.Table)
	} else {
		if req.Database != "" {
			tableName = fmt.Sprintf("`%s`.`%s`", req.Database, req.Table)
		} else {
			tableName = fmt.Sprintf("`%s`", req.Table)
		}
	}

	// 提前获取该表的主键列列表，供前端网格原地行修改与选择删除做精确定位
	var primaryKeys []string
	if dbType == "sqlite" || dbType == "sqlite3" {
		colRows, _ := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(`%s`);", req.Table))
		if colRows != nil {
			for colRows.Next() {
				var cid, notnull, pk int
				var name, dType string
				var dflt *string
				if err := colRows.Scan(&cid, &name, &dType, &notnull, &dflt, &pk); err == nil && pk > 0 {
					primaryKeys = append(primaryKeys, name)
				}
			}
			_ = colRows.Close()
		}
	} else {
		pkQuery := `
			SELECT COLUMN_NAME
			FROM information_schema.KEY_COLUMN_USAGE
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND CONSTRAINT_NAME = 'PRIMARY'
			ORDER BY ORDINAL_POSITION;
		`
		pkRows, _ := c.db.QueryContext(ctx, pkQuery, req.Database, req.Table)
		if pkRows != nil {
			for pkRows.Next() {
				var pkCol string
				if err := pkRows.Scan(&pkCol); err == nil {
					primaryKeys = append(primaryKeys, pkCol)
				}
			}
			_ = pkRows.Close()
		}
	}

	// 获取字段注释说明 (MySQL/PostgreSQL 等)
	columnComments := make(map[string]string)
	if dbType != "sqlite" && dbType != "sqlite3" {
		commentQuery := `
			SELECT COLUMN_NAME, IFNULL(COLUMN_COMMENT, '')
			FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?;
		`
		cRows, _ := c.db.QueryContext(ctx, commentQuery, req.Database, req.Table)
		if cRows != nil {
			for cRows.Next() {
				var colName, comment string
				if err := cRows.Scan(&colName, &comment); err == nil {
					trimmed := strings.TrimSpace(comment)
					if trimmed != "" {
						columnComments[colName] = trimmed
					}
				}
			}
			_ = cRows.Close()
		}
	}

	// 动态排序构建
	orderClause := ""
	if req.SortCol != "" {
		dir := "ASC"
		if strings.ToUpper(req.SortDir) == "DESC" {
			dir = "DESC"
		}
		orderClause = fmt.Sprintf("ORDER BY `%s` %s", req.SortCol, dir)
	}

	// 快速过滤或高级自定义 WHERE 条件构建
	whereClause := ""
	if strings.TrimSpace(req.Filter) != "" {
		f := strings.TrimSpace(req.Filter)
		if !strings.HasPrefix(strings.ToUpper(f), "WHERE") {
			whereClause = "WHERE " + f
		} else {
			whereClause = f
		}
	}

	// 统计符合条件的总行数
	var totalCount int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s %s;", tableName, whereClause)
	_ = c.db.QueryRowContext(ctx, countSQL).Scan(&totalCount)

	// 分页执行数据拉取
	dataSQL := fmt.Sprintf("SELECT * FROM %s %s %s LIMIT %d OFFSET %d;", tableName, whereClause, orderClause, pageSize, offset)

	start := time.Now()
	rows, err := c.db.QueryContext(ctx, dataSQL)
	if err != nil {
		return nil, fmt.Errorf("执行查询失败: %w", err)
	}
	defer rows.Close()

	res, err := scanRowsToResult(rows)
	if err != nil {
		return nil, err
	}
	res.TotalRows = totalCount
	res.ExecutionMs = time.Since(start).Milliseconds()
	res.IsQuery = true

	return map[string]any{
		"ok":             true,
		"columns":        res.Columns,
		"columnTypes":    res.ColumnTypes,
		"columnComments": columnComments,
		"primaryKeys":    primaryKeys,
		"rows":           res.Rows,
		"totalRows":      totalCount,
		"executionMs":    res.ExecutionMs,
		"result":         res,
		"page":           page,
		"pageSize":       pageSize,
		"database":       req.Database,
		"table":          req.Table,
	}, nil
}

// handleExecSQL 执行任意自定义单条或组合 SQL 语句（自动识别 Query 与 Exec）
func (t *Tool) handleExecSQL(ctx context.Context, connID, database, sqlText string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}

	sqlText = strings.TrimSpace(sqlText)
	if sqlText == "" {
		return nil, errors.New("SQL 语句不能为空")
	}

	if c.dbType == "mysql" && database != "" {
		_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", database))
	}

	start := time.Now()
	trimmedUpper := strings.ToUpper(sqlText)

	// 判断是否为查询类语句 (SELECT / SHOW / EXPLAIN / DESC / PRAGMA)
	isQuery := strings.HasPrefix(trimmedUpper, "SELECT") ||
		strings.HasPrefix(trimmedUpper, "SHOW") ||
		strings.HasPrefix(trimmedUpper, "EXPLAIN") ||
		strings.HasPrefix(trimmedUpper, "DESCRIBE") ||
		strings.HasPrefix(trimmedUpper, "DESC ") ||
		strings.HasPrefix(trimmedUpper, "PRAGMA")

	if isQuery {
		rows, err := c.db.QueryContext(ctx, sqlText)
		if err != nil {
			return &QueryResult{
				ExecutionMs: time.Since(start).Milliseconds(),
				IsQuery:     true,
				Error:       err.Error(),
			}, nil
		}
		defer rows.Close()

		res, err := scanRowsToResult(rows)
		if err != nil {
			return &QueryResult{
				ExecutionMs: time.Since(start).Milliseconds(),
				IsQuery:     true,
				Error:       err.Error(),
			}, nil
		}
		res.ExecutionMs = time.Since(start).Milliseconds()
		res.IsQuery = true
		res.TotalRows = int64(len(res.Rows))
		return res, nil
	}

	// 否则作为 DML / DDL 执行
	execRes, err := c.db.ExecContext(ctx, sqlText)
	if err != nil {
		return &QueryResult{
			ExecutionMs: time.Since(start).Milliseconds(),
			IsQuery:     false,
			Error:       err.Error(),
		}, nil
	}

	affected, _ := execRes.RowsAffected()
	lastID, _ := execRes.LastInsertId()
	return QueryResult{
		AffectedRows: affected,
		LastInsertID: lastID,
		ExecutionMs:  time.Since(start).Milliseconds(),
		IsQuery:      false,
	}, nil
}

// getTableColumnDataTypes 获取指定表各列的数据类型小写映射 (例如 "deleted" -> "bit")
func (t *Tool) getTableColumnDataTypes(ctx context.Context, c *activeConnection, database, table string) map[string]string {
	colTypes := make(map[string]string)
	if c == nil || c.db == nil {
		return colTypes
	}

	if c.dbType == "sqlite" {
		rows, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(`%s`);", table))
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

// handleUpdateRow 就地编辑单元格后根据主键条件执行单行 UPDATE 更新
func (t *Tool) handleUpdateRow(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}
	if len(req.RowData) == 0 || len(req.PKValues) == 0 {
		return nil, errors.New("缺少更新数据或主键定位信息")
	}

	var tableName string
	if c.dbType == "sqlite" {
		tableName = fmt.Sprintf("`%s`", req.Table)
	} else {
		tableName = fmt.Sprintf("`%s`.`%s`", req.Database, req.Table)
	}

	colTypes := t.getTableColumnDataTypes(ctx, c, req.Database, req.Table)

	// 构建 SET 字段及对应参数
	var setClauses []string
	var args []any
	for k, v := range req.RowData {
		setClauses = append(setClauses, fmt.Sprintf("`%s` = ?", k))
		args = append(args, normalizeColumnValue(v, colTypes[k]))
	}

	// 构建 WHERE 主键精确定位条件
	var whereClauses []string
	for k, v := range req.PKValues {
		whereClauses = append(whereClauses, fmt.Sprintf("`%s` = ?", k))
		args = append(args, normalizeColumnValue(v, colTypes[k]))
	}

	sqlText := fmt.Sprintf("UPDATE %s SET %s WHERE %s;", tableName, strings.Join(setClauses, ", "), strings.Join(whereClauses, " AND "))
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

	var tableName string
	if c.dbType == "sqlite" {
		tableName = fmt.Sprintf("`%s`", req.Table)
	} else {
		tableName = fmt.Sprintf("`%s`.`%s`", req.Database, req.Table)
	}

	colTypes := t.getTableColumnDataTypes(ctx, c, req.Database, req.Table)

	var cols []string
	var placeholders []string
	var args []any
	for k, v := range req.RowData {
		cols = append(cols, fmt.Sprintf("`%s`", k))
		placeholders = append(placeholders, "?")
		args = append(args, normalizeColumnValue(v, colTypes[k]))
	}

	sqlText := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s);", tableName, strings.Join(cols, ", "), strings.Join(placeholders, ", "))
	res, err := c.db.ExecContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("插入行失败: %w", err)
	}
	lastID, _ := res.LastInsertId()
	return map[string]any{"ok": true, "affectedRows": 1, "lastInsertId": lastID}, nil
}

// handleDeleteRows 依据传入的一组主键集合批量或单条删除数据行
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

	var tableName string
	if c.dbType == "sqlite" {
		tableName = fmt.Sprintf("`%s`", req.Table)
	} else {
		tableName = fmt.Sprintf("`%s`.`%s`", req.Database, req.Table)
	}

	colTypes := t.getTableColumnDataTypes(ctx, c, req.Database, req.Table)

	var totalAffected int64
	for _, pkMap := range targets {
		var whereClauses []string
		var args []any
		for k, v := range pkMap {
			whereClauses = append(whereClauses, fmt.Sprintf("`%s` = ?", k))
			args = append(args, normalizeColumnValue(v, colTypes[k]))
		}
		if len(whereClauses) == 0 {
			continue
		}
		sqlText := fmt.Sprintf("DELETE FROM %s WHERE %s LIMIT 1;", tableName, strings.Join(whereClauses, " AND "))
		if c.dbType == "sqlite" {
			sqlText = fmt.Sprintf("DELETE FROM %s WHERE %s;", tableName, strings.Join(whereClauses, " AND "))
		}
		res, err := c.db.ExecContext(ctx, sqlText, args...)
		if err != nil {
			return nil, fmt.Errorf("删除失败: %w", err)
		}
		aff, _ := res.RowsAffected()
		totalAffected += aff
	}

	return map[string]any{"ok": true, "affectedRows": totalAffected, "deletedCount": totalAffected}, nil
}

// scanRowsToResult 通用扫描辅助函数：将 database/sql 结果集流式扫描到内存 QueryResult 结构中
func scanRowsToResult(rows *sql.Rows) (*QueryResult, error) {
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	columns := make([]string, len(colTypes))
	typeNames := make([]string, len(colTypes))
	for i, ct := range colTypes {
		columns[i] = ct.Name()
		typeNames[i] = ct.DatabaseTypeName()
	}

	var resultRows []map[string]any
	for rows.Next() {
		values := make([]any, len(columns))
		valuePtrs := make([]any, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		rowMap := make(map[string]any, len(columns))
		for i, col := range columns {
			val := values[i]
			colType := ""
			if i < len(typeNames) {
				colType = strings.ToUpper(typeNames[i])
			}

			// 特殊处理 BIT 类型 (例如 MySQL BIT(1)~BIT(64))
			// MySQL 驱动默认将 BIT 扫描为 []byte，单字节 0x00 会被转为不可见的 ASCII NUL "\x00" 导致前端展示为空白或异常方块
			if colType == "BIT" || strings.HasPrefix(colType, "BIT") {
				if b, ok := val.([]byte); ok {
					if len(b) == 0 {
						rowMap[col] = int64(0)
					} else if len(b) == 1 {
						rowMap[col] = int64(b[0])
					} else {
						var num uint64
						for _, byteVal := range b {
							num = (num << 8) | uint64(byteVal)
						}
						rowMap[col] = int64(num)
					}
				} else if val == nil {
					rowMap[col] = nil
				} else {
					rowMap[col] = val
				}
				continue
			}

			// 如果是原始字节数组 []byte 则自动转为 UTF-8 可视化字符串
			if b, ok := val.([]byte); ok {
				rowMap[col] = string(b)
			} else {
				rowMap[col] = val
			}
		}
		resultRows = append(resultRows, rowMap)
	}

	return &QueryResult{
		Columns:     columns,
		ColumnTypes: typeNames,
		Rows:        resultRows,
	}, nil
}
