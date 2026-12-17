package main

import (
	"toolbox/internal/ai"
	"toolbox/internal/pet"
)

// GetAIConfig 获取大模型全局配置
func (a *App) GetAIConfig() *ai.Config {
	return a.aiService.GetConfig()
}

// SaveAIConfig 保存大模型全局配置到磁盘
func (a *App) SaveAIConfig(cfg *ai.Config) error {
	return a.aiService.SaveConfig(cfg)
}

// TestAIConnection 测试当前或新配置的连通性
func (a *App) TestAIConnection(cfg *ai.Config) (string, error) {
	return a.aiService.TestConnection(cfg)
}

// AskAI 发送用户提示词与可选的 Base64 图片，获取大模型智能回复与情绪联动
func (a *App) AskAI(prompt string, imageBase64 string) (*ai.Response, error) {
	return a.aiService.Chat(prompt, imageBase64)
}

// AskPetAI attaches actual pet state to the companion conversation.
func (a *App) AskPetAI(prompt, imageBase64, petContext string) (*ai.Response, error) {
	return a.aiService.ChatWithContext(prompt, imageBase64, petContext)
}

// RecognizeScreenshotWithAI 调用已配置的多模态大模型对截图做高精度文字提取（不写入桌宠记忆）。
func (a *App) RecognizeScreenshotWithAI(imageBase64 string) (string, error) {
	return a.aiService.ExtractTextFromImage(imageBase64)
}

func (a *App) GetPetMemory() (*ai.PetMemory, error)       { return a.aiService.GetPetMemory() }
func (a *App) SavePetProfile(profile ai.PetProfile) error { return a.aiService.SavePetProfile(profile) }
func (a *App) ClearPetMemory(forgetProfile bool) error {
	return a.aiService.ClearPetMemory(forgetProfile)
}

// GetPetAttributes reads the shared pet save used by every window.
func (a *App) GetPetAttributes() (*pet.Snapshot, error) {
	return a.aiService.GetPetAttributes()
}

func (a *App) InteractWithPet(action string) (*pet.Interaction, error) {
	return a.aiService.InteractWithPet(action)
}

func (a *App) ClaimPetNeed() (*pet.NeedNotice, error) {
	return a.aiService.ClaimPetNeed()
}

func (a *App) UpdatePetReminders(prefs pet.ReminderPreferences) (*pet.Snapshot, error) {
	return a.aiService.UpdatePetReminders(prefs)
}

func (a *App) ClaimPetLifeEvent() (*pet.LifeClaim, error) {
	return a.aiService.ClaimPetLifeEvent()
}

func (a *App) RespondPetLifeEvent(id, choice string) (*pet.Interaction, error) {
	return a.aiService.RespondPetLifeEvent(id, choice)
}

func (a *App) SetPetLifeEventsEnabled(enabled bool) (*pet.Snapshot, error) {
	return a.aiService.SetPetLifeEventsEnabled(enabled)
}

// DecidePetBehavior 根据当前系统与桌面情境，调用大模型决策下发桌宠的自主自言自语与动作
func (a *App) DecidePetBehavior(triggerReason string, extraContext string) *ai.PetBehaviorIntent {
	return a.aiService.DecidePetBehavior(triggerReason, extraContext)
}
