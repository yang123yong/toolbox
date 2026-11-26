package petcare

import (
	"context"
	"encoding/json"
	"strings"

	"toolbox/internal/pet"
	"toolbox/internal/tools"
	"toolbox/internal/userstore"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (*Tool) Info() tools.Info {
	return tools.Info{
		ID: "pet-care", Name: "宠物小窝", Description: "看看悠悠的心情与好感，喂食、玩耍和休息，一起慢慢成长",
		Category: tools.CatSystem, Icon: "paw", Order: 40, Runtime: tools.RuntimeBackend, Stage: tools.StageStable,
		Keywords: []string{"宠物", "悠悠", "心情", "好感", "养成", "喂食", "生活小事件", "日记", "pet", "宠物小屋", "小屋"},
		Tags:     []string{"桌宠", "陪伴"}, DocPath: "docs/宠物小窝使用说明.md",
	}
}

func (*Tool) Run(_ context.Context, payload string) (any, error) {
	var request struct {
		Action string `json:"action"`
	}
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &request); err != nil {
			return nil, err
		}
	}
	dir, err := userstore.Dir()
	if err != nil {
		dir = "."
	}
	service := pet.NewService(dir)
	if request.Action == "" {
		return service.Get()
	}
	return service.Interact(request.Action)
}
