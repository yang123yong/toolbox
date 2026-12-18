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
