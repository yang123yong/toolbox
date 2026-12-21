package userstore

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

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
