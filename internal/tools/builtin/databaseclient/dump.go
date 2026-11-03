// Package databaseclient SQL 转储与备份导出引擎（支持库级与单/多表个性化配置导出、DDL 与批量 INSERT 生成）
package databaseclient

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// handleDumpTableSQL 导出指定单表的 SQL 脚本（结构、数据或兼顾，保留旧接口兼容性）
func (t *Tool) handleDumpTableSQL(ctx context.Context, connID, database, table, dumpType string) (any, error) {
	return t.handleDumpSQL(ctx, RequestPayload{
		ConnID:   connID,
		Database: database,
		Table:    table,
		DumpType: dumpType,
	})
}

// handleDumpSQL 导出数据库或指定表的 SQL 转储脚本
// 支持：
// 1. 多表勾选与批量导出；
// 2. 针对每张表个性化定制其导出模式（仅结构、仅数据、结构+数据）；
// 3. 可选是否包含 DROP TABLE IF EXISTS 语句；
// 4. 可选是否包含 CREATE DATABASE IF NOT EXISTS 与 USE 库语句；
// 5. 自动分批（Batch Size 100）生成高效合规的批量 INSERT INTO 语句。
func (t *Tool) handleDumpSQL(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}

	database := strings.TrimSpace(req.Database)
	if c.dbType == "mysql" && database != "" {
		_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", database))
	}

	// 全局默认 dumpType 模式分析
	globalDumpType := strings.ToLower(strings.TrimSpace(req.DumpType))
	if globalDumpType == "" || globalDumpType == "all" {
		globalDumpType = "both"
	}
	globalIncludeStructure := (globalDumpType == "both" || globalDumpType == "structure" || globalDumpType == "schema")
	globalIncludeData := (globalDumpType == "both" || globalDumpType == "data")

	includeDrop := true
	if req.DropTable != nil {
		includeDrop = *req.DropTable
	}

	// resolvedTableDump 单表最终解析出的转储计划
	type resolvedTableDump struct {
		name             string
		dumpType         string
		includeStructure bool
		includeData      bool
	}

	var targetTables []resolvedTableDump

	// 1. 优先从针对各表的独立个性化配置 TableConfigs 中提取
	if len(req.TableConfigs) > 0 {
		for _, cfg := range req.TableConfigs {
			tbl := strings.TrimSpace(cfg.Table)
			if tbl == "" {
				continue
			}
			tDumpType := strings.ToLower(strings.TrimSpace(cfg.DumpType))
			if tDumpType == "" {
				tDumpType = globalDumpType
			}
			incStruct := (tDumpType == "both" || tDumpType == "structure" || tDumpType == "schema")
			incData := (tDumpType == "both" || tDumpType == "data")
			if !incStruct && !incData {
				incStruct = true
				incData = true
				tDumpType = "both"
			}
			targetTables = append(targetTables, resolvedTableDump{
				name:             tbl,
				dumpType:         tDumpType,
				includeStructure: incStruct,
				includeData:      incData,
			})
		}
	} else if len(req.Tables) > 0 {
		// 2. 其次从批量表名数组 Tables 中提取
		for _, tbl := range req.Tables {
			tbl = strings.TrimSpace(tbl)
			if tbl != "" {
				targetTables = append(targetTables, resolvedTableDump{
					name:             tbl,
					dumpType:         globalDumpType,
					includeStructure: globalIncludeStructure,
					includeData:      globalIncludeData,
				})
			}
		}
	} else if strings.TrimSpace(req.Table) != "" {
		// 3. 再次从单表字段 Table 中提取
		tbl := strings.TrimSpace(req.Table)
		targetTables = []resolvedTableDump{
			{
				name:             tbl,
				dumpType:         globalDumpType,
				includeStructure: globalIncludeStructure,
				includeData:      globalIncludeData,
			},
		}
	} else {
		// 4. 若未指定任何表，则默认导出该库下的所有非系统物理表
		if c.dbType == "sqlite" {
			rows, err := c.db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name;")
			if err != nil {
				return nil, fmt.Errorf("读取 SQLite 数据表失败: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				var name string
				if err := rows.Scan(&name); err == nil && name != "" {
					targetTables = append(targetTables, resolvedTableDump{
						name:             name,
						dumpType:         globalDumpType,
						includeStructure: globalIncludeStructure,
						includeData:      globalIncludeData,
					})
				}
			}
		} else {
			rows, err := c.db.QueryContext(ctx, "SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_TYPE = 'BASE TABLE' ORDER BY TABLE_NAME;", database)
			if err != nil {
				// 回退使用 SHOW TABLES
				qFallback := fmt.Sprintf("SHOW TABLES FROM `%s`;", database)
				fbRows, fbErr := c.db.QueryContext(ctx, qFallback)
				if fbErr != nil {
					return nil, fmt.Errorf("读取 MySQL 数据表失败: %w", fbErr)
				}
				defer fbRows.Close()
				for fbRows.Next() {
					var name string
					if err := fbRows.Scan(&name); err == nil && name != "" {
						targetTables = append(targetTables, resolvedTableDump{
							name:             name,
							dumpType:         globalDumpType,
							includeStructure: globalIncludeStructure,
							includeData:      globalIncludeData,
						})
					}
				}
			} else {
				defer rows.Close()
				for rows.Next() {
					var name string
					if err := rows.Scan(&name); err == nil && name != "" {
						targetTables = append(targetTables, resolvedTableDump{
							name:             name,
							dumpType:         globalDumpType,
							includeStructure: globalIncludeStructure,
							includeData:      globalIncludeData,
						})
					}
				}
			}
		}
	}

	if len(targetTables) == 0 {
		return nil, errors.New("未选择或未找到任何可导出的数据表")
	}

	var sb strings.Builder
	sb.WriteString("-- ========================================================\n")
	sb.WriteString("-- Toolbox Database Client SQL Dump\n")
	if database != "" {
		sb.WriteString(fmt.Sprintf("-- Database: %s\n", database))
	}
	sb.WriteString(fmt.Sprintf("-- Export Date: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("-- Server Type: %s\n", strings.ToUpper(c.dbType)))
	sb.WriteString(fmt.Sprintf("-- Global Default Dump Type: %s\n", globalDumpType))
	sb.WriteString(fmt.Sprintf("-- Tables Count: %d\n", len(targetTables)))
	sb.WriteString("-- ========================================================\n\n")

	if c.dbType == "mysql" {
		sb.WriteString("SET NAMES utf8mb4;\n")
		sb.WriteString("SET FOREIGN_KEY_CHECKS = 0;\n\n")

		includeCreateDB := true
		if req.CreateDB != nil {
			includeCreateDB = *req.CreateDB
		}

		if database != "" {
			if includeCreateDB {
				sb.WriteString(fmt.Sprintf("-- ----------------------------\n-- Database structure for `%s`\n-- ----------------------------\n", database))
				var dbName, createDBSQL string
				err := c.db.QueryRowContext(ctx, fmt.Sprintf("SHOW CREATE DATABASE `%s`;", database)).Scan(&dbName, &createDBSQL)
				if err == nil && createDBSQL != "" {
					if !strings.Contains(strings.ToUpper(createDBSQL), "IF NOT EXISTS") {
						createDBSQL = strings.Replace(createDBSQL, "CREATE DATABASE", "CREATE DATABASE IF NOT EXISTS", 1)
					}
					sb.WriteString(createDBSQL)
					sb.WriteString(";\n")
				} else {
					sb.WriteString(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4;\n", database))
				}
				sb.WriteString(fmt.Sprintf("USE `%s`;\n\n", database))
			} else {
				sb.WriteString(fmt.Sprintf("USE `%s`;\n\n", database))
			}
		}
	} else {
		sb.WriteString("PRAGMA foreign_keys = OFF;\n\n")
	}

	totalRowCount := 0
	exportedTableNames := make([]string, 0, len(targetTables))

	for _, target := range targetTables {
		table := target.name
		exportedTableNames = append(exportedTableNames, table)

		// 3.1 导出表结构 (DDL)
		if target.includeStructure {
			sb.WriteString(fmt.Sprintf("-- ----------------------------\n-- Table structure for `%s` (mode: %s)\n-- ----------------------------\n", table, target.dumpType))
			if includeDrop {
				sb.WriteString(fmt.Sprintf("DROP TABLE IF EXISTS `%s`;\n", table))
			}
			if c.dbType == "mysql" {
				var tblName, createDDL string
				var query string
				if database != "" {
					query = fmt.Sprintf("SHOW CREATE TABLE `%s`.`%s`;", database, table)
				} else {
					query = fmt.Sprintf("SHOW CREATE TABLE `%s`;", table)
				}
				err := c.db.QueryRowContext(ctx, query).Scan(&tblName, &createDDL)
				if err != nil {
					return nil, fmt.Errorf("获取表 %s 建表 DDL 失败: %w", table, err)
				}
				sb.WriteString(createDDL)
				sb.WriteString(";\n\n")
			} else {
				var createDDL string
				err := c.db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&createDDL)
				if err != nil {
					return nil, fmt.Errorf("获取 SQLite 表 %s 建表 DDL 失败: %w", table, err)
				}
				sb.WriteString(createDDL)
				sb.WriteString(";\n\n")
			}
		}

		// 3.2 导出表数据 (INSERT INTO)
		if target.includeData {
			sb.WriteString(fmt.Sprintf("-- ----------------------------\n-- Records of `%s`\n-- ----------------------------\n", table))
			var selectSQL string
			if c.dbType == "mysql" && database != "" {
				selectSQL = fmt.Sprintf("SELECT * FROM `%s`.`%s`;", database, table)
			} else {
				selectSQL = fmt.Sprintf("SELECT * FROM `%s`;", table)
			}
			rows, err := c.db.QueryContext(ctx, selectSQL)
			if err != nil {
				return nil, fmt.Errorf("查询表 %s 数据失败: %w", table, err)
			}

			cols, err := rows.Columns()
			if err != nil {
				rows.Close()
				return nil, err
			}

			colTypes, _ := rows.ColumnTypes()
			typeNames := make([]string, len(cols))
			for i, ct := range colTypes {
				if i < len(typeNames) {
					typeNames[i] = strings.ToUpper(ct.DatabaseTypeName())
				}
			}

			escapedCols := make([]string, len(cols))
			for i, col := range cols {
				escapedCols[i] = fmt.Sprintf("`%s`", strings.ReplaceAll(col, "`", "``"))
			}
			colsPart := strings.Join(escapedCols, ", ")

			batchSize := 100
			var currentBatchValues []string
			tableRowCount := 0

			for rows.Next() {
				tableRowCount++
				totalRowCount++
				dest := make([]any, len(cols))
				valPointers := make([]any, len(cols))
				for i := range dest {
					valPointers[i] = &dest[i]
				}
				if err := rows.Scan(valPointers...); err != nil {
					rows.Close()
					return nil, fmt.Errorf("扫描表 %s 行数据失败: %w", table, err)
				}

				valStrs := make([]string, len(cols))
				for i, v := range dest {
					if v == nil {
						valStrs[i] = "NULL"
					} else if i < len(typeNames) && (typeNames[i] == "BIT" || strings.HasPrefix(typeNames[i], "BIT")) {
						if b, ok := v.([]byte); ok {
							var num uint64
							for _, byteVal := range b {
								num = (num << 8) | uint64(byteVal)
							}
							if c.dbType == "mysql" {
								valStrs[i] = fmt.Sprintf("b'%b'", num)
							} else {
								valStrs[i] = fmt.Sprintf("%d", num)
							}
						} else if bv, ok := v.(bool); ok {
							if bv {
								valStrs[i] = "1"
							} else {
								valStrs[i] = "0"
							}
						} else {
							valStrs[i] = fmt.Sprintf("%v", v)
						}
					} else {
						switch val := v.(type) {
						case []byte:
							s := string(val)
							s = strings.ReplaceAll(s, "\\", "\\\\")
							s = strings.ReplaceAll(s, "'", "\\'")
							s = strings.ReplaceAll(s, "\r", "\\r")
							s = strings.ReplaceAll(s, "\n", "\\n")
							valStrs[i] = fmt.Sprintf("'%s'", s)
						case string:
							s := val
							s = strings.ReplaceAll(s, "\\", "\\\\")
							s = strings.ReplaceAll(s, "'", "\\'")
							s = strings.ReplaceAll(s, "\r", "\\r")
							s = strings.ReplaceAll(s, "\n", "\\n")
							valStrs[i] = fmt.Sprintf("'%s'", s)
						case time.Time:
							valStrs[i] = fmt.Sprintf("'%s'", val.Format("2006-01-02 15:04:05"))
						case bool:
							if val {
								valStrs[i] = "1"
							} else {
								valStrs[i] = "0"
							}
						case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
							valStrs[i] = fmt.Sprintf("%d", val)
						case float32, float64:
							valStrs[i] = fmt.Sprintf("%v", val)
						default:
							valStrs[i] = fmt.Sprintf("'%v'", val)
						}
					}
				}
				currentBatchValues = append(currentBatchValues, fmt.Sprintf("(%s)", strings.Join(valStrs, ", ")))

				// 达到批次大小立即刷入
				if len(currentBatchValues) >= batchSize {
					sb.WriteString(fmt.Sprintf("INSERT INTO `%s` (%s) VALUES\n  %s;\n", table, colsPart, strings.Join(currentBatchValues, ",\n  ")))
					currentBatchValues = currentBatchValues[:0]
				}
			}
			rows.Close()

			// 刷入尾部残留批次
			if len(currentBatchValues) > 0 {
				sb.WriteString(fmt.Sprintf("INSERT INTO `%s` (%s) VALUES\n  %s;\n", table, colsPart, strings.Join(currentBatchValues, ",\n  ")))
			}
			if tableRowCount == 0 {
				sb.WriteString(fmt.Sprintf("-- Table `%s` has no records.\n", table))
			}
			sb.WriteString("\n")
		}
	}

	if c.dbType == "mysql" {
		sb.WriteString("SET FOREIGN_KEY_CHECKS = 1;\n")
	} else {
		sb.WriteString("PRAGMA foreign_keys = ON;\n")
	}

	return map[string]any{
		"ok":         true,
		"sql":        sb.String(),
		"rowCount":   totalRowCount,
		"tableCount": len(targetTables),
		"tables":     exportedTableNames,
		"database":   database,
		"dumpType":   globalDumpType,
	}, nil
}
