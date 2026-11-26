package archiver

// Action 常量定义
const (
	ActionInspect               = "inspect"
	ActionExtract               = "extract"
	ActionExtractTemp           = "extract-temp"
	ActionCompress              = "compress"
	ActionReadPreview           = "read-preview"
	ActionSelectArchiveFile     = "select-archive-file"
	ActionSelectDestDir         = "select-dest-dir"
	ActionSelectCompressSources = "select-compress-sources"
	ActionSelectCompressDir     = "select-compress-dir"
	ActionSelectSaveArchive     = "select-save-archive"
	ActionCheckContextMenu      = "check-context-menu"
	ActionRegisterContextMenu   = "register-context-menu"
	ActionUnregisterContextMenu = "unregister-context-menu"
)

// Payload 前端调用入参载荷
type Payload struct {
	Action           string   `json:"action"`
	ArchivePath      string   `json:"archivePath,omitempty"`
	TargetDir        string   `json:"targetDir,omitempty"`
	SelectedFiles    []string `json:"selectedFiles,omitempty"`
	Overwrite        bool     `json:"overwrite,omitempty"`
	SourcePaths      []string `json:"sourcePaths,omitempty"`
	Format           string   `json:"format,omitempty"`           // zip, tar.gz, tar.bz2
	CompressionLevel string   `json:"compressionLevel,omitempty"` // store, fast, default, best
	PreviewPath      string   `json:"previewPath,omitempty"`
	InternalPath     string   `json:"internalPath,omitempty"`
	DefaultDir       string   `json:"defaultDir,omitempty"`
	DefaultName      string   `json:"defaultName,omitempty"`
}

// ArchiveEntry 压缩包内的单个文件或目录条目
type ArchiveEntry struct {
	Path       string `json:"path"`       // 完整内部相对路径 (如 src/index.js)
	Name       string `json:"name"`       // 文件或目录名 (如 index.js)
	ParentDir  string `json:"parentDir"`  // 所属父级目录路径 (如 src，根目录为空)
	IsDir      bool   `json:"isDir"`      // 是否是目录
	Size       int64  `json:"size"`       // 未压缩原始大小（字节）
	PackedSize int64  `json:"packedSize"` // 压缩后大小（字节）
	ModTime    string `json:"modTime"`    // 最后修改时间
	CRC32      string `json:"crc32"`      // CRC32 校验码十六进制
}

// InspectResult 压缩包检视结果
type InspectResult struct {
	ArchivePath      string         `json:"archivePath"`
	Format           string         `json:"format"`
	TotalFiles       int            `json:"totalFiles"`
	TotalDirs        int            `json:"totalDirs"`
	UncompressedSize int64          `json:"uncompressedSize"`
	CompressedSize   int64          `json:"compressedSize"`
	Ratio            string         `json:"ratio"`
	Entries          []ArchiveEntry `json:"entries"`
}

// ExtractResult 解压执行结果
type ExtractResult struct {
	ExtractedCount int    `json:"extractedCount"`
	SkippedCount   int    `json:"skippedCount"`
	TargetDir      string `json:"targetDir"`
	DurationMs     int64  `json:"durationMs"`
}

// SingleExtractResult 单文件临时解压结果（供代码编辑器或外部查看）
type SingleExtractResult struct {
	FilePath string `json:"filePath"` // 本地绝对路径
	FileName string `json:"fileName"` // 文件名
	Size     int64  `json:"size"`     // 字节数
}

// CompressResult 压缩创建执行结果
type CompressResult struct {
	ArchivePath    string `json:"archivePath"`
	TotalFiles     int    `json:"totalFiles"`
	OriginalSize   int64  `json:"originalSize"`
	CompressedSize int64  `json:"compressedSize"`
	Ratio          string `json:"ratio"`
	DurationMs     int64  `json:"durationMs"`
}

// PreviewResult 压缩包内单个文件预览结果
type PreviewResult struct {
	Path         string `json:"path"`
	IsText       bool   `json:"isText"`
	IsImage      bool   `json:"isImage"`
	MimeType     string `json:"mimeType"`
	Content      string `json:"content"` // 纯文本内容或 base64 data-url
	Size         int64  `json:"size"`
	PreviewLimit int64  `json:"previewLimit,omitempty"`
	Truncated    bool   `json:"truncated"`
	Error        string `json:"error,omitempty"`
}
