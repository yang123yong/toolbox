package ai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testMemoryService(t *testing.T, provider string, handler http.HandlerFunc) *Service {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &Service{
		configPath: filepath.Join(t.TempDir(), "ai_config.json"),
		config:     &Config{Enabled: true, Provider: provider, APIKey: "test-key", URL: server.URL, SystemPrompt: companionPrompts.Default},
		httpClient: server.Client(),
	}
}

func writeTestReply(w http.ResponseWriter, provider string) {
	w.Header().Set("Content-Type", "application/json")
	if provider == "dashscope" {
		_, _ = w.Write([]byte(`{"output":{"choices":[{"message":{"content":[{"text":"<think>private reasoning</think>悠悠陪你玩。"}]}}]}}`))
	} else {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"<think>private reasoning</think>悠悠陪你玩。"}}]}`))
	}
}

func TestConversationHistoryBothProviders(t *testing.T) {
	for _, provider := range []string{"openai", "dashscope"} {
		t.Run(provider, func(t *testing.T) {
			payloads := make(chan map[string]interface{}, 2)
			s := testMemoryService(t, provider, func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]interface{}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				payloads <- payload
				writeTestReply(w, provider)
			})
			if err := s.SavePetProfile(PetProfile{Nickname: "小鱼", Preferences: "喜欢安静陪伴"}); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ChatWithContext("我喜欢草莓", "data:image/png;base64,IMAGE-SECRET", `{"animation":"idle"}`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Chat("我刚刚说喜欢什么？", ""); err != nil {
				t.Fatal(err)
			}
			<-payloads
			payload := <-payloads
			if provider == "dashscope" {
				payload = payload["input"].(map[string]interface{})
			}
			messages := payload["messages"].([]interface{})
			if len(messages) != 4 {
				t.Fatalf("want system + previous turn + user, got %d messages", len(messages))
			}
			for index, role := range []string{"system", "user", "assistant", "user"} {
				if messages[index].(map[string]interface{})["role"] != role {
					t.Fatalf("wrong role at %d", index)
				}
			}
			data, _ := json.Marshal(messages)
			if !strings.Contains(string(data), "草莓") || !strings.Contains(string(data), "小鱼") {
				t.Fatal("missing conversation or profile")
			}
			if strings.Contains(string(data), "IMAGE-SECRET") || strings.Contains(string(data), "private reasoning") {
				t.Fatal("raw image or reasoning leaked into next request")
			}
			memory, err := s.GetPetMemory()
			if err != nil || len(memory.Messages) != 4 {
				t.Fatalf("memory: %+v, %v", memory, err)
			}
			reloaded := &Service{configPath: s.configPath}
			memory, err = reloaded.GetPetMemory()
			if err != nil || memory.Profile.Nickname != "小鱼" || len(memory.Messages) != 4 {
				t.Fatalf("memory did not survive restart: %+v %v", memory, err)
			}
		})
	}
}

func TestMemoryBoundsAndClearing(t *testing.T) {
	s := &Service{configPath: filepath.Join(t.TempDir(), "ai_config.json")}
	memory := PetMemory{Profile: PetProfile{Nickname: "小鱼"}}
	for i := 0; i < 100; i++ {
		memory.Messages = append(memory.Messages, ChatMessage{"user", strings.Repeat("喵", 500)}, ChatMessage{"assistant", "好呀"})
		compactMemory(&memory)
	}
	if len(memory.Messages) != maxRecentMessages || len([]rune(memory.Summary)) > 1600 || memory.Summary == "" {
		t.Fatal("unbounded or missing memory")
	}
	if err := s.writeMemoryLocked(memory); err != nil {
		t.Fatal(err)
	}
	if err := s.ClearPetMemory(false); err != nil {
		t.Fatal(err)
	}
	saved, err := s.GetPetMemory()
	if err != nil || saved.Summary != "" || len(saved.Messages) != 0 || saved.Profile.Nickname != "小鱼" {
		t.Fatalf("wrong conversation clear: %+v %v", saved, err)
	}
	if err := s.ClearPetMemory(true); err != nil {
		t.Fatal(err)
	}
	saved, err = s.GetPetMemory()
	if err != nil || saved.Profile.Nickname != "" {
		t.Fatal("forget all retained profile")
	}
}

func TestClearingDuringRequestDiscardsLateResponse(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	s := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		writeTestReply(w, "openai")
	})
	done := make(chan error, 1)
	go func() { _, err := s.Chat("陪我玩", ""); done <- err }()
	<-started
	err := s.ClearPetMemory(true)
	close(release)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Fatal("late response accepted after reset")
	}
	memory, err := s.GetPetMemory()
	if err != nil || len(memory.Messages) != 0 {
		t.Fatal("cleared conversation resurrected")
	}
}

func TestProfileEditDuringRequestSurvives(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	s := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		writeTestReply(w, "openai")
	})
	done := make(chan error, 1)
	go func() { _, err := s.Chat("陪我玩", ""); done <- err }()
	<-started
	err := s.SavePetProfile(PetProfile{Nickname: "新称呼"})
	close(release)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	memory, err := s.GetPetMemory()
	if err != nil || memory.Profile.Nickname != "新称呼" {
		t.Fatal("profile overwritten by late response")
	}
}

func TestFailedRequestsAndCorruptMemory(t *testing.T) {
	s := testMemoryService(t, "openai", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadGateway) })
	if _, err := s.Chat("你好", ""); err == nil {
		t.Fatal("expected request error")
	}
	memory, err := s.GetPetMemory()
	if err != nil || len(memory.Messages) != 0 {
		t.Fatal("failed request stored a turn")
	}
	path := filepath.Join(filepath.Dir(s.configPath), "pet_memory.json")
	if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetPetMemory(); err == nil {
		t.Fatal("corrupt memory silently ignored")
	}
	if err := s.ClearPetMemory(true); err != nil {
		t.Fatal(err)
	}
}

func TestCompanionPromptMigration(t *testing.T) {
	if migrateCompanionPrompt(companionPrompts.Legacy) != companionPrompts.Default {
		t.Fatal("legacy prompt not migrated")
	}
	if migrateCompanionPrompt("我是自定义宠物") != "我是自定义宠物" {
		t.Fatal("custom persona overwritten")
	}
	if DefaultConfig().SystemPrompt != companionPrompts.Default {
		t.Fatal("default mismatch")
	}
}
