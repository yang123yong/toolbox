package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"
)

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
