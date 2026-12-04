//go:build !windows

package main

import (
	"os/exec"
	"syscall"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func detachPetProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
}

type PetWindowRect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// GetPetPosition 获取桌宠窗口当前在屏幕上的坐标与尺寸（跨平台实现）
func (a *App) GetPetPosition() *PetWindowRect {
	if a.ctx == nil {
		return nil
	}
	x, y := wailsRuntime.WindowGetPosition(a.ctx)
	w, h := wailsRuntime.WindowGetSize(a.ctx)
	return &PetWindowRect{
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
	}
}

// SetPetPosition 设置桌宠窗口屏幕坐标（跨平台实现）
func (a *App) SetPetPosition(x, y int) bool {
	if a.ctx == nil {
		return false
	}
	wailsRuntime.WindowSetPosition(a.ctx, x, y)
	return true
}

// GetScreenWorkArea 获取当前屏幕工作区（排除任务栏/Dock栏的可用尺寸）
func (a *App) GetScreenWorkArea() *PetWindowRect {
	if a.ctx == nil {
		return nil
	}
	screens, err := wailsRuntime.ScreenGetAll(a.ctx)
	if err == nil && len(screens) > 0 {
		for _, s := range screens {
			if s.IsCurrent {
				w, h := s.Size.Width, s.Size.Height
				if w == 0 || h == 0 {
					w, h = s.Width, s.Height
				}
				return &PetWindowRect{
					X:      0,
					Y:      0,
					Width:  w,
					Height: h,
				}
			}
		}
		s := screens[0]
		w, h := s.Size.Width, s.Size.Height
		if w == 0 || h == 0 {
			w, h = s.Width, s.Height
		}
		return &PetWindowRect{
			X:      0,
			Y:      0,
			Width:  w,
			Height: h,
		}
	}
	return nil
}

// SetMouseThrough 鼠标穿透（非 Windows 平台暂时不开启）
func (a *App) SetMouseThrough(enable bool) bool {
	return false
}

// RemovePetBorder 移除桌宠边框
func (a *App) RemovePetBorder() bool {
	return true
}

// MovePetDelta 平移移动桌宠（供前端鼠标拖动调用）
func (a *App) MovePetDelta(dx, dy int) bool {
	if a.ctx == nil {
		return false
	}
	x, y := wailsRuntime.WindowGetPosition(a.ctx)
	wailsRuntime.WindowSetPosition(a.ctx, x+dx, y+dy)
	return true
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

func SetMainWindowIcon() bool {
	return false
}

func (a *App) SetPetIcon() bool {
	return false
}
