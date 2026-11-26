// Package databaseclient 数据网格操作（数据分页/排序/过滤查询、原地行增删改、SQL 控制台执行）
package databaseclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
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
	tableName := resolveTableIdent(c.dbType, req.Database, req.Table)

	// 提前获取该表的主键列与字段注释（优先命中连接级元数据缓存，避免翻页/排序重复查 information_schema）
	var primaryKeys []string
	var columnComments map[string]string
	if cached, ok := c.getCachedMeta(req.Database, req.Table); ok && cached.hasGridMeta {
		primaryKeys = append([]string(nil), cached.primaryKeys...)
		columnComments = make(map[string]string, len(cached.columnComments))
		for k, v := range cached.columnComments {
			columnComments[k] = v
		}
	} else {
		columnComments = make(map[string]string)
		if dbType == "sqlite" || dbType == "sqlite3" {
			colRows, _ := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(`%s`);", escapeIdent(req.Table)))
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
		c.setGridMetaCache(req.Database, req.Table, primaryKeys, columnComments)
	}

	// 动态排序构建（反引号转义加固）
	orderClause := ""
	if req.SortCol != "" {
		dir := "ASC"
		if strings.ToUpper(req.SortDir) == "DESC" {
			dir = "DESC"
		}
		orderClause = fmt.Sprintf("ORDER BY `%s` %s", strings.ReplaceAll(req.SortCol, "`", "``"), dir)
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

	// 优先分页拉取数据；若首页数据不足一页，则可直接得出总行数，免去额外 COUNT(*) 扫表开销
	dataSQL := fmt.Sprintf("SELECT * FROM %s %s %s LIMIT %d OFFSET %d;", tableName, whereClause, orderClause, pageSize, offset)

	start := time.Now()
	rows, err := c.db.QueryContext(ctx, dataSQL)
	if err != nil {
		return nil, fmt.Errorf("执行查询失败: %w", err)
	}
	res, scanErr := scanRowsToResult(rows)
	_ = rows.Close()
	if scanErr != nil {
		return nil, scanErr
	}

	var totalCount int64
	var totalEstimated bool
	if offset == 0 && len(res.Rows) < pageSize {
		totalCount = int64(len(res.Rows))
	} else if whereClause == "" && dbType != "sqlite" && dbType != "sqlite3" {
		// MySQL 大表优化：先瞬时读取 information_schema.TABLES 估算行数；>= 10 万行直接采用估算值，避免阻塞 COUNT(*) 扫全表
		var estRows int64
		_ = c.db.QueryRowContext(ctx, `
			SELECT IFNULL(TABLE_ROWS, 0)
			FROM information_schema.TABLES
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
			LIMIT 1;
		`, req.Database, req.Table).Scan(&estRows)

		const exactCountThreshold = 100000
		if estRows >= exactCountThreshold {
			totalCount = estRows
			totalEstimated = true
		} else {
			countCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s;", tableName)
			if err := c.db.QueryRowContext(countCtx, countSQL).Scan(&totalCount); err != nil {
				totalCount = estRows
				if totalCount < int64(offset+len(res.Rows)) {
					totalCount = int64(offset + len(res.Rows))
				}
				totalEstimated = true
			}
			cancel()
		}
	} else {
		countCtx, cancel := context.WithTimeout(ctx, 2000*time.Millisecond)
		countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s %s;", tableName, whereClause)
		if err := c.db.QueryRowContext(countCtx, countSQL).Scan(&totalCount); err != nil {
			totalCount = int64(offset + len(res.Rows))
			totalEstimated = true
		}
		cancel()
	}
	res.TotalRows = totalCount
	res.TotalRowsEstimated = totalEstimated
	res.ExecutionMs = time.Since(start).Milliseconds()
	res.IsQuery = true

	// 仅通过 result 返回数据集，消除 rows/columns 的双倍 JSON 序列化与 IPC 冗余传输
	return map[string]any{
		"ok":             true,
		"columnComments": columnComments,
		"primaryKeys":    primaryKeys,
		"result":         res,
		"page":           page,
		"pageSize":       pageSize,
		"database":       req.Database,
		"table":          req.Table,
	}, nil
}

func stripLeadingSQLComments(sqlText string) string {
	s := strings.TrimSpace(sqlText)
	for s != "" {
		if strings.HasPrefix(s, "--") || strings.HasPrefix(s, "#") {
			if nl := strings.IndexByte(s, '\n'); nl >= 0 {
				s = strings.TrimSpace(s[nl+1:])
				continue
			}
			return ""
		}
		if strings.HasPrefix(s, "/*") {
			if end := strings.Index(s[2:], "*/"); end >= 0 {
				s = strings.TrimSpace(s[end+4:])
				continue
			}
			return ""
		}
		break
	}
	return s
}

func hasLeadingKeyword(upperSQL, kw string) bool {
	if !strings.HasPrefix(upperSQL, kw) {
		return false
	}
	if len(upperSQL) == len(kw) {
		return true
	}
	next := upperSQL[len(kw)]
	return next == ' ' || next == '\t' || next == '\r' || next == '\n' || next == '(' || next == ';'
}

func isReadQuerySQL(sqlText string) bool {
	clean := strings.ToUpper(stripLeadingSQLComments(sqlText))
	if clean == "" {
		return false
	}
	if strings.HasPrefix(clean, "(") {
		return true
	}
	for _, kw := range []string{"SELECT", "WITH", "SHOW", "EXPLAIN", "DESCRIBE", "DESC", "PRAGMA", "VALUES"} {
		if hasLeadingKeyword(clean, kw) {
			return true
		}
	}
	return false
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

	if !isSQLiteType(c.dbType) && database != "" {
		_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", escapeIdent(database)))
	}

	start := time.Now()

	// 判断是否为查询类语句（兼容前导注释与 CTE WITH 语句）
	isQuery := isReadQuerySQL(sqlText)

	const maxSQLConsoleRows = 2000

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

		res, err := scanRowsToResultLimited(rows, maxSQLConsoleRows)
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

	// 否则作为 DML / DDL 执行，清理元数据缓存防 DDL 后脏读
	execRes, err := c.db.ExecContext(ctx, sqlText)
	if err != nil {
		return &QueryResult{
			ExecutionMs: time.Since(start).Milliseconds(),
			IsQuery:     false,
			Error:       err.Error(),
		}, nil
	}
	c.invalidateAllMeta()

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
	return scanRowsToResultLimited(rows, 0)
}

// scanRowsToResultLimited 扫描结果集并支持安全行数上限截断（maxRows <= 0 表示不限制）
func scanRowsToResultLimited(rows *sql.Rows, maxRows int) (*QueryResult, error) {
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	colCount := len(colTypes)
	columns := make([]string, colCount)
	typeNames := make([]string, colCount)
	isBitCol := make([]bool, colCount)
	for i, ct := range colTypes {
		columns[i] = ct.Name()
		dbTypeName := ct.DatabaseTypeName()
		typeNames[i] = dbTypeName
		upperType := strings.ToUpper(dbTypeName)
		isBitCol[i] = upperType == "BIT" || strings.HasPrefix(upperType, "BIT")
	}

	values := make([]any, colCount)
	valuePtrs := make([]any, colCount)
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	var resultRows []map[string]any
	truncated := false
	for rows.Next() {
		if maxRows > 0 && len(resultRows) >= maxRows {
			truncated = true
			break
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		rowMap := make(map[string]any, colCount)
		for i, col := range columns {
			val := values[i]

			// 特殊处理 BIT 类型 (例如 MySQL BIT(1)~BIT(64))
			// MySQL 驱动默认将 BIT 扫描为 []byte，单字节 0x00 会被转为不可见的 ASCII NUL "\x00" 导致前端展示为空白或异常方块
			if isBitCol[i] {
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
		Truncated:   truncated,
		MaxRows:     maxRows,
	}, nil
}
