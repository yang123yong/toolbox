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

// TestReadmeToolsAndLinks 校验 README 内置工具表与后端注册结果一致，每个工具都配置了存在的使用说明，
// 且本地文档链接有效，防止新增/重命名工具后 README 漂移或出现死链。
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
	var registeredOrder []string
	docPaths := make(map[string]string)
	for _, info := range r.List() {
		registered[info.ID] = true
		registeredOrder = append(registeredOrder, info.ID)
		docPaths[info.ID] = info.DocPath
		if strings.TrimSpace(info.DocPath) == "" {
			t.Errorf("工具 %s 未配置 Info.DocPath（工具页将无法显示使用说明入口）", info.ID)
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(info.DocPath))); err != nil {
			t.Errorf("工具 %s 的 DocPath 文档不存在: %s (%v)", info.ID, info.DocPath, err)
		}
	}

	documented := make(map[string]bool)
	var documentedOrder []string
	for _, line := range strings.Split(text, "\n") {
		m := readmeToolIDRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		id := m[1]
		documented[id] = true
		documentedOrder = append(documentedOrder, id)
		if want := docPaths[id]; want != "" {
			lm := readmeLinkRe.FindStringSubmatch(line)
			if lm == nil {
				t.Errorf("README 工具 %s 缺少文档链接（应为 %s）", id, want)
			} else if got := strings.TrimSpace(lm[1]); got != want {
				t.Errorf("README 工具 %s 的文档链接为 %s，与 Info.DocPath(%s) 不一致", id, got, want)
			}
		}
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
	if len(missing) == 0 && len(extra) == 0 &&
		strings.Join(documentedOrder, ",") != strings.Join(registeredOrder, ",") {
		t.Errorf("README 工具表顺序与注册中心排序不一致\nREADME: %v\n注册中心: %v", documentedOrder, registeredOrder)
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
