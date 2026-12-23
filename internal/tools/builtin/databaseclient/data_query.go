// Package databaseclient 数据查询与 SQL 控制台执行（数据分页/排序/过滤查询、结果集扫描）
package databaseclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

// execUseDatabase 在已固定的物理连接上切换到目标数据库（MySQL 的 USE 仅对当前会话连接生效，必须在连接池外固定连接执行）
func execUseDatabase(ctx context.Context, c *activeConnection, conn *sql.Conn, database string) error {
	if isSQLiteType(c.dbType) {
		return nil
	}
	target := strings.TrimSpace(database)
	if target == "" {
		target = strings.TrimSpace(c.options.Database)
	}
	if target == "" {
		return nil
	}
	if _, err := conn.ExecContext(ctx, fmt.Sprintf("USE `%s`;", escapeIdent(target))); err != nil {
		return fmt.Errorf("切换数据库 %s 失败: %w", target, err)
	}
	return nil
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

	// 固定一条物理连接执行 USE 与目标 SQL，避免连接池把 USE 与后续查询分配到不同连接
	conn, err := c.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取数据库连接失败: %w", err)
	}
	defer conn.Close()

	if err := execUseDatabase(ctx, c, conn, database); err != nil {
		return nil, err
	}

	start := time.Now()

	// 判断是否为查询类语句（兼容前导注释与 CTE WITH 语句）
	isQuery := isReadQuerySQL(sqlText)

	const maxSQLConsoleRows = 2000

	if isQuery {
		rows, err := conn.QueryContext(ctx, sqlText)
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
	execRes, err := conn.ExecContext(ctx, sqlText)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &QueryResult{
		Columns:     columns,
		ColumnTypes: typeNames,
		Rows:        resultRows,
		Truncated:   truncated,
		MaxRows:     maxRows,
	}, nil
}
