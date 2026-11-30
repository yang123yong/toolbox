//go:build windows

package sysinfo

import "testing"

func TestNormalizeWindowsProductName(t *testing.T) {
	if got := normalizeWindowsProductName("Windows 10 Pro", "22631"); got != "Windows 11 Pro" {
		t.Fatalf("expected Windows 11 Pro normalization, got %q", got)
	}
}
