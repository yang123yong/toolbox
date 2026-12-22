package tools

// 一级分类 key 常量。
// 按使用场景划分 8 个分类（每类 2-7 个工具）；历史孤立的单工具分类
// (format, datetime, image, encoding, pdf) 统一并入 CatConvert。
const (
	CatConvert       = "convert"       // 转换与编码 (Hex进制转换 / JSON格式化 / 时间戳转换 / 图片Base64 / 二维码)
	CatCrypto        = "crypto"        // 安全与校验 (哈希计算 / 授权签发)
	CatText          = "text"          // 文本与文件 (随手记 / 代码编辑器 / 文本对比 / 压缩与解压)
	CatNetwork       = "network"       // 网络工具 (网络诊断 / 抓包 / 端口占用 / 本地服务 / 浏览器)
	CatCommunication = "communication" // 通信调试 (串口 / TCP / WebSocket / HTTP / MQTT)
	CatProtocol      = "protocol"      // 协议解析 (HJ212 / Modbus / W200P)
	CatDev           = "dev"           // 服务与数据 (SSH / Redis / 数据库)
	CatSystem        = "system"        // 系统与桌面 (系统信息 / 截图 / 宠物小窝)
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
	Order     int    `json:"order"`     // 导航排序：按使用场景 10-80，未分类 900
	IsDesktop bool   `json:"isDesktop"` // 历史字段：保留用于兼容旧前端分组逻辑，当前分类均为 false
}

// Categories 是分类注册表，切片顺序即导航渲染顺序。
var Categories = []CategoryMeta{
	{Key: CatConvert, Name: "转换与编码", Icon: "shuffle", Order: 10},
	{Key: CatCrypto, Name: "安全与校验", Icon: "lock", Order: 20},
	{Key: CatText, Name: "文本与文件", Icon: "text", Order: 30},
	{Key: CatNetwork, Name: "网络工具", Icon: "globe", Order: 40},
	{Key: CatCommunication, Name: "通信调试", Icon: "activity", Order: 50},
	{Key: CatProtocol, Name: "协议解析", Icon: "plug", Order: 60},
	{Key: CatDev, Name: "服务与数据", Icon: "code", Order: 70},
	{Key: CatSystem, Name: "系统与桌面", Icon: "monitor", Order: 80},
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
