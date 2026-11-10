package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Service struct {
	mu         sync.RWMutex
	config     *Config
	configPath string
	httpClient *http.Client
}

func NewService() *Service {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	appDir := filepath.Join(cfgDir, "Toolbox")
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
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		if s.config == nil {
			s.config = DefaultConfig()
		}
		return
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
	s.config = cfg
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	return os.WriteFile(s.configPath, data, 0644)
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
	cfg := s.GetConfig()
	if !cfg.Enabled {
		return nil, errors.New("AI 大模型服务尚未启用，请在设置中心开启")
	}
	if strings.TrimSpace(cfg.APIKey) == "" && cfg.Provider != "ollama" {
		return nil, errors.New("尚未配置 API Key，请在偏好设置中配置 API 密钥")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	return s.sendChatRequest(ctx, cfg, prompt, imageBase64)
}

func (s *Service) sendChatRequest(ctx context.Context, cfg *Config, prompt string, imageBase64 string) (*Response, error) {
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
		return s.sendDashScopeMultimodal(ctx, cfg, url, prompt, imageBase64)
	}

	// 2. 否则默认走 OpenAI / 通用兼容接口 (/chat/completions)
	return s.sendOpenAICompatible(ctx, cfg, url, prompt, imageBase64)
}

func (s *Service) sendDashScopeMultimodal(ctx context.Context, cfg *Config, url, prompt, imageBase64 string) (*Response, error) {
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

func (s *Service) sendOpenAICompatible(ctx context.Context, cfg *Config, url, prompt, imageBase64 string) (*Response, error) {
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
	return strings.TrimSpace(cleaned)
}

func inferMood(content string) string {
	lower := strings.ToLower(content)
	if strings.Contains(lower, "错误") || strings.Contains(lower, "异常") || strings.Contains(lower, "失败") ||
		strings.Contains(lower, "bug") || strings.Contains(lower, "panic") || strings.Contains(lower, "error") ||
		strings.Contains(lower, "危险") || strings.Contains(lower, "严重") {
		return "alert"
	}
	if strings.Contains(lower, "夸奖") || strings.Contains(lower, "害羞") || strings.Contains(lower, "可爱") ||
		strings.Contains(lower, "谢谢") || strings.Contains(lower, "喜欢") {
		return "shy"
	}
	if strings.Contains(lower, "正在处理") || strings.Contains(lower, "代码") || strings.Contains(lower, "sql") ||
		strings.Contains(lower, "查询") || strings.Contains(lower, "脚本") || strings.Contains(lower, "分析") {
		return "working"
	}
	return "happy"
}
