//go:build !windows

package main

type PetWindowRect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (a *App) GetPetPosition() *PetWindowRect {
	return nil
}

func (a *App) SetPetPosition(x, y int) bool {
	return false
}

func (a *App) GetScreenWorkArea() *PetWindowRect {
	return nil
}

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

func (a *App) IsToolboxActive() bool {
	return false
}

func SetPetAppIdentity() {}

func SetPetWindowIcon() bool {
	return false
}

func (a *App) SetPetIcon() bool {
	return false
}
