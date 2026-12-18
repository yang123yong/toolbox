package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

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
