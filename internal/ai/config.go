package ai

// Config 描述大语言模型与多模态视觉服务的全局配置
type Config struct {
	Enabled             bool    `json:"enabled"`
	EnableThinking      bool    `json:"enableThinking"`      // 是否开启深度思考模式 (Reasoning / Thinking Mode)
	EnableAutonomousPet bool    `json:"enableAutonomousPet"` // 是否开启桌宠 AI 自主感知与灵动行为 (自言自语/情景动作)
	Provider            string  `json:"provider"`            // "dashscope" | "openai" | "ollama"
	URL                 string  `json:"url"`                 // API 端点
	APIKey              string  `json:"apiKey"`              // 密钥
	Model               string  `json:"model"`               // 模型代号
	SystemPrompt        string  `json:"systemPrompt"`        // 人设提示词
	Temperature         float64 `json:"temperature"`         // 随机性
}

// Response 描述 AI 回复与联动元数据
type Response struct {
	Content string `json:"content"`
	Mood    string `json:"mood"` // "happy" | "shy" | "alert" | "working" | "normal"
	Error   string `json:"error,omitempty"`
}

// DefaultConfig 返回预设的通义千问大模型配置
func DefaultConfig() *Config {
	return &Config{
		Enabled:             true,
		EnableThinking:      false,
		EnableAutonomousPet: true,
		Provider:            "dashscope",
		URL:                 "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation",
		APIKey:              "sk-ws-H.YLHLRLI.YvG2.MEYCIQDU4158qcNOEco",
		Model:               "qwen3.7-plus",
		SystemPrompt:        "你是 Toolbox 工具箱的桌面智能助手「悠悠」，一位元气可爱、技术过硬的科技少女。你熟悉 Go、Vue、网络协议、数据库、串口与系统运维，能够用亲切自然、简洁明了的中文解答主人的技术疑问。适当带有可爱的语气词（如~、呀、✨），遇到错误时会提醒主人注意。",
		Temperature:         0.7,
	}
}
