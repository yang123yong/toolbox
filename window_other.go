//go:build !windows

package main

func (a *App) SetMouseThrough(enable bool) bool {
	return false
}

func (a *App) RemovePetBorder() bool {
	return false
}

func (a *App) MovePetDelta(dx, dy int) bool {
	return false
}

func ActivateWindowByTitle(title string) bool {
	return false
}
