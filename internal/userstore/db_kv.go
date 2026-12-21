package userstore

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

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
