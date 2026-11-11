package ai

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed companion_prompt.json
var companionPromptJSON []byte

type companionPromptSet struct {
	Default string `json:"default"`
	Legacy  string `json:"legacy"`
}

var companionPrompts = func() companionPromptSet {
	var prompts companionPromptSet
	if err := json.Unmarshal(companionPromptJSON, &prompts); err != nil {
		panic(err)
	}
	return prompts
}()

func migrateCompanionPrompt(prompt string) string {
	if strings.TrimSpace(prompt) == "" || strings.TrimSpace(prompt) == companionPrompts.Legacy {
		return companionPrompts.Default
	}
	return prompt
}
