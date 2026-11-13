//go:build windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"
)

func TestPetIconLoading(t *testing.T) {
	if len(embeddedPetIcon) == 0 {
		t.Fatalf("embeddedPetIcon is empty")
	}

	tempPath := filepath.Join(os.TempDir(), "toolbox_pet_avatar_test.ico")
	defer os.Remove(tempPath)

	if err := os.WriteFile(tempPath, embeddedPetIcon, 0644); err != nil {
		t.Fatalf("failed to write pet icon temp file: %v", err)
	}

	pathPtr, err := syscall.UTF16PtrFromString(tempPath)
	if err != nil {
		t.Fatalf("failed to convert path to UTF16: %v", err)
	}

	hIconBig, _, errBig := procLoadImage.Call(
		0,
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(imageIcon),
		256,
		256,
		uintptr(lrLoadFromFile),
	)
	if hIconBig == 0 {
		t.Errorf("LoadImageW failed for 256x256 icon: %v", errBig)
	} else {
		t.Logf("Successfully loaded hIconBig: 0x%x", hIconBig)
	}

	hIconSmall, _, errSmall := procLoadImage.Call(
		0,
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(imageIcon),
		32,
		32,
		uintptr(lrLoadFromFile),
	)
	if hIconSmall == 0 {
		t.Errorf("LoadImageW failed for 32x32 icon: %v", errSmall)
	} else {
		t.Logf("Successfully loaded hIconSmall: 0x%x", hIconSmall)
	}
}

