package tools

// 一级分类 key 常量。
// 经分类归拢：孤立的单工具分类 (format, datetime, image, encoding) 统一并入 CatConvert（转换与格式化）。
const (
	CatConvert       = "convert"       // 转换与格式化 (Hex进制转换 / JSON格式化 / 时间戳转换 / 图片Base64)
	CatCrypto        = "crypto"        // 加密与安全 (哈希计算 / 授权分发)
	CatText          = "text"          // 笔记与文本 (随手记 / 文本对比)
	CatNetwork       = "network"       // 网络工具
	CatDev           = "dev"           // 开发辅助 (Redis客户端 / 数据库客户端)
	CatCommunication = "communication" // 通信调试（桌面特有）
	CatProtocol      = "protocol"      // 协议调试（桌面特有）
	CatSystem        = "system"        // 本地系统（桌面特有）
	CatMisc          = "misc"          // 未分类（兜底）

	// 历史兼容常量（已统一归并至 CatConvert）
	CatEncoding = "encoding"
	CatFormat   = "format"
	CatDatetime = "datetime"
	CatImage    = "image"
	CatPDF      = "pdf"
)

// legacyCategoryMap 历史旧分类 key -> 新分类 key 的映射表
var legacyCategoryMap = map[string]string{
	"format":   CatConvert,
	"datetime": CatConvert,
	"image":    CatConvert,
	"encoding": CatConvert,
	"pdf":      CatConvert,
}

// CategoryMeta 描述一个一级分类的展示信息。
type CategoryMeta struct {
	Key       string `json:"key"`       // 分类 key，与 Info.Category 对应
	Name      string `json:"name"`      // 中文展示名
	Icon      string `json:"icon"`      // 分类默认图标（工具未指定 Icon 时使用）
	Order     int    `json:"order"`     // 导航排序：通用类 10-110，桌面特有类 200+
	IsDesktop bool   `json:"isDesktop"` // 是否归入「桌面特有」分组（导航中单独分隔）
}

// Categories 是分类注册表，切片顺序即导航渲染顺序。
var Categories = []CategoryMeta{
	{Key: CatConvert, Name: "转换与格式化", Icon: "shuffle", Order: 10},
	{Key: CatCrypto, Name: "加密与安全", Icon: "lock", Order: 20},
	{Key: CatText, Name: "笔记与文本", Icon: "text", Order: 30},
	{Key: CatNetwork, Name: "网络工具", Icon: "globe", Order: 40},
	{Key: CatDev, Name: "开发辅助", Icon: "code", Order: 50},
	{Key: CatCommunication, Name: "通信调试", Icon: "activity", Order: 190, IsDesktop: true},
	{Key: CatProtocol, Name: "协议调试", Icon: "plug", Order: 200, IsDesktop: true},
	{Key: CatSystem, Name: "本地系统", Icon: "monitor", Order: 210, IsDesktop: true},
	{Key: CatMisc, Name: "未分类", Icon: "box", Order: 900},
}

// categoryIndex 是 Categories 的 key -> CategoryMeta 索引，供 CategoryOf 常数级查表。
var categoryIndex = func() map[string]CategoryMeta {
	idx := make(map[string]CategoryMeta, len(Categories))
	for _, item := range Categories {
		idx[item.Key] = item
	}
	return idx
}()

// CategoryOf 返回分类元数据，未注册的 key（含空字符串）一律回落到 misc。
// 支持历史旧分类（如 format/datetime/image）自动透明映射到新分类。
func CategoryOf(key string) CategoryMeta {
	if target, ok := legacyCategoryMap[key]; ok {
		key = target
	}
	if meta, ok := categoryIndex[key]; ok {
		return meta
	}
	return categoryIndex[CatMisc]
}

// IsRegisteredCategory 判断 key 是否为已注册或兼容的分类（不含兜底语义，空字符串视为未注册）。
func IsRegisteredCategory(key string) bool {
	if _, ok := legacyCategoryMap[key]; ok {
		return true
	}
	_, ok := categoryIndex[key]
	return ok
}

// CategoryKeys 返回全部已注册分类 key，按导航顺序排列，用于注册期校验的错误提示。
func CategoryKeys() []string {
	keys := make([]string, 0, len(Categories))
	for _, item := range Categories {
		keys = append(keys, item.Key)
	}
	return keys
}
