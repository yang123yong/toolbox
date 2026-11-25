// Package databaseclient 数据库元数据查询（Database/Table/View/Column/Index/DDL 提取）
package databaseclient

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// handleListDatabases 列出当前连接下的所有数据库或 Schema 空间
func (t *Tool) handleListDatabases(ctx context.Context, connID string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}

	dbType := strings.ToLower(c.dbType)
	var databases []string

	if dbType == "sqlite" || dbType == "sqlite3" {
		// SQLite 单文件天然只有一个 main 命名空间
		databases = []string{"main"}
	} else {
		// MySQL: 通过 SHOW DATABASES; 获取所有用户库及系统库
		rows, err := c.db.QueryContext(ctx, "SHOW DATABASES;")
		if err != nil {
			return nil, fmt.Errorf("获取数据库列表失败: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err == nil {
				databases = append(databases, name)
			}
		}
	}

	return map[string]any{
		"databases": databases,
		"type":      c.dbType,
	}, nil
}

// handleListTables 列出指定数据库下的所有物理数据表与视图概要元信息
func (t *Tool) handleListTables(ctx context.Context, connID, database string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	// 刷新库下表清单时清理元数据缓存，保证后续表结构/数据操作读取最新定义
	c.invalidateAllMeta()

	dbType := strings.ToLower(c.dbType)
	var tables []TableMeta

	if dbType == "sqlite" || dbType == "sqlite3" {
		// SQLite: 通过 sqlite_master 获取表和视图清单，并一次性批量读取 sqlite_sequence 与 sqlite_stat1，彻底消除 N+1 SELECT COUNT(*) 扫表瓶颈
		query := `SELECT name, type FROM sqlite_master WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite_%' ORDER BY name;`
		rows, err := c.db.QueryContext(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("获取 SQLite 表失败: %w", err)
		}

		type rawTable struct {
			name    string
			tblType string
		}
		var rawList []rawTable
		for rows.Next() {
			var name, tblType string
			if err := rows.Scan(&name, &tblType); err == nil {
				rawList = append(rawList, rawTable{name: name, tblType: tblType})
			}
		}
		_ = rows.Close()

		seqMap := make(map[string]int64)
		if seqRows, seqErr := c.db.QueryContext(ctx, "SELECT name, seq FROM sqlite_sequence;"); seqErr == nil {
			for seqRows.Next() {
				var tblName string
				var seqVal int64
				if err := seqRows.Scan(&tblName, &seqVal); err == nil {
					seqMap[tblName] = seqVal
				}
			}
			_ = seqRows.Close()
		}

		statRowsMap := make(map[string]int64)
		if statRows, statErr := c.db.QueryContext(ctx, "SELECT tbl, stat FROM sqlite_stat1;"); statErr == nil {
			for statRows.Next() {
				var tblName, statStr string
				if err := statRows.Scan(&tblName, &statStr); err == nil {
					if fields := strings.Fields(statStr); len(fields) > 0 {
						var est int64
						_, _ = fmt.Sscanf(fields[0], "%d", &est)
						if est > statRowsMap[tblName] {
							statRowsMap[tblName] = est
						}
					}
				}
			}
			_ = statRows.Close()
		}

		for _, item := range rawList {
			tables = append(tables, TableMeta{
				Name:          item.name,
				Type:          item.tblType,
				Rows:          statRowsMap[item.name],
				Engine:        "SQLite",
				AutoIncrement: seqMap[item.name],
			})
		}
	} else {
		// MySQL: 优先使用 information_schema 获取详尽的表属性信息（引擎、行数估计、空间占用、时间、排序规则与注释）
		query := `
			SELECT 
				TABLE_NAME, 
				TABLE_TYPE, 
				IFNULL(ENGINE, ''), 
				IFNULL(TABLE_ROWS, 0), 
				IFNULL(DATA_LENGTH, 0), 
				IFNULL(INDEX_LENGTH, 0), 
				IFNULL(AUTO_INCREMENT, 0), 
				IFNULL(DATE_FORMAT(CREATE_TIME, '%Y-%m-%d %H:%i:%s'), ''), 
				IFNULL(DATE_FORMAT(UPDATE_TIME, '%Y-%m-%d %H:%i:%s'), ''), 
				IFNULL(TABLE_COLLATION, ''), 
				IFNULL(TABLE_COMMENT, '')
			FROM information_schema.TABLES
			WHERE TABLE_SCHEMA = ?
			ORDER BY TABLE_NAME;
		`
		rows, err := c.db.QueryContext(ctx, query, database)
		if err != nil {
			// 若权限不足或视图受限，优雅回退到 SHOW FULL TABLES
			return t.fallbackMySQLTables(ctx, c.db, database)
		}
		defer rows.Close()

		for rows.Next() {
			var name, tblType, engine, createTime, updateTime, collation, comment string
			var rowsCount, dataLen, indexLen, autoInc int64
			if err := rows.Scan(&name, &tblType, &engine, &rowsCount, &dataLen, &indexLen, &autoInc, &createTime, &updateTime, &collation, &comment); err == nil {
				tType := "table"
				if strings.Contains(strings.ToUpper(tblType), "VIEW") {
					tType = "view"
				}
				tables = append(tables, TableMeta{
					Name:          name,
					Type:          tType,
					Rows:          rowsCount,
					DataLength:    dataLen,
					IndexLength:   indexLen,
					Size:          dataLen + indexLen,
					Engine:        engine,
					AutoIncrement: autoInc,
					CreateTime:    createTime,
					UpdateTime:    updateTime,
					Collation:     collation,
					Comment:       comment,
				})
			}
		}
	}

	return map[string]any{
		"tables":   tables,
		"database": database,
	}, nil
}

// fallbackMySQLTables 兜底方法：当无法访问 information_schema 时使用 SHOW FULL TABLES 获取基础表名和类型
func (t *Tool) fallbackMySQLTables(ctx context.Context, db *sql.DB, database string) (any, error) {
	query := fmt.Sprintf("SHOW FULL TABLES FROM `%s`;", database)
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return map[string]any{"tables": []TableMeta{}, "database": database, "error": err.Error()}, nil
	}
	defer rows.Close()

	var tables []TableMeta
	for rows.Next() {
		var name, tblType string
		if err := rows.Scan(&name, &tblType); err == nil {
			tType := "table"
			if strings.Contains(strings.ToUpper(tblType), "VIEW") {
				tType = "view"
			}
			tables = append(tables, TableMeta{
				Name: name,
				Type: tType,
			})
		}
	}
	return map[string]any{"tables": tables, "database": database}, nil
}

// handleGetTableSchema 获取指定单表的完整结构定义（列类型、主键、索引、自增与 DDL）
func (t *Tool) handleGetTableSchema(ctx context.Context, connID, database, table string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}

	dbType := strings.ToLower(c.dbType)
	var schema TableSchema
	schema.Table = table

	if dbType == "sqlite" || dbType == "sqlite3" {
		// SQLite 获取列定义
		colRows, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(`%s`);", table))
		if err == nil {
			defer colRows.Close()
			for colRows.Next() {
				var cid int
				var name, dType string
				var notnull, pk int
				var dfltValue *string
				if err := colRows.Scan(&cid, &name, &dType, &notnull, &dfltValue, &pk); err == nil {
					def := ""
					if dfltValue != nil {
						def = *dfltValue
					}
					isPK := pk > 0
					if isPK {
						schema.PrimaryKeys = append(schema.PrimaryKeys, name)
					}
					schema.Columns = append(schema.Columns, ColumnInfo{
						Name:         name,
						Type:         dType,
						IsNullable:   notnull == 0,
						IsPrimaryKey: isPK,
						DefaultVal:   def,
					})
				}
			}
		}

		// SQLite 获取建表 DDL 语句
		_ = c.db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&schema.DDL)

		// SQLite 获取所有索引
		idxRows, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA index_list(`%s`);", table))
		if err == nil {
			type rawIdx struct {
				name   string
				unique bool
			}
			var rawIndexes []rawIdx
			for idxRows.Next() {
				var seq int
				var idxName string
				var unique int
				var origin, partial string
				if err := idxRows.Scan(&seq, &idxName, &unique, &origin, &partial); err == nil {
					rawIndexes = append(rawIndexes, rawIdx{name: idxName, unique: unique == 1})
				}
			}
			_ = idxRows.Close()

			for _, ri := range rawIndexes {
				idx := IndexInfo{
					Name:     ri.name,
					IsUnique: ri.unique,
				}
				if colR, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA index_info(`%s`);", ri.name)); err == nil {
					for colR.Next() {
						var seqno, cid int
						var colName string
						if err := colR.Scan(&seqno, &cid, &colName); err == nil {
							idx.Columns = append(idx.Columns, colName)
						}
					}
					_ = colR.Close()
				}
				schema.Indexes = append(schema.Indexes, idx)
			}
		}
	} else {
		// MySQL: 切换目标上下文库
		if database != "" {
			_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", database))
		}

		// 列信息 (使用 IFNULL 防范 NULL 导致的 Scan 异常)
		colQuery := `
			SELECT COLUMN_NAME, COLUMN_TYPE, IS_NULLABLE, COLUMN_KEY, IFNULL(COLUMN_DEFAULT, ''), IFNULL(EXTRA, ''), IFNULL(COLUMN_COMMENT, '')
			FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
			ORDER BY ORDINAL_POSITION;
		`
		colRows, err := c.db.QueryContext(ctx, colQuery, database, table)
		if err == nil {
			defer colRows.Close()
			for colRows.Next() {
				var colName, colType, isNull, colKey, defVal, extra, comment string
				if err := colRows.Scan(&colName, &colType, &isNull, &colKey, &defVal, &extra, &comment); err == nil {
					isPK := strings.ToUpper(colKey) == "PRI"
					if isPK {
						schema.PrimaryKeys = append(schema.PrimaryKeys, colName)
					}
					schema.Columns = append(schema.Columns, ColumnInfo{
						Name:         colName,
						Type:         colType,
						IsNullable:   strings.ToUpper(isNull) == "YES",
						IsPrimaryKey: isPK,
						IsAutoInc:    strings.Contains(strings.ToLower(extra), "auto_increment"),
						DefaultVal:   defVal,
						Comment:      comment,
					})
				}
			}
		}

		// DDL (通过 SHOW CREATE TABLE 精准提取服务端完整建表语句)
		var tblName string
		_ = c.db.QueryRowContext(ctx, fmt.Sprintf("SHOW CREATE TABLE `%s`.`%s`;", database, table)).Scan(&tblName, &schema.DDL)

		// 索引: 优先使用标准的 SHOW INDEX FROM，实时精准且不受元数据权限和缓存限制
		showIdxQuery := fmt.Sprintf("SHOW INDEX FROM `%s`.`%s`;", database, table)
		idxRows, err := c.db.QueryContext(ctx, showIdxQuery)
		if err == nil {
			defer idxRows.Close()
			indexMap := make(map[string]*IndexInfo)
			indexOrder := make([]string, 0)
			cols, colErr := idxRows.Columns()
			if colErr == nil {
				for idxRows.Next() {
					dest := make([]any, len(cols))
					valPointers := make([]any, len(cols))
					for i := range dest {
						valPointers[i] = &dest[i]
					}
					if err := idxRows.Scan(valPointers...); err == nil {
						var keyName, colName string
						var isUnique bool
						for i, colNameUpper := range cols {
							valStr := ""
							if dest[i] != nil {
								if b, ok := dest[i].([]byte); ok {
									valStr = string(b)
								} else {
									valStr = fmt.Sprintf("%v", dest[i])
								}
							}
							switch strings.ToUpper(colNameUpper) {
							case "KEY_NAME":
								keyName = valStr
							case "NON_UNIQUE":
								isUnique = (valStr == "0")
							case "COLUMN_NAME":
								colName = valStr
							}
						}
						if keyName != "" {
							if _, exists := indexMap[keyName]; !exists {
								indexMap[keyName] = &IndexInfo{
									Name:      keyName,
									IsUnique:  isUnique,
									IsPrimary: keyName == "PRIMARY",
								}
								indexOrder = append(indexOrder, keyName)
							}
							indexMap[keyName].Columns = append(indexMap[keyName].Columns, colName)
						}
					}
				}
				for _, name := range indexOrder {
					if idx, ok := indexMap[name]; ok {
						schema.Indexes = append(schema.Indexes, *idx)
					}
				}
			}
		}

		// 若 SHOW INDEX 未查到任何结果，使用 information_schema.STATISTICS 进行兜底提取
		if len(schema.Indexes) == 0 {
			statQuery := `
				SELECT INDEX_NAME, NON_UNIQUE, COLUMN_NAME
				FROM information_schema.STATISTICS
				WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
				ORDER BY INDEX_NAME, SEQ_IN_INDEX;
			`
			statRows, err := c.db.QueryContext(ctx, statQuery, database, table)
			if err == nil {
				defer statRows.Close()
				indexMap := make(map[string]*IndexInfo)
				for statRows.Next() {
					var keyName, colName string
					var nonUnique int
					if err := statRows.Scan(&keyName, &nonUnique, &colName); err == nil {
						if _, exists := indexMap[keyName]; !exists {
							indexMap[keyName] = &IndexInfo{
								Name:      keyName,
								IsUnique:  nonUnique == 0,
								IsPrimary: keyName == "PRIMARY",
							}
						}
						indexMap[keyName].Columns = append(indexMap[keyName].Columns, colName)
					}
				}
				for _, idx := range indexMap {
					schema.Indexes = append(schema.Indexes, *idx)
				}
			}
		}

		// 表扩展属性 (存储引擎、排序规则与字符集、表注释说明)
		var engine, collation, tblComment sql.NullString
		_ = c.db.QueryRowContext(ctx, `
			SELECT ENGINE, TABLE_COLLATION, TABLE_COMMENT
			FROM information_schema.TABLES
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
			LIMIT 1;
		`, database, table).Scan(&engine, &collation, &tblComment)
		if engine.Valid {
			schema.Engine = engine.String
		}
		if collation.Valid {
			schema.Collation = collation.String
			// 字符集通常为 collation 的前缀，如 utf8mb4_general_ci -> utf8mb4
			if parts := strings.Split(collation.String, "_"); len(parts) > 0 {
				schema.Charset = parts[0]
			}
		}
		if tblComment.Valid {
			schema.Comment = tblComment.String
		}
	}

	return schema, nil
}
