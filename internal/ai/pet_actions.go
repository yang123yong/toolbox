package ai

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed pet_actions.json
var petActionsJSON []byte

type petActionDefinition struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Mood       string `json:"mood"`
	Expression string `json:"expression"`
	DurationMs int    `json:"durationMs"`
	AIEnabled  bool   `json:"aiEnabled"`
	Enabled    bool   `json:"enabled"`
}

var petActions = loadPetActions()

func loadPetActions() map[string]petActionDefinition {
	var definitions []petActionDefinition
	if err := json.Unmarshal(petActionsJSON, &definitions); err != nil {
		panic("invalid pet action manifest: " + err.Error())
	}
	actions := make(map[string]petActionDefinition, len(definitions))
	for _, action := range definitions {
		if action.ID == "" || actions[action.ID].ID != "" {
			panic("empty or duplicate pet action ID")
		}
		actions[action.ID] = action
	}
	return actions
}

func petActionPrompt() string {
	var definitions []petActionDefinition
	_ = json.Unmarshal(petActionsJSON, &definitions)
	var names, descriptions []string
	for _, action := range definitions {
		if action.AIEnabled && action.Enabled {
			names = append(names, action.ID)
			descriptions = append(descriptions, action.ID+"="+action.Label)
		}
	}
	return "可用动作：" + strings.Join(descriptions, "，") + "。" +
		"根据可用动作的中文含义选择符合情境的动作，不得使用清单以外的动作。" +
		"必须输出严格的单行纯JSON对象：{\"action\":\"" + strings.Join(names, "|") +
		"\",\"expression\":\"normal|happy|shy|surprised|sleepy\",\"speech\":\"台词内容\"}。"
}
