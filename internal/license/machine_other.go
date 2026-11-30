//go:build !windows

package license

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func getPlatformMachineGuid() string {
	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
		if err == nil {
			if uuid := parseIOPlatformUUID(string(out)); uuid != "" {
				return uuid
			}
		}
	}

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

func parseIOPlatformUUID(raw string) string {
	for _, line := range strings.Split(raw, "\n") {
		if !strings.Contains(line, "IOPlatformUUID") {
			continue
		}
		if eqIdx := strings.Index(line, "="); eqIdx != -1 {
			val := strings.TrimSpace(line[eqIdx+1:])
			val = strings.Trim(val, `"`)
			if val != "" {
				return val
			}
		}
	}
	return ""
}
