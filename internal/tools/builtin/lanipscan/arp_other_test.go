//go:build !windows

package lanipscan

import "testing"

func TestParseUnixARPOutput(t *testing.T) {
	sample := `? (192.168.1.1) at 4:d4:c4:ab:12:9f on en0 ifscope [ethernet]`
	got := parseUnixARPOutput(sample, "192.168.1.1")
	if got != "04:D4:C4:AB:12:9F" {
		t.Fatalf("unexpected normalized MAC: %q", got)
	}
}
