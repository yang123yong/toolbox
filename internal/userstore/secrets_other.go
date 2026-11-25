//go:build !windows

package userstore

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	vaultMagic   = "TBV1"
	vaultKeyFile = ".vault.key"
)

func loadOrCreateVaultKey(create bool) ([]byte, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	credDir := filepath.Join(dir, "credentials")
	keyPath := filepath.Join(credDir, vaultKeyFile)

	if key, err := os.ReadFile(keyPath); err == nil && len(key) == 32 {
		return key, nil
	} else if !create {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("凭据主密钥不存在，无法解密本地保护的凭据")
		}
		if err != nil {
			return nil, err
		}
		return nil, errors.New("凭据主密钥长度异常")
	}

	if err := os.MkdirAll(credDir, 0700); err != nil {
		return nil, err
	}
	unlock, err := Lock(keyPath + ".lock")
	if err != nil {
		return nil, err
	}
	defer unlock()

	// Re-check after acquiring lock in case a sibling window created it concurrently.
	if key, err := os.ReadFile(keyPath); err == nil && len(key) == 32 {
		return key, nil
	}

	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("生成凭据密钥失败: %w", err)
	}
	if err := WriteFile(keyPath, key, 0600); err != nil {
		return nil, fmt.Errorf("保存凭据密钥失败: %w", err)
	}
	return key, nil
}

// Protect encrypts sensitive credential blobs using AES-256-GCM backed by a 0600 per-user vault key.
func Protect(data []byte) ([]byte, error) {
	key, err := loadOrCreateVaultKey(true)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	sealed := gcm.Seal(nil, nonce, data, nil)
	out := make([]byte, 0, len(vaultMagic)+len(nonce)+len(sealed))
	out = append(out, vaultMagic...)
	out = append(out, nonce...)
	out = append(out, sealed...)
	return out, nil
}

// Unprotect decrypts credential blobs previously protected on this host.
func Unprotect(data []byte) ([]byte, error) {
	if len(data) < len(vaultMagic)+12 {
		return nil, errors.New("受保护数据格式无效")
	}
	if string(data[:len(vaultMagic)]) != vaultMagic {
		return nil, errors.New("不支持的凭据密文版本或跨系统格式")
	}

	key, err := loadOrCreateVaultKey(false)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceEnd := len(vaultMagic) + gcm.NonceSize()
	if len(data) <= nonceEnd {
		return nil, errors.New("受保护数据已截断")
	}
	nonce := data[len(vaultMagic):nonceEnd]
	ciphertext := data[nonceEnd:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}
