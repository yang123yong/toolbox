package main

import (
	"encoding/json"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/userstore"
)

const (
	keyRestoreSessionPref = "toolbox.preferences.restore_session"
	keyMainWindowBounds   = "toolbox.session.main_window_v1"
)

// mainWindowBounds 描述主窗口退出前保存的尺寸与最大化状态。
type mainWindowBounds struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

// sanitizeMainWindowBounds 校验并收敛主窗口尺寸边界，防止损坏数据或异常屏幕尺寸导致窗口越界不可见。
func sanitizeMainWindowBounds(raw string, defaultW, defaultH, minW, minH int) (int, int, options.WindowStartState) {
	if strings.TrimSpace(raw) == "" {
		return defaultW, defaultH, options.Normal
	}
	var b mainWindowBounds
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return defaultW, defaultH, options.Normal
	}
	w, h := defaultW, defaultH
	if b.Width >= minW && b.Width <= 3840 {
		w = b.Width
	}
	if b.Height >= minH && b.Height <= 2160 {
		h = b.Height
	}
	state := options.Normal
	if b.Maximised {
		state = options.Maximised
	}
	return w, h, state
}

// loadMainWindowBounds 在主窗口创建前从 toolbox.db 读取上次退出时的窗口尺寸与最大化状态。
// 若用户关闭了“启动时恢复上次打开的工具窗口”偏好，则回退默认尺寸。
func loadMainWindowBounds(defaultW, defaultH, minW, minH int) (int, int, options.WindowStartState) {
	if pref, ok, err := userstore.GetKV(keyRestoreSessionPref); err == nil && ok && strings.TrimSpace(pref) == "0" {
		return defaultW, defaultH, options.Normal
	}
	raw, ok, err := userstore.GetKV(keyMainWindowBounds)
	if err != nil || !ok {
		return defaultW, defaultH, options.Normal
	}
	return sanitizeMainWindowBounds(raw, defaultW, defaultH, minW, minH)
}

// SaveMainWindowBounds 持久化主窗口当前尺寸与最大化状态到 toolbox.db，供下次启动还原。
// 最小化状态或独立子工具进程不会覆盖主窗口历史尺寸。
func (a *App) SaveMainWindowBounds() error {
	if a.ctx == nil || a.startupTool != "" {
		return nil
	}
	if runtime.WindowIsMinimised(a.ctx) {
		return nil
	}

	maximised := runtime.WindowIsMaximised(a.ctx)
	bounds := mainWindowBounds{
		Width:     1280,
		Height:    800,
		Maximised: maximised,
	}
	if prevRaw, ok, err := userstore.GetKV(keyMainWindowBounds); err == nil && ok && prevRaw != "" {
		var prev mainWindowBounds
		if json.Unmarshal([]byte(prevRaw), &prev) == nil && prev.Width >= 640 && prev.Height >= 420 {
			bounds.Width = prev.Width
			bounds.Height = prev.Height
		}
	}
	// 仅在非最大化状态下更新宽高，保留最大化前的常规窗口尺寸
	if !maximised {
		w, h := runtime.WindowGetSize(a.ctx)
		if w >= 640 && w <= 3840 && h >= 420 && h <= 2160 {
			bounds.Width = w
			bounds.Height = h
		}
	}

	encoded, err := json.Marshal(bounds)
	if err != nil {
		return err
	}
	return userstore.SetKV(keyMainWindowBounds, string(encoded))
}

// ToolHistoryPage represents a paginated slice of persisted history entries.
type ToolHistoryPage struct {
	Items []userstore.HistoryItem `json:"items"`
	Total int                     `json:"total"`
}

// GetConfigSnapshot returns all persisted KV configuration entries from toolbox.db.
func (a *App) GetConfigSnapshot() (map[string]string, error) {
	return userstore.GetAllKV()
}

// GetConfigValue returns a single persisted configuration value (or empty string if missing).
func (a *App) GetConfigValue(key string) (string, error) {
	val, ok, err := userstore.GetKV(key)
	if err != nil || !ok {
		return "", err
	}
	return val, nil
}

// SetConfigItem persists a single key/value configuration entry into toolbox.db.
func (a *App) SetConfigItem(key, value string) error {
	return userstore.SetKV(key, value)
}

// SetConfigBatch persists multiple key/value entries inside one SQLite transaction.
func (a *App) SetConfigBatch(items map[string]string) error {
	return userstore.SetKVBatch(items)
}

// DeleteConfigItem deletes a key from kv_store.
func (a *App) DeleteConfigItem(key string) error {
	return userstore.DeleteKV(key)
}

// AppendToolHistory appends a history entry for a tool module and enforces maxItems retention.
func (a *App) AppendToolHistory(module, itemID, payload string, maxItems int) (int64, error) {
	return userstore.AppendHistory(module, itemID, payload, 0, maxItems)
}

// GetToolHistory returns paginated history entries for a tool module ordered newest-first.
func (a *App) GetToolHistory(module, keyword string, limit, offset int) (ToolHistoryPage, error) {
	items, total, err := userstore.QueryHistory(module, keyword, limit, offset)
	if err != nil {
		return ToolHistoryPage{}, err
	}
	return ToolHistoryPage{
		Items: items,
		Total: total,
	}, nil
}

// ReplaceToolHistory replaces all history entries for a module inside one transaction.
func (a *App) ReplaceToolHistory(module string, items []userstore.HistoryItem) error {
	return userstore.ReplaceHistory(module, items)
}

// DeleteToolHistoryItem removes a single history row by database ID.
func (a *App) DeleteToolHistoryItem(module string, id int64) error {
	return userstore.DeleteHistoryItem(module, id)
}

// ClearToolHistory deletes all history records for a module.
func (a *App) ClearToolHistory(module string) error {
	return userstore.ClearHistory(module)
}

// GetDBStats returns storage metrics and row counts for toolbox.db.
func (a *App) GetDBStats() (userstore.DBStats, error) {
	return userstore.GetDBStats()
}

// CompactConfigDB checkpoints WAL and compacts toolbox.db via VACUUM.
func (a *App) CompactConfigDB() (userstore.DBStats, error) {
	return userstore.CompactDB()
}
