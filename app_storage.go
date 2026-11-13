package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/userstore"
)

var secureProfileKeys = map[string]string{
	"toolbox.ssh.hosts_v1":       "ssh",
	"toolbox_database_bookmarks": "database",
	"toolbox_redis_bookmarks":    "redis",
}

func secureProfilePath(key string) (string, error) {
	name, ok := secureProfileKeys[key]
	if !ok {
		return "", errors.New("不支持的凭据配置类型")
	}
	dir, err := userstore.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "credentials", name+".protected"), nil
}

func (a *App) SaveSecureProfiles(key, profiles string) error {
	if len(profiles) > 8*1024*1024 {
		return errors.New("连接配置过大")
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(profiles), &list); err != nil {
		return errors.New("连接配置必须是对象列表")
	}
	path, err := secureProfilePath(key)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	unlock, err := userstore.Lock(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	ciphertext, err := userstore.Protect([]byte(profiles))
	if err != nil {
		return err
	}
	return userstore.WriteFile(path, ciphertext, 0600)
}

func (a *App) LoadSecureProfiles(key string) (string, error) {
	path, err := secureProfilePath(key)
	if err != nil {
		return "", err
	}
	ciphertext, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "[]", nil
	}
	if err != nil {
		return "", err
	}
	if len(ciphertext) > 9*1024*1024 {
		return "", errors.New("连接配置文件过大")
	}
	plain, err := userstore.Unprotect(ciphertext)
	if err != nil {
		return "", errors.New("读取系统保护的连接配置失败，请使用加密备份迁移")
	}
	return string(plain), nil
}

// GetStorageInfo 获取当前存储目录的详细统计信息（包括大小、文件数、剩余空间）
func (a *App) GetStorageInfo() (userstore.StorageInfo, error) {
	return userstore.GetStorageInfo()
}

// SelectStorageDir 弹出原生文件夹选择框，供用户选择自定义存储目录
func (a *App) SelectStorageDir() (string, error) {
	curDir, _ := userstore.Dir()
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "选择数据存储文件夹",
		DefaultDirectory: curDir,
	})
	if err != nil {
		return "", err
	}
	return dir, nil
}

// SetStorageDir 设置新的数据存储路径，并按需执行已有数据一键迁移
func (a *App) SetStorageDir(newPath string, migrate bool) error {
	if err := userstore.SetCustomDir(newPath, migrate); err != nil {
		return err
	}
	cur, _ := userstore.Dir()
	a.syncToolsStorageDir(cur)
	return nil
}

// ResetStorageDir 恢复默认存储路径 (C:\Users\xxx\AppData\Roaming\Toolbox)
func (a *App) ResetStorageDir(migrate bool) error {
	if err := userstore.ResetCustomDir(migrate); err != nil {
		return err
	}
	defDir, _ := userstore.DefaultDir()
	a.syncToolsStorageDir(defDir)
	return nil
}

// OpenStorageDir 在 Windows 资源管理器中打开当前存储目录
func (a *App) OpenStorageDir() error {
	dir, err := userstore.Dir()
	if err != nil {
		return err
	}
	_ = os.MkdirAll(dir, 0755)
	return exec.Command("explorer.exe", dir).Start()
}

// syncToolsStorageDir 实时将新存储路径通知已常驻内存的工具实例
func (a *App) syncToolsStorageDir(root string) {
	if a.registry != nil {
		if t, ok := a.registry.Get("quicknotepad"); ok {
			if updater, ok := t.(interface{ UpdateStorageDir(string) }); ok {
				updater.UpdateStorageDir(root)
			}
		}
	}
	if a.aiService != nil {
		a.aiService.UpdateStorageDir(root)
	}
}
