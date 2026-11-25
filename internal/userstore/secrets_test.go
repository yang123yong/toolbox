package userstore

import (
	"bytes"
	"testing"
)

func TestProtectAndUnprotectRoundTrip(t *testing.T) {
	t.Setenv("TOOLBOX_DATA_DIR", t.TempDir())

	secret := []byte(`[{"host":"10.0.0.1","password":"s3cr3t-password"}]`)
	protected, err := Protect(secret)
	if err != nil {
		t.Fatalf("Protect failed: %v", err)
	}
	if bytes.Contains(protected, []byte("s3cr3t-password")) {
		t.Fatal("protected blob contains plaintext secret")
	}

	plain, err := Unprotect(protected)
	if err != nil {
		t.Fatalf("Unprotect failed: %v", err)
	}
	if !bytes.Equal(plain, secret) {
		t.Fatalf("Unprotect mismatch: got %q, want %q", plain, secret)
	}

	tampered := append([]byte(nil), protected...)
	tampered[len(tampered)-1] ^= 0xff
	if _, err := Unprotect(tampered); err == nil {
		t.Fatal("expected tampered ciphertext to fail Unprotect")
	}
}
