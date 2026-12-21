package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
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
	configModTime  time.Time
	configSize     int64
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
	s.configModTime = time.Time{}
	s.configSize = -1
	s.loadLocked()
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
	s.loadLocked()
}

// loadLocked 在持有 s.mu 时加载配置，供 load 与 UpdateStorageDir 复用，避免重复加锁死锁。
func (s *Service) loadLocked() {
	// 文件未变化时直接复用内存缓存，避免桌宠每 2 秒轮询都触发磁盘读取 + 密钥解密
	info, statErr := os.Stat(s.configPath)
	if statErr == nil && s.config != nil && info.Size() == s.configSize && info.ModTime().Equal(s.configModTime) {
		return
	}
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
	if statErr == nil {
		s.configModTime = info.ModTime()
		s.configSize = info.Size()
	} else {
		s.configModTime = time.Time{}
		s.configSize = -1
	}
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
	if info, statErr := os.Stat(s.configPath); statErr == nil {
		s.configModTime = info.ModTime()
		s.configSize = info.Size()
	} else {
		s.configModTime = time.Time{}
		s.configSize = -1
	}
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
