package ai

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPetIntentFollowsManifest(t *testing.T) {
	s := &Service{}
	for id, action := range petActions {
		t.Run(id, func(t *testing.T) {
			raw, _ := json.Marshal(map[string]string{"action": id, "speech": "收到啦", "expression": "invalid"})
			intent := s.parsePetIntent(string(raw))
			want := action
			if !action.Enabled || !action.AIEnabled {
				want = petActions["happy"]
			}
			if intent == nil || intent.Action != want.ID || intent.Mood != want.Mood || intent.Expression != want.Expression || intent.DurationMs <= 0 {
				t.Fatalf("unexpected intent: %+v; action: %+v", intent, want)
			}
		})
	}
}

func TestPetPromptExcludesUnavailablePoses(t *testing.T) {
	prompt := petActionPrompt()
	for id, action := range petActions {
		listed := strings.Contains(prompt, id+"="+action.Label)
		if listed != (action.Enabled && action.AIEnabled) {
			t.Fatalf("prompt availability differs for %s", id)
		}
	}
}

func TestUnknownPetIntentFallsBack(t *testing.T) {
	intent := (&Service{}).parsePetIntent(`{"action":"unknown","speech":"你好"}`)
	if intent == nil || intent.Action != "happy" {
		t.Fatalf("unexpected fallback: %+v", intent)
	}
}
