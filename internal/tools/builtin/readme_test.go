package builtin

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"toolbox/internal/tools"
)

var (
	readmeToolIDRe = regexp.MustCompile("(?m)^\\|[^|]+\\|[^|]+\\|\\s*`([^`]+)`\\s*\\|")
	readmeLinkRe   = regexp.MustCompile(`\[[^\]]*\]\(([^)]+)\)`)
)

// TestReadmeToolsAndLinks 校验 README 内置工具表与后端注册结果一致，且本地文档链接有效，
// 防止新增/重命名工具后 README 漂移或出现死链。
func TestReadmeToolsAndLinks(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	data, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("读取 README.md 失败: %v", err)
	}
	text := string(data)

	r := tools.NewRegistry()
	RegisterAll(r)
	registered := make(map[string]bool)
	for _, info := range r.List() {
		registered[info.ID] = true
	}

	documented := make(map[string]bool)
	for _, m := range readmeToolIDRe.FindAllStringSubmatch(text, -1) {
		documented[m[1]] = true
	}
	var missing, extra []string
	for id := range registered {
		if !documented[id] {
			missing = append(missing, id)
		}
	}
	for id := range documented {
		if !registered[id] {
			extra = append(extra, id)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing) > 0 {
		t.Errorf("README 工具表缺少已注册工具: %v", missing)
	}
	if len(extra) > 0 {
		t.Errorf("README 工具表包含未注册工具: %v", extra)
	}

	for _, m := range readmeLinkRe.FindAllStringSubmatch(text, -1) {
		link := strings.TrimSpace(m[1])
		if link == "" || strings.HasPrefix(link, "#") ||
			strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") ||
			strings.HasPrefix(link, "mailto:") {
			continue
		}
		target := strings.SplitN(link, "#", 2)[0]
		if target == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(target))); err != nil {
			t.Errorf("README 本地链接失效: %s (%v)", link, err)
		}
	}
}
