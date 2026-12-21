package userstore

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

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
