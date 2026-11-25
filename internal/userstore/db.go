package userstore

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const dbFileName = "toolbox.db"

// HistoryItem represents one persisted tool history entry in toolbox.db.
type HistoryItem struct {
	ID        int64  `json:"id"`
	Module    string `json:"module"`
	ItemID    string `json:"itemId"`
	Payload   string `json:"payload"`
	CreatedAt int64  `json:"createdAt"`
}

// DBStats summarizes the runtime status and footprint of toolbox.db.
type DBStats struct {
	DBPath             string `json:"dbPath"`
	DBSizeBytes        int64  `json:"dbSizeBytes"`
	DBSizeText         string `json:"dbSizeText"`
	KVCount            int    `json:"kvCount"`
	HistoryCount       int    `json:"historyCount"`
	SecureProfileCount int    `json:"secureProfileCount"`
	JournalMode        string `json:"journalMode"`
}

var (
	dbMu         sync.Mutex
	openedDB     *sql.DB
	openedDBPath string
)

// ensureDB returns the active SQLite connection for the current storage Dir().
// If Dir() changed (e.g. via SetCustomDir or ResetCustomDir), it checkpoints and closes
// the previous connection before opening the new database file.
func ensureDB() (*sql.DB, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	targetPath := filepath.Join(dir, dbFileName)

	dbMu.Lock()
	defer dbMu.Unlock()

	if openedDB != nil && filepath.Clean(openedDBPath) == filepath.Clean(targetPath) {
		return openedDB, nil
	}

	if openedDB != nil {
		_, _ = openedDB.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
		_ = openedDB.Close()
		openedDB = nil
		openedDBPath = ""
	}

	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create userstore directory: %w", err)
	}

	db, err := sql.Open("sqlite", targetPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", targetPath, err)
	}
	// Pure-Go modernc sqlite allows only one concurrent writer cleanly per pool.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := initDBSchema(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	openedDB = db
	openedDBPath = targetPath
	return openedDB, nil
}

func initDBSchema(db *sql.DB) error {
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA foreign_keys = ON;",
	}
	for _, stmt := range pragmas {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("apply sqlite pragma %q: %w", stmt, err)
		}
	}

	schema := `
CREATE TABLE IF NOT EXISTS kv_store (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS history_records (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	module TEXT NOT NULL,
	item_id TEXT NOT NULL DEFAULT '',
	payload TEXT NOT NULL,
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_history_module_created
	ON history_records(module, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS meta_migrations (
	name TEXT PRIMARY KEY,
	applied_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS secure_profiles (
	profile_type TEXT PRIMARY KEY,
	ciphertext BLOB NOT NULL,
	updated_at INTEGER NOT NULL
);
`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("init sqlite schema: %w", err)
	}
	return nil
}

// CheckpointDB flushes pending WAL frames back into the main database file.
func CheckpointDB() error {
	dbMu.Lock()
	db := openedDB
	dbMu.Unlock()
	if db == nil {
		return nil
	}
	_, err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	return err
}

// CloseDB checkpoints and closes the active SQLite handle, if any.
func CloseDB() error {
	dbMu.Lock()
	defer dbMu.Unlock()
	if openedDB == nil {
		return nil
	}
	_, _ = openedDB.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	err := openedDB.Close()
	openedDB = nil
	openedDBPath = ""
	return err
}

// GetKV reads a single key from kv_store.
func GetKV(key string) (string, bool, error) {
	if strings.TrimSpace(key) == "" {
		return "", false, errors.New("key cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return "", false, err
	}
	var val string
	err = db.QueryRow("SELECT value FROM kv_store WHERE key = ?", key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// SetKV upserts a key/value entry in kv_store.
func SetKV(key, value string) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("key cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	_, err = db.Exec(
		`INSERT INTO kv_store (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now,
	)
	return err
}

// DeleteKV removes a key from kv_store.
func DeleteKV(key string) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("key cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM kv_store WHERE key = ?", key)
	return err
}

// GetAllKV returns all key/value pairs from kv_store.
func GetAllKV() (map[string]string, error) {
	db, err := ensureDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query("SELECT key, value FROM kv_store")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		result[k] = v
	}
	return result, rows.Err()
}

// SetKVBatch upserts multiple keys inside a single SQLite transaction.
func SetKVBatch(items map[string]string) error {
	if len(items) == 0 {
		return nil
	}
	db, err := ensureDB()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(
		`INSERT INTO kv_store (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := time.Now().UnixMilli()
	for k, v := range items {
		if strings.TrimSpace(k) == "" {
			continue
		}
		if _, err := stmt.Exec(k, v, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// MigrateKVOnce imports initial legacy KV entries idempotently using migrationName.
// Existing keys in kv_store are preserved (INSERT OR IGNORE). Returns true if applied.
func MigrateKVOnce(migrationName string, items map[string]string) (bool, error) {
	if strings.TrimSpace(migrationName) == "" {
		return false, errors.New("migrationName cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return false, err
	}
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var existing int
	err = tx.QueryRow("SELECT 1 FROM meta_migrations WHERE name = ?", migrationName).Scan(&existing)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}

	now := time.Now().UnixMilli()
	if len(items) > 0 {
		stmt, err := tx.Prepare("INSERT OR IGNORE INTO kv_store (key, value, updated_at) VALUES (?, ?, ?)")
		if err != nil {
			return false, err
		}
		defer stmt.Close()

		for k, v := range items {
			if strings.TrimSpace(k) == "" {
				continue
			}
			if _, err := stmt.Exec(k, v, now); err != nil {
				return false, err
			}
		}
	}

	if _, err := tx.Exec("INSERT INTO meta_migrations (name, applied_at) VALUES (?, ?)", migrationName, now); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// HasMigration reports whether a named migration marker has already been applied.
func HasMigration(migrationName string) (bool, error) {
	if strings.TrimSpace(migrationName) == "" {
		return false, errors.New("migrationName cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return false, err
	}
	var existing int
	err = db.QueryRow("SELECT 1 FROM meta_migrations WHERE name = ?", migrationName).Scan(&existing)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// AppendHistory inserts a history entry for module and optionally caps total rows per module.
func AppendHistory(module, itemID, payload string, createdAt int64, maxItems int) (int64, error) {
	if strings.TrimSpace(module) == "" {
		return 0, errors.New("module cannot be empty")
	}
	if createdAt <= 0 {
		createdAt = time.Now().UnixMilli()
	}
	db, err := ensureDB()
	if err != nil {
		return 0, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		"INSERT INTO history_records (module, item_id, payload, created_at) VALUES (?, ?, ?, ?)",
		module, itemID, payload, createdAt,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()

	if maxItems > 0 {
		_, err = tx.Exec(
			`DELETE FROM history_records
			 WHERE module = ?
			   AND id NOT IN (
			       SELECT id FROM history_records
			       WHERE module = ?
			       ORDER BY created_at DESC, id DESC
			       LIMIT ?
			   )`,
			module, module, maxItems,
		)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// ReplaceHistory replaces all history records for a module inside one transaction.
// Items should be ordered newest-first or have accurate CreatedAt values; insertion assigns rows cleanly.
func ReplaceHistory(module string, items []HistoryItem) error {
	if strings.TrimSpace(module) == "" {
		return errors.New("module cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM history_records WHERE module = ?", module); err != nil {
		return err
	}

	if len(items) > 0 {
		stmt, err := tx.Prepare("INSERT INTO history_records (module, item_id, payload, created_at) VALUES (?, ?, ?, ?)")
		if err != nil {
			return err
		}
		defer stmt.Close()

		baseTs := time.Now().UnixMilli()
		for i, item := range items {
			ts := item.CreatedAt
			if ts <= 0 {
				// Preserve input order (assumed newest first) if timestamps are omitted
				ts = baseTs - int64(i)
			}
			if _, err := stmt.Exec(module, item.ItemID, item.Payload, ts); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// QueryHistory queries paginated history items for a module ordered newest-first.
func QueryHistory(module, keyword string, limit, offset int) ([]HistoryItem, int, error) {
	if strings.TrimSpace(module) == "" {
		return nil, 0, errors.New("module cannot be empty")
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	if offset < 0 {
		offset = 0
	}

	db, err := ensureDB()
	if err != nil {
		return nil, 0, err
	}

	kw := strings.TrimSpace(keyword)
	var total int
	var rows *sql.Rows
	if kw == "" {
		if err := db.QueryRow("SELECT COUNT(*) FROM history_records WHERE module = ?", module).Scan(&total); err != nil {
			return nil, 0, err
		}
		rows, err = db.Query(
			`SELECT id, module, item_id, payload, created_at
			 FROM history_records
			 WHERE module = ?
			 ORDER BY created_at DESC, id DESC
			 LIMIT ? OFFSET ?`,
			module, limit, offset,
		)
	} else {
		pattern := "%" + kw + "%"
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM history_records WHERE module = ? AND payload LIKE ?",
			module, pattern,
		).Scan(&total); err != nil {
			return nil, 0, err
		}
		rows, err = db.Query(
			`SELECT id, module, item_id, payload, created_at
			 FROM history_records
			 WHERE module = ? AND payload LIKE ?
			 ORDER BY created_at DESC, id DESC
			 LIMIT ? OFFSET ?`,
			module, pattern, limit, offset,
		)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]HistoryItem, 0)
	for rows.Next() {
		var item HistoryItem
		if err := rows.Scan(&item.ID, &item.Module, &item.ItemID, &item.Payload, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, item)
	}
	return list, total, rows.Err()
}

// DeleteHistoryItem removes a single history row by ID (scoped to module).
func DeleteHistoryItem(module string, id int64) error {
	if strings.TrimSpace(module) == "" {
		return errors.New("module cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM history_records WHERE module = ? AND id = ?", module, id)
	return err
}

// ClearHistory deletes all history entries for a module.
func ClearHistory(module string) error {
	if strings.TrimSpace(module) == "" {
		return errors.New("module cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM history_records WHERE module = ?", module)
	return err
}

// GetDBStats returns size, row counts, and journal mode for toolbox.db.
func GetDBStats() (DBStats, error) {
	db, err := ensureDB()
	if err != nil {
		return DBStats{}, err
	}

	dbMu.Lock()
	dbPath := openedDBPath
	dbMu.Unlock()

	var stats DBStats
	stats.DBPath = dbPath

	if err := db.QueryRow("SELECT COUNT(*) FROM kv_store").Scan(&stats.KVCount); err != nil {
		return DBStats{}, err
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM history_records").Scan(&stats.HistoryCount); err != nil {
		return DBStats{}, err
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM secure_profiles").Scan(&stats.SecureProfileCount); err != nil {
		return DBStats{}, err
	}
	_ = db.QueryRow("PRAGMA journal_mode").Scan(&stats.JournalMode)

	var totalSize int64
	for _, p := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
		if info, statErr := os.Stat(p); statErr == nil && !info.IsDir() {
			totalSize += info.Size()
		}
	}
	stats.DBSizeBytes = totalSize
	stats.DBSizeText = FormatBytes(totalSize)
	return stats, nil
}

// CompactDB truncates the WAL journal and runs SQLite VACUUM, then returns refreshed stats.
func CompactDB() (DBStats, error) {
	db, err := ensureDB()
	if err != nil {
		return DBStats{}, err
	}
	if _, err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE);"); err != nil {
		return DBStats{}, err
	}
	if _, err := db.Exec("VACUUM;"); err != nil {
		return DBStats{}, err
	}
	return GetDBStats()
}

// SaveSecureProfile stores an encrypted credential blob for profileType inside toolbox.db.
func SaveSecureProfile(profileType string, ciphertext []byte) error {
	if strings.TrimSpace(profileType) == "" {
		return errors.New("profileType cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	_, err = db.Exec(
		`INSERT INTO secure_profiles (profile_type, ciphertext, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(profile_type) DO UPDATE SET ciphertext = excluded.ciphertext, updated_at = excluded.updated_at`,
		profileType, ciphertext, now,
	)
	return err
}

// LoadSecureProfile reads an encrypted credential blob for profileType from toolbox.db.
func LoadSecureProfile(profileType string) ([]byte, bool, error) {
	if strings.TrimSpace(profileType) == "" {
		return nil, false, errors.New("profileType cannot be empty")
	}
	db, err := ensureDB()
	if err != nil {
		return nil, false, err
	}
	var ciphertext []byte
	err = db.QueryRow("SELECT ciphertext FROM secure_profiles WHERE profile_type = ?", profileType).Scan(&ciphertext)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return ciphertext, true, nil
}
