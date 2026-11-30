//go:build !windows

package lanipscan

import (
	"os/exec"
	"strings"
)

func sendARPWin(ipStr string) (string, bool, int64) {
	return "", false, -1
}

func lookupUnixARPMac(ipStr string) string {
	out, err := exec.Command("arp", "-n", ipStr).Output()
	if err != nil {
		return ""
	}
	return parseUnixARPOutput(string(out), ipStr)
}

func parseUnixARPOutput(raw, ipStr string) string {
	for _, line := range strings.Split(raw, "\n") {
		if !strings.Contains(line, ipStr) {
			continue
		}
		fields := strings.Fields(line)
		for i, f := range fields {
			if f == "at" && i+1 < len(fields) {
				mac := strings.ToUpper(strings.TrimSpace(fields[i+1]))
				if strings.Contains(mac, ":") && !strings.Contains(mac, "INCOMPLETE") {
					return normalizeMACColon(mac)
				}
			}
			if strings.Count(f, ":") == 5 {
				return normalizeMACColon(strings.ToUpper(f))
			}
		}
	}
	return ""
}

func normalizeMACColon(mac string) string {
	parts := strings.Split(mac, ":")
	for i, p := range parts {
		if len(p) == 1 {
			parts[i] = "0" + p
		}
	}
	return strings.Join(parts, ":")
}
