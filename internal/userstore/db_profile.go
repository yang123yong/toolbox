package userstore

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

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
