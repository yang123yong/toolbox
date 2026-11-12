package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"toolbox/internal/userstore"
)

var secureProfileKeys = map[string]string{
	"toolbox.ssh.hosts_v1": "ssh",
	"toolbox_database_bookmarks": "database",
	"toolbox_redis_bookmarks": "redis",
}

func secureProfilePath(key string) (string, error) {
	name, ok := secureProfileKeys[key]
	if !ok { return "", errors.New("不支持的凭据配置类型") }
	dir, err := userstore.Dir()
	if err != nil { return "", err }
	return filepath.Join(dir, "credentials", name+".protected"), nil
}

func (a *App) SaveSecureProfiles(key, profiles string) error {
	if len(profiles) > 8*1024*1024 { return errors.New("连接配置过大") }
	var list []map[string]any
	if err := json.Unmarshal([]byte(profiles), &list); err != nil { return errors.New("连接配置必须是对象列表") }
	path, err := secureProfilePath(key)
	if err != nil { return err }
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil { return err }
	unlock, err := userstore.Lock(path+".lock")
	if err != nil { return err }
	defer unlock()
	ciphertext, err := userstore.Protect([]byte(profiles))
	if err != nil { return err }
	return userstore.WriteFile(path, ciphertext, 0600)
}

func (a *App) LoadSecureProfiles(key string) (string, error) {
	path, err := secureProfilePath(key)
	if err != nil { return "", err }
	ciphertext, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) { return "[]", nil }
	if err != nil { return "", err }
	if len(ciphertext) > 9*1024*1024 { return "", errors.New("连接配置文件过大") }
	plain, err := userstore.Unprotect(ciphertext)
	if err != nil { return "", errors.New("读取系统保护的连接配置失败，请使用加密备份迁移") }
	return string(plain), nil
}
