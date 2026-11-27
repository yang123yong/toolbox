//go:build !windows

package main

type globalHotkeyListener struct{}

func startGlobalScreenshotHotkey(onTrigger func()) *globalHotkeyListener {
	_ = onTrigger
	return &globalHotkeyListener{}
}

func (l *globalHotkeyListener) Status() map[string]any {
	return map[string]any{
		"shortcut":   "Alt+Q",
		"registered": false,
		"error":      "系统级全局快捷键目前仅支持 Windows，可在应用窗口聚焦时使用 Alt+Q",
	}
}

func (l *globalHotkeyListener) Close() {}
