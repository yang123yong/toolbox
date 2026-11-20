//go:build !windows

package license

import (
	"os"
	"strings"
)

func getPlatformMachineGuid() string {
	// 在 Linux/Unix 上尝试读取标准 machine-id
	for _, p := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
		if data, err := os.ReadFile(p); err == nil {
			trimmed := strings.TrimSpace(string(data))
			if trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}
