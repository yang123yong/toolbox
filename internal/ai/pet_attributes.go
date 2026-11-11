package ai

import (
	"encoding/json"
	"path/filepath"

	"toolbox/internal/pet"
)

func (s *Service) GetPetAttributes() (*pet.Snapshot, error) {
	return pet.NewService(filepath.Dir(s.configPath)).Get()
}

func (s *Service) InteractWithPet(action string) (*pet.Interaction, error) {
	return pet.NewService(filepath.Dir(s.configPath)).Interact(action)
}

func (s *Service) ClaimPetNeed() (*pet.NeedNotice, error) {
	return pet.NewService(filepath.Dir(s.configPath)).ClaimNeed()
}

func (s *Service) UpdatePetReminders(prefs pet.ReminderPreferences) (*pet.Snapshot, error) {
	return pet.NewService(filepath.Dir(s.configPath)).UpdateReminders(prefs)
}

func (s *Service) ClaimPetLifeEvent() (*pet.LifeClaim, error) {
	return pet.NewService(filepath.Dir(s.configPath)).ClaimLifeEvent()
}

func (s *Service) RespondPetLifeEvent(id, choice string) (*pet.Interaction, error) {
	return pet.NewService(filepath.Dir(s.configPath)).RespondLifeEvent(id, choice)
}

func (s *Service) SetPetLifeEventsEnabled(enabled bool) (*pet.Snapshot, error) {
	return pet.NewService(filepath.Dir(s.configPath)).SetLifeEventsEnabled(enabled)
}

func (s *Service) petAttributesPrompt() string {
	attributes, err := s.GetPetAttributes()
	if err != nil {
		return ""
	}
	data, _ := json.Marshal(map[string]interface{}{
		"心情": attributes.MoodLabel, "好感": attributes.Affection,
		"精力": attributes.Energy, "饱腹": attributes.Satiety,
		"关系": attributes.Relationship, "休息中": attributes.Resting,
		"性格": attributes.Personality.Label, "性格特点": attributes.Personality.Description,
	})
	// Only a small number of factual milestones are attached to each request.
	diary := attributes.Growth.Diary
	if len(diary) > 3 {
		diary = diary[:3]
	}
	memories, _ := json.Marshal(diary)
	return "\n宠物当前养成状态（各数值0到100）：" + string(data) +
		"。最近成长日记：" + string(memories) +
		"。自然地结合状态和性格回应，可以偶尔提起真实的小回忆，不要每次播报数值或机械重复日记；养成属性由程序按互动和时间统一结算，聊天不能任意修改数值，不要声称已经完成喂食、休息等未实际执行的操作。"
}
