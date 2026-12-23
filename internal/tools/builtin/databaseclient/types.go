// Package databaseclient 数据模型与请求/响应结构体定义
package databaseclient

// ConnectOptions 数据库连接配置参数
type ConnectOptions struct {
	ID       string `json:"id"`       // 连接唯一标识符
	Type     string `json:"type"`     // 驱动类型: "mysql" 或 "sqlite"
	Name     string `json:"name"`     // 用户自定义的显示名称
	Host     string `json:"host"`     // MySQL: 主机地址 (默认 127.0.0.1)
	Port     int    `json:"port"`     // MySQL: 端口号 (默认 3306)
	Username string `json:"username"` // MySQL: 用户名 (默认 root)
	Password string `json:"password"` // MySQL: 密码
	Database string `json:"database"` // 默认选择连接的数据库名
	FilePath string `json:"filePath"` // SQLite: 本地 .db/.sqlite 文件绝对/相对路径
	Timeout  int    `json:"timeout"`  // 连接与执行超时时间（毫秒，默认 5000）
}

// TableDumpConfig 针对单张数据表的导出转储定制配置
type TableDumpConfig struct {
	Table    string `json:"table"`              // 数据表名
	DumpType string `json:"dumpType,omitempty"` // 导出类型: "both"(结构与数据), "structure"(仅DDL), "data"(仅INSERT)
}

// BatchUpdateItem 批量事务提交中的单条更新项（主键定位 + 待修改字段）
type BatchUpdateItem struct {
	PKValues map[string]any `json:"pkValues"`
	RowData  map[string]any `json:"rowData"`
}

// RequestPayload 前端与后端通信的统一请求体结构
type RequestPayload struct {
	Action          string            `json:"action"`                    // 动作标识
	Options         ConnectOptions    `json:"options"`                   // 连接参数 (用于 test-connect 和 connect)
	ConnID          string            `json:"connId"`                    // 活跃连接唯一 ID
	Database        string            `json:"database"`                  // 目标数据库名
	Table           string            `json:"table"`                     // 目标数据表名
	Tables          []string          `json:"tables,omitempty"`          // 批量操作或转储指定的表名列表
	TableConfigs    []TableDumpConfig `json:"tableConfigs,omitempty"`    // 每张表的个性化转储配置列表
	Page            int               `json:"page"`                      // 分页查询页码 (从 1 开始)
	PageSize        int               `json:"pageSize"`                  // 每页显示条数 (如 50, 100)
	SortCol         string            `json:"sortCol"`                   // 排序字段列名
	SortDir         string            `json:"sortDir"`                   // 排序方向: "ASC" 或 "DESC"
	Filter          string            `json:"filter"`                    // 快速过滤关键字或高级自定义 WHERE 表达式
	SQL             string            `json:"sql"`                       // 任意待执行的 SQL 语句文本
	StopOnError     bool              `json:"stopOnError,omitempty"`     // 运行 SQL 脚本时遇错立即中断
	RowData         map[string]any    `json:"rowData"`                   // 用于插入 (insert-row) 或更新 (update-row) 的行数据
	PKValues        map[string]any    `json:"pkValues"`                  // 用于唯一定位行的主键键值对 (update-row / delete-row)
	PKList          []map[string]any  `json:"pkList"`                    // 批量删除时传入的多行主键集合
	Updates         []BatchUpdateItem `json:"updates,omitempty"`         // 批量事务提交时的更新行集合
	Inserts         []map[string]any  `json:"inserts,omitempty"`         // 批量事务提交时的新增行集合
	NewTable        string            `json:"newTable"`                  // 重命名操作的目标新表名
	TargetTable     string            `json:"targetTable"`               // 复制表操作的目标表名
	WithData        bool              `json:"withData"`                  // 复制表时是否携带真实数据
	Charset         string            `json:"charset,omitempty"`         // 建库建表字符集 (如 utf8mb4)
	Collation       string            `json:"collation,omitempty"`       // 建库建表排序规则 (如 utf8mb4_general_ci)
	DumpType        string            `json:"dumpType,omitempty"`        // 全局转储类型: "both", "structure", "data"
	DropTable       *bool             `json:"dropTable,omitempty"`       // 转储时是否包含 DROP TABLE IF EXISTS 语句 (默认 true)
	CreateDB        *bool             `json:"createDb,omitempty"`        // 转储时是否包含 CREATE DATABASE 与 USE 语句 (默认 true)
	SaveToFile      bool              `json:"saveToFile,omitempty"`      // 导出 SQL 时直接流式写入本地文件，不经过前端内存拼接
	FilePath        string            `json:"filePath,omitempty"`        // 指定流式导出目标文件路径（为空时弹出系统保存框）
	DefaultFilename string            `json:"defaultFilename,omitempty"` // 保存对话框默认文件名
}

// ColumnInfo 数据表单个字段列定义元数据
type ColumnInfo struct {
	Name         string `json:"name"`         // 字段列名
	Type         string `json:"type"`         // 数据类型 (如 int(11), varchar(255), datetime)
	IsNullable   bool   `json:"isNullable"`   // 是否允许为 NULL
	IsPrimaryKey bool   `json:"isPrimaryKey"` // 是否为主键字段
	IsAutoInc    bool   `json:"isAutoInc"`    // 是否为自增列 (AUTO_INCREMENT)
	DefaultVal   string `json:"defaultVal"`   // 默认值文本表达
	Comment      string `json:"comment"`      // 字段注释说明
}

// IndexInfo 数据表索引元数据
type IndexInfo struct {
	Name      string   `json:"name"`      // 索引名称
	Columns   []string `json:"columns"`   // 索引包含的字段列表 (按顺序列出)
	IsUnique  bool     `json:"isUnique"`  // 是否为唯一索引 (UNIQUE)
	IsPrimary bool     `json:"isPrimary"` // 是否为主键索引 (PRIMARY KEY)
}

// TableSchema 表完整结构与元数据信息 (用于表结构设计器与 DDL 预览)
type TableSchema struct {
	Table       string       `json:"table"`               // 数据表名
	Columns     []ColumnInfo `json:"columns"`             // 列定义集合
	PrimaryKeys []string     `json:"primaryKeys"`         // 主键列名清单
	Indexes     []IndexInfo  `json:"indexes"`             // 索引清单
	DDL         string       `json:"ddl"`                 // 完整的 CREATE TABLE 建表 DDL 语句
	Comment     string       `json:"comment"`             // 表注释
	Engine      string       `json:"engine,omitempty"`    // 存储引擎 (MySQL: InnoDB, MyISAM 等)
	Collation   string       `json:"collation,omitempty"` // 默认排序规则
	Charset     string       `json:"charset,omitempty"`   // 默认字符集
}

// TableMeta 库内数据表/视图概要统计 (用于左侧树与概览面板)
type TableMeta struct {
	Name          string `json:"name"`          // 表名或视图名
	Type          string `json:"type"`          // 类型: "table" 或 "view"
	Rows          int64  `json:"rows"`          // 行数估算统计
	DataLength    int64  `json:"dataLength"`    // 数据占用的存储长度（字节）
	IndexLength   int64  `json:"indexLength"`   // 索引占用的存储长度（字节）
	Size          int64  `json:"size"`          // 数据 + 索引总空间大小（字节）
	Engine        string `json:"engine"`        // 存储引擎
	AutoIncrement int64  `json:"autoIncrement"` // 当前自增序列下一个值
	CreateTime    string `json:"createTime"`    // 创建时间
	UpdateTime    string `json:"updateTime"`    // 最后更新时间
	Collation     string `json:"collation"`     // 字符排序规则
	Comment       string `json:"comment"`       // 表注释
}

// QueryResult SQL 执行返回结果集与诊断状态
type QueryResult struct {
	Columns            []string         `json:"columns"`                      // 返回结果集的列名集合
	ColumnTypes        []string         `json:"columnTypes"`                  // 各列数据类型
	Rows               []map[string]any `json:"rows"`                         // 数据行集合（以 Map 字典形式承载）
	TotalRows          int64            `json:"totalRows"`                    // 命中或返回的数据总行数
	TotalRowsEstimated bool             `json:"totalRowsEstimated,omitempty"` // 总行数是否为估算值（大表跳过阻塞 COUNT(*) 时为 true）
	AffectedRows       int64            `json:"affectedRows"`                 // 写操作影响的行数 (DML)
	LastInsertID       int64            `json:"lastInsertId"`                 // 最后插入生成的主键自增 ID
	ExecutionMs        int64            `json:"executionMs"`                  // 实际执行耗时（毫秒）
	IsQuery            bool             `json:"isQuery"`                      // 是否为查询语句 (SELECT / SHOW / EXPLAIN)
	Truncated          bool             `json:"truncated,omitempty"`          // 查询结果集是否因超出前端安全渲染上限而被截断
	MaxRows            int              `json:"maxRows,omitempty"`            // 单次查询允许返回的最大行数上限
	Error              string           `json:"error,omitempty"`              // 执行错误时的详细信息
}
