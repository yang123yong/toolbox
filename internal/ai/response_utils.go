package ai

import (
	"regexp"
	"strings"
)

var thinkRegex = regexp.MustCompile(`(?s)<think>.*?</think>`)

func stripThinkTags(content string) string {
	cleaned := thinkRegex.ReplaceAllString(content, "")
	if index := strings.Index(cleaned, "<think>"); index >= 0 {
		cleaned = cleaned[:index]
	}
	return strings.TrimSpace(cleaned)
}

func inferMood(content string) string {
	text := stripThinkTags(content)
	for _, word := range []string{"害羞", "谢谢", "喜欢", "摸摸头", "抱抱"} {
		if strings.Contains(text, word) {
			return "shy"
		}
	}
	for _, word := range []string{"担心", "难过", "累了", "慢慢来", "陪着你"} {
		if strings.Contains(text, word) {
			return "normal"
		}
	}
	for _, word := range []string{"危险", "紧急", "当心"} {
		if strings.Contains(text, word) {
			return "alert"
		}
	}
	return "happy"
}
