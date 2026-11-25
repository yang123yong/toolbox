// Package webbrowser external.go 提供调用宿主操作系统默认浏览器打开目标网页的功能
package webbrowser

import (
	"fmt"
	"net/url"
	"os/exec"
	"strings"
)

// openExternal 打开系统默认浏览器。
func (t *Tool) openExternal(targetURL string) (any, error) {
	u := strings.TrimSpace(targetURL)
	if u == "" {
		return nil, fmt.Errorf("目标网址不能为空")
	}
	lower := strings.ToLower(u)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		u = "https://" + u
	}
	parsed, err := url.Parse(u)
	if err != nil || parsed.Host == "" || (strings.ToLower(parsed.Scheme) != "http" && strings.ToLower(parsed.Scheme) != "https") {
		return nil, fmt.Errorf("无效的目标网址: %s", targetURL)
	}

	cmd := exec.Command("cmd", "/c", "start", "", parsed.String())
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("调用系统浏览器失败: %w", err)
	}
	return map[string]string{"url": parsed.String()}, nil
}
