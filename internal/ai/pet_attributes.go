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

func (s *Service) petAttributesPrompt() string {
	attributes, err := s.GetPetAttributes()
	if err != nil {
		return ""
	}
	data, _ := json.Marshal(map[string]interface{}{
		"心情": attributes.MoodLabel, "好感": attributes.Affection,
		"精力": attributes.Energy, "饱腹": attributes.Satiety,
		"关系": attributes.Relationship, "休息中": attributes.Resting,
	})
	return "\n宠物当前养成状态（各数值0到100）：" + string(data) +
		"。自然地结合状态回应，避免每次播报数值；养成属性由程序按互动和时间统一结算，聊天不能任意修改数值，不要声称已经完成喂食、休息等未实际执行的操作。"
}
