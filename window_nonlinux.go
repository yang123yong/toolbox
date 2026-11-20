//go:build !linux

package main

func setupLinuxPetTransparency() {}

// ForceRedrawPetWindow 非 Linux 平台空实现
func (a *App) ForceRedrawPetWindow() bool {
	return true
}
