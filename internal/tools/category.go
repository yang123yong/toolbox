package tools

// 一级分类 key 常量（与设计方案第 2 章一一对应）。
//
// 约束：分类数不随工具数量增长，新工具只能进已有分类；
// 确需新分类时必须先在这里注册 CategoryMeta，不允许各工具自造分类字符串。
const (
	CatEncoding      = "encoding"      // 编码转换
	CatFormat        = "format"        // 代码格式化
	CatCrypto        = "crypto"        // 加密与哈希
	CatConvert       = "convert"       // 数据转换
	CatText          = "text"          // 笔记与文本
	CatDatetime      = "datetime"      // 日期时间
	CatNetwork       = "network"       // 网络工具
	CatImage         = "image"         // 图片工具
	CatPDF           = "pdf"           // PDF 与文件
	CatDev           = "dev"           // 开发辅助
	CatCommunication = "communication" // 通信调试（桌面特有）
	CatProtocol      = "protocol"      // 协议调试（桌面特有）
	CatSystem        = "system"        // 本地系统（桌面特有）
	CatMisc          = "misc"          // 未分类（兜底）
)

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
	{Key: CatEncoding, Name: "编码转换", Icon: "binary", Order: 10},
	{Key: CatFormat, Name: "代码格式化", Icon: "braces", Order: 20},
	{Key: CatCrypto, Name: "加密与哈希", Icon: "lock", Order: 30},
	{Key: CatConvert, Name: "数据转换", Icon: "shuffle", Order: 40},
	{Key: CatText, Name: "笔记与文本", Icon: "text", Order: 60},
	{Key: CatDatetime, Name: "日期时间", Icon: "clock", Order: 70},
	{Key: CatNetwork, Name: "网络工具", Icon: "globe", Order: 80},
	{Key: CatImage, Name: "图片工具", Icon: "image", Order: 90},
	{Key: CatPDF, Name: "PDF 与文件", Icon: "file", Order: 100},
	{Key: CatDev, Name: "开发辅助", Icon: "code", Order: 110},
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
// 前端只按 key 渲染，因此这里给出兜底可以保证"工具忘填分类"不会导致其从导航中消失。
func CategoryOf(key string) CategoryMeta {
	if meta, ok := categoryIndex[key]; ok {
		return meta
	}
	return categoryIndex[CatMisc]
}

// IsRegisteredCategory 判断 key 是否为已注册分类（不含兜底语义，空字符串视为未注册）。
func IsRegisteredCategory(key string) bool {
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
