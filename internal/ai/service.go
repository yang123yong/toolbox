package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"toolbox/internal/userstore"
)

type Service struct {
	mu             sync.RWMutex
	chatMu         sync.Mutex
	memoryMu       sync.Mutex
	memoryRevision uint64
	config         *Config
	configPath     string
	httpClient     *http.Client
}

func NewService() *Service {
	appDir, err := userstore.Dir()
	if err != nil {
		appDir = "."
	}
	_ = os.MkdirAll(appDir, 0755)
	cfgPath := filepath.Join(appDir, "ai_config.json")

	s := &Service{
		configPath: cfgPath,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
	s.load()
	return s
}

// UpdateStorageDir 动态更新 AI 配置保存路径
func (s *Service) UpdateStorageDir(root string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.configPath = filepath.Join(root, "ai_config.json")
	s.load()
}

type persistedConfig struct {
	Enabled             bool    `json:"enabled"`
	EnableThinking      bool    `json:"enableThinking"`
	EnableAutonomousPet bool    `json:"enableAutonomousPet"`
	Provider            string  `json:"provider"`
	URL                 string  `json:"url"`
	APIKey              string  `json:"apiKey,omitempty"`
	EncryptedAPIKey     string  `json:"encryptedApiKey,omitempty"`
	Model               string  `json:"model"`
	SystemPrompt        string  `json:"systemPrompt"`
	Temperature         float64 `json:"temperature"`
}

func toPersistedConfig(cfg *Config) (persistedConfig, error) {
	out := persistedConfig{
		Enabled:             cfg.Enabled,
		EnableThinking:      cfg.EnableThinking,
		EnableAutonomousPet: cfg.EnableAutonomousPet,
		Provider:            cfg.Provider,
		URL:                 cfg.URL,
		Model:               cfg.Model,
		SystemPrompt:        cfg.SystemPrompt,
		Temperature:         cfg.Temperature,
	}
	if strings.TrimSpace(cfg.APIKey) != "" {
		protected, err := userstore.Protect([]byte(cfg.APIKey))
		if err != nil {
			return out, fmt.Errorf("加密保存 AI 密钥失败: %w", err)
		}
		out.EncryptedAPIKey = base64.StdEncoding.EncodeToString(protected)
	}
	return out, nil
}

func (s *Service) load() {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.configPath)
	if err != nil {
		if s.config == nil {
			s.config = DefaultConfig()
		}
		return
	}
	var raw persistedConfig
	if err := json.Unmarshal(data, &raw); err != nil {
		if s.config == nil {
			s.config = DefaultConfig()
		}
		return
	}
	var apiKey string
	if raw.EncryptedAPIKey != "" {
		cipherBytes, decErr := base64.StdEncoding.DecodeString(raw.EncryptedAPIKey)
		if decErr == nil {
			if plainBytes, unpErr := userstore.Unprotect(cipherBytes); unpErr == nil {
				apiKey = string(plainBytes)
			}
		}
	}

	c := Config{
		Enabled:             raw.Enabled,
		EnableThinking:      raw.EnableThinking,
		EnableAutonomousPet: raw.EnableAutonomousPet,
		Provider:            raw.Provider,
		URL:                 raw.URL,
		APIKey:              apiKey,
		Model:               raw.Model,
		SystemPrompt:        migrateCompanionPrompt(raw.SystemPrompt),
		Temperature:         raw.Temperature,
	}
	s.config = &c
}

func (s *Service) GetConfig() *Config {
	s.load()
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.config == nil {
		return DefaultConfig()
	}
	copyCfg := *s.config
	return &copyCfg
}

func (s *Service) SaveConfig(cfg *Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cfg == nil {
		return errors.New("配置不能为空")
	}
	copyCfg := *cfg
	copyCfg.SystemPrompt = migrateCompanionPrompt(copyCfg.SystemPrompt)
	cfg = &copyCfg
	diskCfg, err := toPersistedConfig(cfg)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(diskCfg, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	if err = userstore.WriteFile(s.configPath, data, 0600); err != nil {
		return err
	}
	s.config = cfg
	return nil
}

func (s *Service) TestConnection(cfg *Config) (string, error) {
	if cfg == nil {
		return "", errors.New("配置不能为空")
	}
	start := time.Now()
	res, err := s.sendChatRequest(context.Background(), cfg, "请只回复两个字：收到", "")
	if err != nil {
		return "", err
	}
	elapsed := time.Since(start).Milliseconds()
	return fmt.Sprintf("连接成功！响应耗时: %dms，回复: %s", elapsed, strings.TrimSpace(res.Content)), nil
}

func (s *Service) Chat(prompt string, imageBase64 string) (*Response, error) {
	return s.ChatWithContext(prompt, imageBase64, "")
}

// ExtractTextFromImage 使用用户已配置的多模态大模型精准提取截图文字，不写入桌宠聊天记忆。
func (s *Service) ExtractTextFromImage(imageBase64 string) (string, error) {
	if strings.TrimSpace(imageBase64) == "" {
		return "", errors.New("截图数据不能为空")
	}
	cfg := s.GetConfig()
	if strings.TrimSpace(cfg.APIKey) == "" {
		return "", errors.New("尚未配置 AI 大模型 API Key，请先在「系统设置 → AI 大模型」中配置支持识图的模型")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	prompt := "请精确提取这张截图中的所有文字，严格按原始行顺序和表格列对齐方式输出纯文本，不要添加解释、总结或 Markdown 代码块标记。"
	res, err := s.sendChatRequest(ctx, cfg, prompt, imageBase64)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Content), nil
}

func (s *Service) sendChatRequest(ctx context.Context, cfg *Config, prompt string, imageBase64 string) (*Response, error) {
	return s.sendConversation(ctx, cfg, prompt, imageBase64, nil)
}

func (s *Service) sendConversation(ctx context.Context, cfg *Config, prompt, imageBase64 string, history []ChatMessage) (*Response, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" && imageBase64 == "" {
		return nil, errors.New("发送内容与图片不能同时为空")
	}

	url := strings.TrimSpace(cfg.URL)
	if url == "" {
		url = "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"
	}

	// 1. 判断是否为 DashScope 多模态专用接口
	if strings.Contains(url, "multimodal-generation/generation") || cfg.Provider == "dashscope" {
		return s.sendDashScopeMultimodal(ctx, cfg, url, prompt, imageBase64, history)
	}

	// 2. 否则默认走 OpenAI / 通用兼容接口 (/chat/completions)
	return s.sendOpenAICompatible(ctx, cfg, url, prompt, imageBase64, history)
}

func (s *Service) sendDashScopeMultimodal(ctx context.Context, cfg *Config, url, prompt, imageBase64 string, history []ChatMessage) (*Response, error) {
	userContents := make([]map[string]interface{}, 0, 2)
	if prompt != "" {
		userContents = append(userContents, map[string]interface{}{"text": prompt})
	}
	if imageBase64 != "" {
		imgURI := imageBase64
		if !strings.HasPrefix(imgURI, "data:image/") {
			imgURI = "data:image/png;base64," + imgURI
		}
		userContents = append(userContents, map[string]interface{}{"image": imgURI})
	}

	systemPromptText := strings.TrimSpace(cfg.SystemPrompt)
	if cfg.EnableThinking {
		if systemPromptText != "" {
			systemPromptText += "\n\n"
		}
		systemPromptText += "[思考模式已开启] 在输出最终回答前，请先在 <think>...</think> 标签内写下你的推理分析与思考推导过程。"
	}

	messages := make([]map[string]interface{}, 0, 2)
	if systemPromptText != "" {
		messages = append(messages, map[string]interface{}{
			"role":    "system",
			"content": []map[string]interface{}{{"text": systemPromptText}},
		})
	}
	for _, msg := range history {
		messages = append(messages, map[string]interface{}{"role": msg.Role, "content": []map[string]interface{}{{"text": msg.Content}}})
	}
	messages = append(messages, map[string]interface{}{
		"role":    "user",
		"content": userContents,
	})

	params := map[string]interface{}{
		"result_format":   "message",
		"enable_thinking": cfg.EnableThinking,
	}

	payload := map[string]interface{}{
		"model": cfg.Model,
		"input": map[string]interface{}{
			"messages": messages,
		},
		"parameters": params,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 DashScope 失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errObj struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestId string `json:"request_id"`
		}
		if json.Unmarshal(respBytes, &errObj) == nil && errObj.Message != "" {
			return nil, fmt.Errorf("通义千问 API 报错 [%s]: %s", errObj.Code, errObj.Message)
		}
		return nil, fmt.Errorf("HTTP %d 错误: %s", resp.StatusCode, string(respBytes))
	}

	var dsResp struct {
		Output struct {
			Choices []struct {
				Message struct {
					Role             string          `json:"role"`
					Content          json.RawMessage `json:"content"`
					ReasoningContent string          `json:"reasoning_content"`
				} `json:"message"`
			} `json:"choices"`
		} `json:"output"`
	}

	if err := json.Unmarshal(respBytes, &dsResp); err != nil {
		return nil, fmt.Errorf("解析 DashScope 响应失败: %w", err)
	}

	if len(dsResp.Output.Choices) == 0 {
		return nil, errors.New("模型未返回任何回答内容")
	}

	rawContent := dsResp.Output.Choices[0].Message.Content
	var contentStr string

	// content 可能是 [{"text": "..."}] 也可能是普通字符串
	var contentArr []struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(rawContent, &contentArr); err == nil && len(contentArr) > 0 {
		contentStr = contentArr[0].Text
	} else {
		var s string
		if err := json.Unmarshal(rawContent, &s); err == nil {
			contentStr = s
		} else {
			contentStr = string(rawContent)
		}
	}

	// 仅在明确开启深度思考模式时注入思考过程；关闭时彻底过滤思考标签
	if cfg.EnableThinking {
		reasoningStr := strings.TrimSpace(dsResp.Output.Choices[0].Message.ReasoningContent)
		if reasoningStr != "" && !strings.Contains(contentStr, "<think>") {
			contentStr = fmt.Sprintf("<think>\n%s\n</think>\n\n%s", reasoningStr, contentStr)
		}
	} else {
		contentStr = stripThinkTags(contentStr)
	}

	mood := inferMood(contentStr)
	return &Response{
		Content: contentStr,
		Mood:    mood,
	}, nil
}

func (s *Service) sendOpenAICompatible(ctx context.Context, cfg *Config, url, prompt, imageBase64 string, history []ChatMessage) (*Response, error) {
	if imageBase64 != "" && (cfg.Provider == "deepseek" || strings.Contains(url, "deepseek.com")) {
		return nil, errors.New("DeepSeek 官方目前主要支持纯文本与代码逻辑推理，若需视觉截图诊断请在设置中切换为「通义千问 (DashScope)」或「OpenAI」视觉模型~")
	}

	var userContent interface{} = prompt
	if imageBase64 != "" {
		imgURI := imageBase64
		if !strings.HasPrefix(imgURI, "data:image/") {
			imgURI = "data:image/png;base64," + imgURI
		}
		userContent = []map[string]interface{}{
			{"type": "text", "text": prompt},
			{"type": "image_url", "image_url": map[string]interface{}{"url": imgURI}},
		}
	}

	systemPromptText := strings.TrimSpace(cfg.SystemPrompt)
	if cfg.EnableThinking {
		if systemPromptText != "" {
			systemPromptText += "\n\n"
		}
		systemPromptText += "[思考模式已开启] 在输出最终回答前，请先在 <think>...</think> 标签内写下你的推理分析与思考推导过程。"
	}

	messages := make([]map[string]interface{}, 0, 2)
	if systemPromptText != "" {
		messages = append(messages, map[string]interface{}{
			"role":    "system",
			"content": systemPromptText,
		})
	}
	for _, msg := range history {
		messages = append(messages, map[string]interface{}{"role": msg.Role, "content": msg.Content})
	}
	messages = append(messages, map[string]interface{}{
		"role":    "user",
		"content": userContent,
	})

	mLower := strings.ToLower(cfg.Model)
	isReasoner := strings.Contains(mLower, "reasoner") || strings.HasPrefix(mLower, "o1") || strings.HasPrefix(mLower, "o3")
	isDeepSeek := cfg.Provider == "deepseek" || strings.Contains(url, "deepseek.com") || strings.Contains(mLower, "deepseek")

	payload := map[string]interface{}{
		"model":    cfg.Model,
		"messages": messages,
	}

	// 仅在常规模型上传递 temperature，避免 DeepSeek-R1 (deepseek-reasoner) 或 o1 报参数不兼容错误
	if !isReasoner {
		payload["temperature"] = cfg.Temperature
	}

	// 针对不同厂商思考模式传递专属控制参数
	if isDeepSeek {
		// DeepSeek 官方规范 (如 deepseek-flash / deepseek-v4-pro 等新一代模型默认开启思考，通过 thinking.type 控制)
		if cfg.EnableThinking {
			payload["thinking"] = map[string]interface{}{"type": "enabled"}
			payload["reasoning_effort"] = "high"
		} else {
			payload["thinking"] = map[string]interface{}{"type": "disabled"}
		}
	} else if strings.HasPrefix(mLower, "o1") || strings.HasPrefix(mLower, "o3") {
		if cfg.EnableThinking {
			payload["reasoning_effort"] = "medium"
		}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	targetURL := url
	if !strings.HasSuffix(targetURL, "/chat/completions") {
		if strings.HasSuffix(targetURL, "/") {
			targetURL += "chat/completions"
		} else {
			targetURL += "/chat/completions"
		}
	}

	req, err := http.NewRequestWithContext(ctx, "POST", targetURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.APIKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求模型端点失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Error struct {
				Message string `json:"message"`
				Type    string `json:"type"`
				Code    string `json:"code"`
			} `json:"error"`
		}
		if json.Unmarshal(respBytes, &errResp) == nil && errResp.Error.Message != "" {
			return nil, fmt.Errorf("模型端点报错: %s", errResp.Error.Message)
		}
		return nil, fmt.Errorf("HTTP %d 错误: %s", resp.StatusCode, string(respBytes))
	}

	var oaiResp struct {
		Choices []struct {
			Message struct {
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(respBytes, &oaiResp); err != nil {
		return nil, fmt.Errorf("解析模型响应失败: %w", err)
	}

	if len(oaiResp.Choices) == 0 {
		return nil, errors.New("模型未返回任何回答内容")
	}

	contentStr := oaiResp.Choices[0].Message.Content
	if cfg.EnableThinking {
		reasoningStr := strings.TrimSpace(oaiResp.Choices[0].Message.ReasoningContent)
		if reasoningStr != "" && !strings.Contains(contentStr, "<think>") {
			contentStr = fmt.Sprintf("<think>\n%s\n</think>\n\n%s", reasoningStr, contentStr)
		}
	} else {
		contentStr = stripThinkTags(contentStr)
	}

	mood := inferMood(contentStr)

	return &Response{
		Content: contentStr,
		Mood:    mood,
	}, nil
}

var thinkRegex = regexp.MustCompile(`(?s)<think>.*?</think>`)

func stripThinkTags(content string) string {
	cleaned := thinkRegex.ReplaceAllString(content, "")
	if index := strings.Index(cleaned, "<think>"); index >= 0 {
		cleaned = cleaned[:index]
	}
	return strings.TrimSpace(cleaned)
}

func inferMood(content string) string {
	text := stripThinkTags(content)
	for _, word := range []string{"害羞", "谢谢", "喜欢", "摸摸头", "抱抱"} {
		if strings.Contains(text, word) {
			return "shy"
		}
	}
	for _, word := range []string{"担心", "难过", "累了", "慢慢来", "陪着你"} {
		if strings.Contains(text, word) {
			return "normal"
		}
	}
	for _, word := range []string{"危险", "紧急", "当心"} {
		if strings.Contains(text, word) {
			return "alert"
		}
	}
	return "happy"
}

// PetBehaviorIntent 描述由 AI 决策下发的桌宠自主灵动行为与台词气泡
type PetBehaviorIntent struct {
	Action     string `json:"action"`     // 动作 ID，来源于 pet_actions.json
	Expression string `json:"expression"` // "normal" | "happy" | "shy" | "surprised" | "sleepy"
	Speech     string `json:"speech"`     // 10~25 字简短气泡台词
	Mood       string `json:"mood"`       // "happy" | "shy" | "alert" | "working" | "sleepy" | "normal"
	DurationMs int    `json:"durationMs"` // 动作或气泡持续时间
}

var fallbackPetQuotes = []struct {
	Action     string
	Expression string
	Speech     string
}{
	{"happy", "happy", "今天想陪主人玩一会儿~✨"},
	{"shy", "shy", "盯——（悄悄看着主人的侧脸）(⁄ ⁄•⁄ω⁄•⁄ ⁄)"},
	{"working", "happy", "悠悠在旁边乖乖陪着你~"},
	{"happy", "normal", "心情不好的时候，也可以抱抱悠悠~🌸"},
	{"sleep", "sleepy", "有点困困的… 蜷起来打个小盹~💤"},
	{"surprised", "surprised", "咦，是主人来陪悠悠玩了吗？✨"},
}

// DecidePetBehavior 根据当前系统与桌面情境，调用大模型生成桌宠的自主自言自语与动作
func (s *Service) DecidePetBehavior(triggerReason, extraContext string) *PetBehaviorIntent {
	cfg := s.GetConfig()
	// 若未开启 AI 或未开启自主桌宠行为，返回内置随机兜底
	if !cfg.Enabled || !cfg.EnableAutonomousPet || (strings.TrimSpace(cfg.APIKey) == "" && cfg.Provider != "ollama") {
		return s.getFallbackIntent(triggerReason)
	}

	now := time.Now()
	timeDesc := now.Format("15:04")
	hour := now.Hour()
	if hour >= 0 && hour < 6 {
		timeDesc += " (深夜凌晨)"
	} else if hour >= 6 && hour < 12 {
		timeDesc += " (清晨/上午)"
	} else if hour >= 12 && hour < 18 {
		timeDesc += " (下午)"
	} else {
		timeDesc += " (夜晚)"
	}

	scenario := "在桌面上安静陪伴主人"
	switch triggerReason {
	case "poke":
		scenario = "主人刚刚用鼠标轻轻戳了一下你的小脑袋"
	case "working":
		scenario = "工具箱窗口当前可见，主人可能正在忙。安静陪着，不猜测具体操作"
	case "night":
		scenario = "现在是深夜，轻轻道晚安或表达困意，不认定主人正在工作"
	case "sedentary":
		scenario = "主人已经连续使用电脑很久了，需要温暖提醒主人活动肩颈或喝水"
	case "idle":
		scenario = "你自己在桌面上发呆闲坐了一会儿，想自言自语说一句心里话或伸个懒腰"
	}

	systemPrompt := migrateCompanionPrompt(cfg.SystemPrompt) + "\n自主互动规则：你是主人养在桌面上的小宠物「悠悠」，温柔活泼、喜欢摸头和玩耍。根据已知偏好和情境，用一句10~22字的短句回应并搭配动作。安静陪伴优先，不主动讲技术，不编造屏幕内容、主人的情绪或已经完成的活动。不重复最近台词，避免不断催促。" + petActionPrompt() + "严禁输出任何分析、解释或代码块标记。"

	systemPrompt += s.petAttributesPrompt()

	userPrompt := fmt.Sprintf("当前时间: %s。情境: %s。", timeDesc, scenario)
	if extraContext != "" {
		userPrompt += " 补充相处信息: " + limitText(extraContext, 1200)
	}

	if memory, err := s.GetPetMemory(); err == nil {
		systemPrompt += memoryPrompt(memory, "")
		if len(memory.Messages) >= 2 {
			userPrompt += " 最近主人说：" + limitText(memory.Messages[len(memory.Messages)-2].Content, 180)
		}
	}

	// 拷贝一份配置，使用快速温度与人设，避免过长思考
	reqCfg := *cfg
	reqCfg.SystemPrompt = systemPrompt
	reqCfg.EnableThinking = false // 自主动作要求低延迟，不开启长推理
	reqCfg.Temperature = 0.85

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	res, err := s.sendChatRequest(ctx, &reqCfg, userPrompt, "")
	if err != nil || res == nil || res.Content == "" {
		return s.getFallbackIntent(triggerReason)
	}

	// 解析 JSON
	intent := s.parsePetIntent(res.Content)
	if intent == nil || strings.TrimSpace(intent.Speech) == "" {
		return s.getFallbackIntent(triggerReason)
	}

	return intent
}

func (s *Service) getFallbackIntent(triggerReason string) *PetBehaviorIntent {
	idx := rand.Intn(len(fallbackPetQuotes))
	item := fallbackPetQuotes[idx]
	if triggerReason == "night" {
		item = struct {
			Action     string
			Expression string
			Speech     string
		}{"sleep", "sleepy", "夜深啦，悠悠也想钻进小被窝了~"}
	} else if triggerReason == "poke" {
		item = struct {
			Action     string
			Expression string
			Speech     string
		}{"shy", "shy", "嘻嘻，被主人戳到了，元气充电完毕！✨"}
	}

	return &PetBehaviorIntent{
		Action:     item.Action,
		Expression: item.Expression,
		Speech:     item.Speech,
		Mood:       inferMood(item.Speech),
		DurationMs: 3800,
	}
}

var jsonBlockRegex = regexp.MustCompile(`(?s)\{.*?\}`)

func (s *Service) parsePetIntent(raw string) *PetBehaviorIntent {
	raw = stripThinkTags(raw)
	// 查找最外层 JSON
	match := jsonBlockRegex.FindString(raw)
	if match == "" {
		match = strings.TrimSpace(raw)
	}

	var parsed struct {
		Action     string `json:"action"`
		Expression string `json:"expression"`
		Speech     string `json:"speech"`
	}

	if err := json.Unmarshal([]byte(match), &parsed); err != nil {
		return nil
	}

	validExpressions := map[string]bool{
		"normal": true, "happy": true, "shy": true,
		"surprised": true, "sleepy": true,
	}

	action := strings.ToLower(strings.TrimSpace(parsed.Action))
	definition, exists := petActions[action]
	if !exists || !definition.AIEnabled || !definition.Enabled {
		action = "happy"
		definition = petActions[action]
	}

	expr := strings.ToLower(strings.TrimSpace(parsed.Expression))
	if !validExpressions[expr] {
		expr = definition.Expression
	}

	speech := limitText(parsed.Speech, 40)
	// 去除可能携带的引号
	speech = strings.Trim(speech, `"'“”`)

	return &PetBehaviorIntent{
		Action:     action,
		Expression: expr,
		Speech:     speech,
		Mood:       definition.Mood,
		DurationMs: petIntentDuration(definition),
	}
}

// Autonomous intents are always temporary, including idle/working/sleep.
func petIntentDuration(action petActionDefinition) int {
	if action.DurationMs > 0 {
		return action.DurationMs
	}
	return 4000
}
