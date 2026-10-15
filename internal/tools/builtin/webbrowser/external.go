// Package webbrowser external.go 提供调用宿主操作系统默认浏览器打开目标网页的功能
package webbrowser

import (
	"fmt"
	"os/exec"
	"strings"
)

// openExternal 打开系统默认浏览器。
func (t *Tool) openExternal(targetURL string) (any, error) {
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "https://" + targetURL
	}

	cmd := exec.Command("cmd", "/c", "start", targetURL)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("调用系统浏览器失败: %w", err)
	}
	return map[string]string{"url": targetURL}, nil
}
