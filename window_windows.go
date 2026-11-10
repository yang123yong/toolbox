//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32                    = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWin      = user32.NewProc("GetForegroundWindow")
	procGetWindowLongPtr      = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtr      = user32.NewProc("SetWindowLongPtrW")
	procFindWindow            = user32.NewProc("FindWindowW")
	procGetWindowRect         = user32.NewProc("GetWindowRect")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procShowWindow            = user32.NewProc("ShowWindow")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procIsIconic              = user32.NewProc("IsIconic")
	procSystemParametersInfo  = user32.NewProc("SystemParametersInfoW")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	dwmapi                    = syscall.NewLazyDLL("dwmapi.dll")
	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	gwlExStyle       = uintptr(0xFFFFFFEC) // -20 in 32-bit two's complement
	wsExTransparent  = 0x00000020
	wsExLayered      = 0x00080000
	dwmwaBorderColor = 34
	dwmwaCornerPref  = 33
	dwmwaColorNone   = 0xFFFFFFFE
	swpNoSize        = 0x0001
	swpNoZOrder      = 0x0004
	swpNoActivate    = 0x0010
	swRestore        = 9
	swShow           = 5
)

type RECT struct {
	Left, Top, Right, Bottom int32
}

func findPetHwnd() uintptr {
	names := []string{"YHY Desktop Pet", "Toolbox - Desktop Pet", "Toolbox 工具箱"}
	for _, name := range names {
		p, err := syscall.UTF16PtrFromString(name)
		if err == nil {
			h, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(p)))
			if h != 0 {
				return h
			}
		}
	}
	h, _, _ := procGetForegroundWin.Call()
	return h
}

// RemoveWindowBorder 消除 Windows 11/10 DWM 窗口外边框
func RemoveWindowBorder(title string) bool {
	hwnd := findPetHwnd()
	if hwnd == 0 {
		return false
	}

	// 1. 设置 DWM 边框颜色为 COLOR_NONE (彻底杜绝任何原生白边)
	color := uint32(dwmwaColorNone)
	procDwmSetWindowAttribute.Call(hwnd, uintptr(dwmwaBorderColor), uintptr(unsafe.Pointer(&color)), 4)

	// 2. 取消 Windows 11 默认圆角剪裁，防止边缘伪影
	cornerNone := uint32(1) // DWMWCP_DONOTROUND
	procDwmSetWindowAttribute.Call(hwnd, uintptr(dwmwaCornerPref), uintptr(unsafe.Pointer(&cornerNone)), 4)

	return true
}

// PetWindowRect 描述桌宠窗口或工作区的矩形坐标
type PetWindowRect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// GetPetPosition 获取桌宠窗口当前的物理屏幕位置与尺寸
func (a *App) GetPetPosition() *PetWindowRect {
	hwnd := findPetHwnd()
	if hwnd == 0 {
		return nil
	}
	var rect RECT
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	if ret == 0 {
		return nil
	}
	return &PetWindowRect{
		X:      int(rect.Left),
		Y:      int(rect.Top),
		Width:  int(rect.Right - rect.Left),
		Height: int(rect.Bottom - rect.Top),
	}
}

// SetPetPosition 精确设置桌宠窗口的物理屏幕坐标，杜绝白边闪烁
func (a *App) SetPetPosition(x, y int) bool {
	hwnd := findPetHwnd()
	if hwnd == 0 {
		return false
	}
	r, _, _ := procSetWindowPos.Call(
		hwnd,
		0,
		uintptr(int32(x)),
		uintptr(int32(y)),
		0,
		0,
		swpNoSize|swpNoZOrder|swpNoActivate,
	)
	return r != 0
}

// GetScreenWorkArea 获取主屏幕可用工作区尺寸（已剔除任务栏）
func (a *App) GetScreenWorkArea() *PetWindowRect {
	var rect RECT
	spiGetWorkArea := uintptr(0x0030)
	ret, _, _ := procSystemParametersInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&rect)), 0)
	if ret == 0 {
		return nil
	}
	return &PetWindowRect{
		X:      int(rect.Left),
		Y:      int(rect.Top),
		Width:  int(rect.Right - rect.Left),
		Height: int(rect.Bottom - rect.Top),
	}
}

// MovePetDelta 供前端拖拽直接平移 Win32 窗口，杜绝 WM_NCLBUTTONDOWN 引起的系统拖拽边框
func (a *App) MovePetDelta(dx, dy int) bool {
	hwnd := findPetHwnd()
	if hwnd == 0 {
		return false
	}
	var rect RECT
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	if ret == 0 {
		return false
	}
	newX := rect.Left + int32(dx)
	newY := rect.Top + int32(dy)
	r, _, _ := procSetWindowPos.Call(
		hwnd,
		0,
		uintptr(newX),
		uintptr(newY),
		0,
		0,
		swpNoSize|swpNoZOrder|swpNoActivate,
	)
	return r != 0
}

// SetWindowPassThroughByTitle 设置指定窗口标题的鼠标穿透状态
func SetWindowPassThroughByTitle(title string, enable bool) bool {
	hwnd := findPetHwnd()
	if hwnd == 0 {
		return false
	}

	ret, _, _ := procGetWindowLongPtr.Call(hwnd, gwlExStyle)
	style := int(ret)
	if enable {
		style |= wsExTransparent | wsExLayered
	} else {
		style &^= wsExTransparent
	}
	r, _, _ := procSetWindowLongPtr.Call(hwnd, gwlExStyle, uintptr(style))
	return r != 0
}

// SetMouseThrough 前端调用的鼠标穿透接口
func (a *App) SetMouseThrough(enable bool) bool {
	return SetWindowPassThroughByTitle("YHY Desktop Pet", enable)
}

// RemovePetBorder 消除桌宠窗口在 Windows 上的外框与拖拽高亮白边
func (a *App) RemovePetBorder() bool {
	return RemoveWindowBorder("YHY Desktop Pet")
}

// ActivateWindowByTitle 激活指定标题的已有窗口（若最小化则恢复，并置于前台），成功返回 true
func ActivateWindowByTitle(title string) bool {
	titlePtr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return false
	}
	hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return false
	}
	// 若窗口处于最小化，先恢复窗口
	ret, _, _ := procIsIconic.Call(hwnd)
	if ret != 0 {
		procShowWindow.Call(hwnd, swRestore)
	} else {
		procShowWindow.Call(hwnd, swShow)
	}
	procSetForegroundWindow.Call(hwnd)
	return true
}

// IsToolboxActive 检测工具箱主窗口是否处于打开且处于非最小化、可见状态
func (a *App) IsToolboxActive() bool {
	titlePtr, err := syscall.UTF16PtrFromString("Toolbox 工具箱")
	if err != nil {
		return false
	}
	hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return false
	}
	// 检查是否处于最小化状态
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		return false
	}
	// 检查窗口是否处于可见状态
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	if vis == 0 {
		return false
	}
	return true
}
