//go:build windows

package main

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

//go:embed build/windows/pet_icon.ico
var embeddedPetIcon []byte

//go:embed build/windows/icon.ico
var embeddedAppIcon []byte

var (
	kernel32                                    = syscall.NewLazyDLL("kernel32.dll")
	procGetCurrentProcessId                     = kernel32.NewProc("GetCurrentProcessId")
	user32                                      = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWin                        = user32.NewProc("GetForegroundWindow")
	procGetWindowLongPtr                        = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtr                        = user32.NewProc("SetWindowLongPtrW")
	procFindWindow                              = user32.NewProc("FindWindowW")
	procEnumWindows                             = user32.NewProc("EnumWindows")
	procGetWindowThreadProcessId                = user32.NewProc("GetWindowThreadProcessId")
	procGetWindow                               = user32.NewProc("GetWindow")
	procGetClassName                            = user32.NewProc("GetClassNameW")
	procGetWindowRect                           = user32.NewProc("GetWindowRect")
	procSetWindowPos                            = user32.NewProc("SetWindowPos")
	procShowWindow                              = user32.NewProc("ShowWindow")
	procSetForegroundWindow                     = user32.NewProc("SetForegroundWindow")
	procIsIconic                                = user32.NewProc("IsIconic")
	procSystemParametersInfo                    = user32.NewProc("SystemParametersInfoW")
	procIsWindowVisible                         = user32.NewProc("IsWindowVisible")
	procSendMessage                             = user32.NewProc("SendMessageW")
	procLoadImage                               = user32.NewProc("LoadImageW")
	procSetClassLongPtr                         = user32.NewProc("SetClassLongPtrW")
	shell32                                     = syscall.NewLazyDLL("shell32.dll")
	procSetCurrentProcessExplicitAppUserModelID = shell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
	dwmapi                                      = syscall.NewLazyDLL("dwmapi.dll")
	procDwmSetWindowAttribute                   = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	gwlExStyle       = uintptr(0xFFFFFFEC) // -20 in 32-bit two's complement
	wsExTransparent  = 0x00000020
	wsExLayered      = 0x00080000
	dwmwaBorderColor = 34
	dwmwaCornerPref  = 33
	dwmwaColorNone   = 0xFFFFFFFE
	swpNoSize        = 0x0001
	swpNoMove        = 0x0002
	swpNoZOrder      = 0x0004
	swpNoActivate    = 0x0010
	swpFrameChanged  = 0x0020
	swRestore        = 9
	swShow           = 5
	wmSetIcon        = 0x0080
	iconSmall        = 0
	iconBig          = 1
	imageIcon        = 1
	lrLoadFromFile   = 0x00000010
	gclpHIcon        = uintptr(0xFFFFFFF2) // -14
	gclpHIconSm      = uintptr(0xFFFFFFDE) // -34
	gwOwner          = 4
)

type RECT struct {
	Left, Top, Right, Bottom int32
}

func findPetHwnd() uintptr {
	names := []string{"Desktop Pet", "Toolbox - Desktop Pet", "Toolbox 工具箱"}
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
	return SetWindowPassThroughByTitle("Desktop Pet", enable)
}

// SetPetAppIdentity 设置桌宠独立的 AppUserModelID，使 Windows 任务栏将其作为独立实体显示并使用独立图标
func SetPetAppIdentity() {
	appID, err := syscall.UTF16PtrFromString("Toolbox.DesktopPet")
	if err == nil {
		procSetCurrentProcessExplicitAppUserModelID.Call(uintptr(unsafe.Pointer(appID)))
	}
}

// findCurrentProcessMainHwnd 按当前进程 PID 查找顶层 Wails 主窗口句柄。
// 说明：Wails v2 初始化窗体时仅发送了 WM_SETICON(ICON_SMALL)，未设置 ICON_BIG 与类大图标，
// 因此需要精准定位本进程顶层窗口（兼容主窗口与各独立子工具窗口标题）补全大小图标。
func findCurrentProcessMainHwnd() uintptr {
	curPID, _, _ := procGetCurrentProcessId.Call()
	var fallbackHwnd uintptr
	var matchedHwnd uintptr

	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if uintptr(pid) != curPID {
			return 1
		}
		owner, _, _ := procGetWindow.Call(hwnd, uintptr(gwOwner))
		if owner != 0 {
			return 1
		}
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		var clsBuf [64]uint16
		n, _, _ := procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&clsBuf[0])), uintptr(len(clsBuf)))
		clsName := syscall.UTF16ToString(clsBuf[:n])
		if clsName == "wailsWindow" {
			matchedHwnd = hwnd
			return 0
		}
		if fallbackHwnd == 0 {
			fallbackHwnd = hwnd
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	if matchedHwnd != 0 {
		return matchedHwnd
	}
	return fallbackHwnd
}

// applyWindowIcon 将内嵌的 .ico 图标字节写入临时缓存后，同时注入窗口大/小图标及窗口类图标，
// 避免 Windows 11 任务栏因缺少 ICON_BIG/GCLP_HICON 或壳图标缓存陈旧而显示默认白板图标。
func applyWindowIcon(hwnd uintptr, iconBytes []byte, cacheFileName string) bool {
	if hwnd == 0 || len(iconBytes) == 0 {
		return false
	}

	tempPath := filepath.Join(os.TempDir(), cacheFileName)
	if fi, err := os.Stat(tempPath); err != nil || fi.Size() != int64(len(iconBytes)) {
		_ = os.WriteFile(tempPath, iconBytes, 0644)
	}

	pathPtr, err := syscall.UTF16PtrFromString(tempPath)
	if err != nil {
		return false
	}

	// 加载大图标 (任务栏按钮 / Alt-Tab 切换预览)
	hIconBig, _, _ := procLoadImage.Call(
		0,
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(imageIcon),
		256,
		256,
		uintptr(lrLoadFromFile),
	)

	// 加载小图标 (标题栏 / 缩略图小图标)
	hIconSmall, _, _ := procLoadImage.Call(
		0,
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(imageIcon),
		32,
		32,
		uintptr(lrLoadFromFile),
	)

	if hIconBig != 0 {
		procSendMessage.Call(hwnd, uintptr(wmSetIcon), uintptr(iconBig), hIconBig)
		procSetClassLongPtr.Call(hwnd, gclpHIcon, hIconBig)
	}
	if hIconSmall != 0 {
		procSendMessage.Call(hwnd, uintptr(wmSetIcon), uintptr(iconSmall), hIconSmall)
		procSetClassLongPtr.Call(hwnd, gclpHIconSm, hIconSmall)
	}

	procSetWindowPos.Call(
		hwnd,
		0,
		0,
		0,
		0,
		0,
		swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|swpFrameChanged,
	)

	return hIconBig != 0 || hIconSmall != 0
}

// SetPetWindowIcon 为桌宠窗口单独设置萌宠头像图标
func SetPetWindowIcon() bool {
	return applyWindowIcon(findPetHwnd(), embeddedPetIcon, "toolbox_pet_avatar.ico")
}

// SetMainWindowIcon 为主工具箱及独立工具窗口设置显式大/小任务栏图标（修复任务栏白板图标问题）
func SetMainWindowIcon() bool {
	return applyWindowIcon(findCurrentProcessMainHwnd(), embeddedAppIcon, "toolbox_main_app.ico")
}

// RemovePetBorder 消除桌宠窗口在 Windows 上的外框与拖拽高亮白边，并注入专属萌宠头像图标
func (a *App) RemovePetBorder() bool {
	SetPetWindowIcon()
	return RemoveWindowBorder("Desktop Pet")
}

// SetPetIcon 供前端或启动逻辑显式触发设置萌宠任务栏头像
func (a *App) SetPetIcon() bool {
	return SetPetWindowIcon()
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

func detachPetProcess(cmd *exec.Cmd) {
	// Windows 平台无需/不支持 Unix Setsid 会话隔离
}
