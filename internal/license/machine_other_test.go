//go:build !windows

package license

import "testing"

func TestParseIOPlatformUUID(t *testing.T) {
	sample := `
+-o Root  <class IORegistryEntry, id 0x100000100, retain 31>
  |     "IOPlatformUUID" = "A1B2C3D4-E5F6-4789-ABCD-0123456789EF"
`
	got := parseIOPlatformUUID(sample)
	if got != "A1B2C3D4-E5F6-4789-ABCD-0123456789EF" {
		t.Fatalf("unexpected IOPlatformUUID: %q", got)
	}
}
