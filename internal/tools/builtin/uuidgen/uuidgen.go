// Package uuidgen 提供「UUID / GUID 生成器」工具模块：
//   - 支持 UUID v4（完全随机，最常用）
//   - 支持 UUID v7（Unix 毫秒时间戳有序排序，现代数据库推荐）
//   - 支持 UUID v1（时间戳 + MAC/随机节点）
//   - 支持 1~1000 批量生成
//   - 支持大写/小写、带/无连字符、带/无花括号等格式定制
package uuidgen

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"toolbox/internal/tools"
)

const ToolID = "uuid-gen"

const ActionGenerate = "generate"

type Payload struct {
	Action    string `json:"action"`
	Version   string `json:"version"`   // "v4" | "v7" | "v1"
	Count     int    `json:"count"`     // 1 ~ 1000
	Hyphens   bool   `json:"hyphens"`   // 是否包含连字符 '-'
	Uppercase bool   `json:"uppercase"` // 是否大写
	Braces    bool   `json:"braces"`    // 是否带花括号 '{...}'
}

type GenerateResult struct {
	Count int      `json:"count"`
	List  []string `json:"list"`
	Text  string   `json:"text"`
}

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "UUID 生成器",
		Description: "批量生成标准 UUID（v4 随机 / v7 时间排序 / v1 时间戳），支持大小写、连字符与花括号格式定制",
		Category:    tools.CatGenerator,
		Tags:        []string{"UUID", "GUID", "生成器", "随机数", "UUIDv4", "UUIDv7", "唯一ID"},
		Keywords: []string{
			"uuid", "guid", "v4", "v7", "v1", "random", "id", "生成器", "唯一标识", "雪花",
		},
		Icon:     "sparkle",
		Order:    10,
		DocPath:  "docs/UUID生成器使用说明.md",
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		Degraded: "纯本地高质量加密级随机数生成，离线可用",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	count := p.Count
	if count <= 0 {
		count = 5
	} else if count > 1000 {
		count = 1000
	}

	version := strings.ToLower(strings.TrimSpace(p.Version))
	if version == "" {
		version = "v4"
	}

	list := make([]string, 0, count)

	for i := 0; i < count; i++ {
		var u uuid.UUID
		var err error

		switch version {
		case "v7":
			u, err = uuid.NewV7()
		case "v1":
			u, err = uuid.NewUUID()
		default: // "v4"
			u = uuid.New()
		}

		if err != nil {
			u = uuid.New() // 降级为 v4
		}

		str := u.String()
		if !p.Hyphens {
			str = strings.ReplaceAll(str, "-", "")
		}
		if p.Uppercase {
			str = strings.ToUpper(str)
		} else {
			str = strings.ToLower(str)
		}
		if p.Braces {
			str = "{" + str + "}"
		}

		list = append(list, str)
	}

	return GenerateResult{
		Count: len(list),
		List:  list,
		Text:  strings.Join(list, "\n"),
	}, nil
}
