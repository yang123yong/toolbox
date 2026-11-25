package main

import (
	"toolbox/internal/userstore"
)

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

// MigrateLocalConfigBatch performs a one-time idempotent migration from legacy localStorage entries.
func (a *App) MigrateLocalConfigBatch(migrationName string, items map[string]string) (bool, error) {
	return userstore.MigrateKVOnce(migrationName, items)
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
