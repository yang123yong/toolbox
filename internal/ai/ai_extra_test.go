package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"toolbox/internal/pet"
)

func TestDefaultConfigAndServiceLifecycle(t *testing.T) {
	def := DefaultConfig()
	if !def.Enabled || !def.EnableAutonomousPet || def.Provider != "dashscope" || def.Model == "" || def.Temperature != 0.7 {
		t.Fatalf("DefaultConfig 异常: %+v", def)
	}
	if def.SystemPrompt == "" {
		t.Fatal("DefaultConfig.SystemPrompt 不应为空")
	}

	dir1 := t.TempDir()
	t.Setenv("TOOLBOX_DATA_DIR", dir1)
	s := NewService()
	if s.configPath != filepath.Join(dir1, "ai_config.json") {
		t.Fatalf("NewService configPath = %q", s.configPath)
	}
	cfg := s.GetConfig()
	if !cfg.Enabled || cfg.Provider != "dashscope" || cfg.APIKey != "" {
		t.Fatalf("NewService 默认配置异常: %+v", cfg)
	}
	if s.httpClient == nil || s.httpClient.Timeout <= 0 {
		t.Fatal("NewService 未初始化 httpClient")
	}

	if err := s.SaveConfig(nil); err == nil {
		t.Fatal("SaveConfig(nil) 应报错")
	}
	saved := &Config{
		Enabled: true, EnableAutonomousPet: true, Provider: "openai",
		URL: "https://example.invalid/v1", APIKey: "sk-test-key", Model: "m1",
		SystemPrompt: companionPrompts.Default, Temperature: 0.3,
	}
	if err := s.SaveConfig(saved); err != nil {
		t.Fatalf("SaveConfig 失败: %v", err)
	}
	if _, err := os.Stat(s.configPath); err != nil {
		t.Fatalf("配置文件未写入: %v", err)
	}
	got := s.GetConfig()
	if got.APIKey != "sk-test-key" || got.Provider != "openai" || got.Model != "m1" || got.Temperature != 0.3 {
		t.Fatalf("SaveConfig 后读取异常: %+v", got)
	}
	// 磁盘文件不应出现明文密钥
	raw, err := os.ReadFile(s.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "sk-test-key") {
		t.Fatal("配置文件中不应包含明文 API Key")
	}

	dir2 := t.TempDir()
	s.UpdateStorageDir(dir2)
	if s.configPath != filepath.Join(dir2, "ai_config.json") {
		t.Fatalf("UpdateStorageDir 后路径异常: %q", s.configPath)
	}
	// 新目录尚无配置文件时沿用内存配置；保存后应写入新目录
	dir2Cfg := &Config{Enabled: true, Provider: "dashscope", APIKey: "sk-dir2", Model: "qwen", Temperature: 0.5}
	if err := s.SaveConfig(dir2Cfg); err != nil {
		t.Fatalf("新目录 SaveConfig 失败: %v", err)
	}
	if got2 := s.GetConfig(); got2.APIKey != "sk-dir2" || got2.Provider != "dashscope" {
		t.Fatalf("新目录保存后读取异常: %+v", got2)
	}
	// 切回原目录应恢复原目录已保存配置
	s.UpdateStorageDir(dir1)
	if back := s.GetConfig(); back.APIKey != "sk-test-key" || back.Provider != "openai" {
		t.Fatalf("切回原目录后应恢复配置: %+v", back)
	}
	s.UpdateStorageDir(dir2)
	if again := s.GetConfig(); again.APIKey != "sk-dir2" || again.Provider != "dashscope" {
		t.Fatalf("切回新目录后应恢复配置: %+v", again)
	}
}

func TestTestConnectionAndExtractTextFromImage(t *testing.T) {
	empty := &Service{configPath: filepath.Join(t.TempDir(), "ai_config.json")}
	if _, err := empty.TestConnection(nil); err == nil {
		t.Fatal("TestConnection(nil) 应报错")
	}

	s := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": "收到"}}},
		})
	})
	cfg := s.GetConfig()
	msg, err := s.TestConnection(cfg)
	if err != nil {
		t.Fatalf("TestConnection 失败: %v", err)
	}
	if !strings.Contains(msg, "连接成功") || !strings.Contains(msg, "收到") {
		t.Fatalf("TestConnection 返回异常: %q", msg)
	}

	failSrv := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"boom"}}`))
	})
	if _, err := failSrv.TestConnection(failSrv.GetConfig()); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("TestConnection 服务端错误应返回错误，实际: %v", err)
	}

	noKey := &Service{
		configPath: filepath.Join(t.TempDir(), "ai_config.json"),
		config:     &Config{Enabled: true, Provider: "openai", URL: "http://127.0.0.1:1"},
	}
	if _, err := noKey.ExtractTextFromImage(""); err == nil || !strings.Contains(err.Error(), "截图数据不能为空") {
		t.Fatalf("空图片应报错，实际: %v", err)
	}
	if _, err := noKey.ExtractTextFromImage("aGVsbG8="); err == nil || !strings.Contains(err.Error(), "API Key") {
		t.Fatalf("未配置密钥应报错，实际: %v", err)
	}

	visionSrv := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload["messages"] == nil {
			t.Error("多模态请求缺少 messages")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": "  extracted text  "}}},
		})
	})
	text, err := visionSrv.ExtractTextFromImage("aGVsbG8=")
	if err != nil {
		t.Fatalf("ExtractTextFromImage 失败: %v", err)
	}
	if text != "extracted text" {
		t.Fatalf("ExtractTextFromImage 返回未去空白: %q", text)
	}
}

func TestPetAttributeWrappers(t *testing.T) {
	dir := t.TempDir()
	s := &Service{configPath: filepath.Join(dir, "ai_config.json"), config: DefaultConfig()}

	snap, err := s.GetPetAttributes()
	if err != nil {
		t.Fatalf("GetPetAttributes 失败: %v", err)
	}
	if snap.MoodLabel == "" || snap.Personality.Label == "" {
		t.Fatalf("宠物属性异常: %+v", snap)
	}
	if inter, err := s.InteractWithPet("feed"); err != nil || inter.Attributes == nil {
		t.Fatalf("InteractWithPet(feed) 失败: %+v err=%v", inter, err)
	}
	if _, err := s.InteractWithPet("not-an-action"); err == nil {
		t.Fatal("非法互动动作应报错")
	}

	// 提醒偏好校验
	if _, err := s.UpdatePetReminders(pet.ReminderPreferences{Enabled: true, QuietStart: 24}); err == nil {
		t.Fatal("非法安静时段应报错")
	}
	if _, err := s.UpdatePetReminders(pet.ReminderPreferences{Enabled: true, QuietStart: 0, QuietEnd: 0}); err != nil {
		t.Fatalf("UpdatePetReminders 失败: %v", err)
	}
	updated, err := s.UpdatePetReminders(pet.ReminderPreferences{Enabled: true, QuietStart: 0, QuietEnd: 0})
	if err != nil {
		t.Fatalf("UpdatePetReminders 二次调用失败: %v", err)
	}
	if updated.Reminders == nil || !updated.Reminders.Enabled || updated.Reminders.QuietStart != 0 || updated.Reminders.QuietEnd != 0 {
		t.Fatalf("提醒偏好未保存: %+v", updated.Reminders)
	}

	// 初始状态没有需求提醒
	if notice, err := s.ClaimPetNeed(); err != nil || notice != nil {
		t.Fatalf("ClaimPetNeed 初始应返回空: notice=%+v err=%v", notice, err)
	}

	// 生活事件：领取、错误响应、非法选项、跳过、冷却、开关
	claim, err := s.ClaimPetLifeEvent()
	if err != nil || claim == nil || claim.Attributes == nil {
		t.Fatalf("ClaimPetLifeEvent 失败: %+v err=%v", claim, err)
	}
	if claim.Event == nil {
		t.Fatal("关闭安静时段后应能领取到生活事件")
	}
	if !strings.HasPrefix(claim.Event.ID, "life-") || len(claim.Event.Choices) != 2 || claim.Event.Title == "" {
		t.Fatalf("生活事件结构异常: %+v", claim.Event)
	}
	if res, err := s.RespondPetLifeEvent("wrong-id", "x"); err != nil || res.Accepted || res.Message == "" {
		t.Fatalf("错误事件 ID 应返回未接受提示: %+v err=%v", res, err)
	}
	if _, err := s.RespondPetLifeEvent(claim.Event.ID, "invalid-choice"); err == nil {
		t.Fatal("非法选项应报错")
	}
	skipRes, err := s.RespondPetLifeEvent(claim.Event.ID, "skip")
	if err != nil || !skipRes.Accepted || skipRes.Attributes == nil {
		t.Fatalf("skip 响应失败: %+v err=%v", skipRes, err)
	}
	nextClaim, err := s.ClaimPetLifeEvent()
	if err != nil || nextClaim == nil || nextClaim.Event != nil {
		t.Fatalf("冷却期内不应再次触发事件: %+v err=%v", nextClaim, err)
	}
	disabled, err := s.SetPetLifeEventsEnabled(false)
	if err != nil || disabled.Life == nil || disabled.Life.Enabled {
		t.Fatalf("关闭生活事件失败: %+v err=%v", disabled, err)
	}
	if again, err := s.SetPetLifeEventsEnabled(false); err != nil || again.Life.Enabled {
		t.Fatalf("重复关闭应幂等: %+v err=%v", again, err)
	}
	enabled, err := s.SetPetLifeEventsEnabled(true)
	if err != nil || enabled.Life == nil || !enabled.Life.Enabled {
		t.Fatalf("开启生活事件失败: %+v err=%v", enabled, err)
	}

	prompt := s.petAttributesPrompt()
	if !strings.Contains(prompt, "宠物当前养成状态") || !strings.Contains(prompt, "性格") {
		t.Fatalf("petAttributesPrompt 输出异常: %s", prompt)
	}
}

func TestPetBehaviorFallbackAndParsing(t *testing.T) {
	s := &Service{configPath: filepath.Join(t.TempDir(), "ai_config.json"), config: &Config{Enabled: false}}
	night := s.DecidePetBehavior("night", "")
	if night.Action != "sleep" || night.Expression != "sleepy" || night.DurationMs != 3800 || night.Mood == "" {
		t.Fatalf("night 兜底意图异常: %+v", night)
	}
	poke := s.DecidePetBehavior("poke", "")
	if poke.Action != "shy" || poke.Expression != "shy" || poke.DurationMs != 3800 {
		t.Fatalf("poke 兜底意图异常: %+v", poke)
	}
	idle := s.DecidePetBehavior("idle", "")
	if idle.Action == "" || idle.Expression == "" || idle.Speech == "" || idle.DurationMs != 3800 {
		t.Fatalf("idle 兜底意图异常: %+v", idle)
	}

	// 开启但未开启自主行为 / 未配置密钥都应走兜底
	noAuto := &Service{configPath: s.configPath, config: &Config{Enabled: true, EnableAutonomousPet: false, Provider: "openai", APIKey: "x"}}
	if got := noAuto.DecidePetBehavior("working", ""); got.DurationMs != 3800 {
		t.Fatalf("未开启自主行为应走兜底: %+v", got)
	}
	noKey := &Service{configPath: s.configPath, config: &Config{Enabled: true, EnableAutonomousPet: true, Provider: "dashscope"}}
	if got := noKey.DecidePetBehavior("sedentary", ""); got.DurationMs != 3800 {
		t.Fatalf("未配置密钥应走兜底: %+v", got)
	}

	if got := s.parsePetIntent("not json"); got != nil {
		t.Fatalf("非法 JSON 应返回 nil: %+v", got)
	}
	got := s.parsePetIntent(`prefix {"action":"happy","expression":"surprised","speech":"你好呀"} suffix`)
	if got == nil || got.Action != "happy" || got.Expression != "surprised" || got.Speech != "你好呀" || got.Mood == "" || got.DurationMs <= 0 {
		t.Fatalf("parsePetIntent 正常解析异常: %+v", got)
	}
	got = s.parsePetIntent(`<think>reason</think>{"action":"not-exist","expression":"weird","speech":"  \"quoted\"  "}`)
	happyDef := petActions["happy"]
	if got == nil || got.Action != "happy" || got.Expression != happyDef.Expression || got.Speech != "quoted" || got.Mood != happyDef.Mood {
		t.Fatalf("parsePetIntent 回退解析异常: %+v (happyDef=%+v)", got, happyDef)
	}
	if got := s.parsePetIntent(`{"action":"happy","expression":"sleepy","speech":"` + strings.Repeat("长", 60) + `"}`); len([]rune(got.Speech)) > 40 {
		t.Fatalf("台词未按长度截断: %d", len([]rune(got.Speech)))
	}

	if petIntentDuration(petActionDefinition{}) != 4000 {
		t.Fatal("默认动作时长应为 4000ms")
	}
	if petIntentDuration(petActionDefinition{DurationMs: 2500}) != 2500 {
		t.Fatal("自定义动作时长应保留")
	}

	moodCases := map[string]string{
		"<think>害羞</think>你好": "happy",
		"谢谢你呀":                "shy",
		"别担心，慢慢来":             "normal",
		"有危险快当心":              "alert",
		"今天天气不错":              "happy",
	}
	for text, want := range moodCases {
		if got := inferMood(text); got != want {
			t.Errorf("inferMood(%q) = %q，期望 %q", text, got, want)
		}
	}
}

func TestDecidePetBehaviorWithModel(t *testing.T) {
	var captured map[string]any
	s := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		content := `{"action":"happy","expression":"happy","speech":"主人戳我啦，好开心~"}`
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": content}}},
		})
	})
	s.config.EnableAutonomousPet = true
	s.config.Model = "gpt-4o-mini"
	s.config.Temperature = 0.7

	intent := s.DecidePetBehavior("poke", strings.Repeat("背景", 800))
	if intent == nil || intent.Action != "happy" || intent.Expression != "happy" || intent.Speech == "" || intent.Mood == "" || intent.DurationMs <= 0 {
		t.Fatalf("模型决策意图异常: %+v", intent)
	}

	messages, _ := captured["messages"].([]any)
	if len(messages) < 2 {
		t.Fatalf("请求消息数量异常: %+v", captured)
	}
	systemMsg, _ := messages[0].(map[string]any)["content"].(string)
	userMsg, _ := messages[len(messages)-1].(map[string]any)["content"].(string)
	if !strings.Contains(systemMsg, "自主互动规则") || !strings.Contains(systemMsg, "宠物当前养成状态") || !strings.Contains(systemMsg, "可用动作") {
		t.Fatalf("系统提示词缺失关键约束: %s", systemMsg)
	}
	if !strings.Contains(userMsg, "补充相处信息") || !strings.Contains(userMsg, "戳") {
		t.Fatalf("用户提示词缺失情境信息: %s", userMsg)
	}
	if strings.Contains(userMsg, strings.Repeat("背景", 800)) {
		t.Fatal("补充相处信息应被截断")
	}

	// 模型返回非 JSON 内容时回落兜底
	badSrv := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": "not json"}}},
		})
	})
	badSrv.config.EnableAutonomousPet = true
	if got := badSrv.DecidePetBehavior("working", ""); got == nil || got.DurationMs != 3800 || got.Speech == "" {
		t.Fatalf("非法模型输出应回落兜底: %+v", got)
	}

	// 模型服务端错误时回落兜底
	errSrv := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":{"message":"upstream down"}}`))
	})
	errSrv.config.EnableAutonomousPet = true
	if got := errSrv.DecidePetBehavior("idle", ""); got == nil || got.DurationMs != 3800 || got.Speech == "" {
		t.Fatalf("模型错误应回落兜底: %+v", got)
	}
}

func TestSendChatRequestEmptyContent(t *testing.T) {
	s := &Service{configPath: filepath.Join(t.TempDir(), "ai_config.json"), config: DefaultConfig()}
	if _, err := s.sendChatRequest(context.Background(), s.GetConfig(), "   ", ""); err == nil {
		t.Fatal("空 prompt 与空图片应报错")
	}
}
