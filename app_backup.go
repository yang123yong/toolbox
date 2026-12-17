package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"toolbox/internal/ai"
	"toolbox/internal/pet"
	"toolbox/internal/userstore"
)

// Only companion data is portable. API configuration, tokens and licensing are excluded.
func (a *App) GetCompanionBackup() (map[string]string, error) {
	dir, err := userstore.Dir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	memoryUnlock, err := userstore.Lock(filepath.Join(dir, ".pet_memory.lock"))
	if err != nil {
		return nil, err
	}
	defer memoryUnlock()
	unlock, err := userstore.Lock(filepath.Join(dir, "pet_attributes.lock"))
	if err != nil {
		return nil, err
	}
	defer unlock()
	result := make(map[string]string)
	for _, name := range []string{"pet_attributes.json", "pet_memory.json"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if len(data) > 1024*1024 {
			return nil, errors.New("宠物存档过大")
		}
		if !json.Valid(data) {
			return nil, errors.New("宠物存档损坏，请先检查原文件")
		}
		result[name] = string(data)
	}
	return result, nil
}

func validateCompanionBackup(files map[string]string) error {
	for name, data := range files {
		if len(data) > 1024*1024 {
			return errors.New("宠物存档过大")
		}
		switch name {
		case "pet_attributes.json":
			var record pet.Record
			if err := json.Unmarshal([]byte(data), &record); err != nil ||
				record.Version != 1 ||
				record.CreatedAt <= 0 ||
				record.UpdatedAt <= 0 {
				return errors.New("宠物成长存档无效")
			}
		case "pet_memory.json":
			var memory ai.PetMemory
			if err := json.Unmarshal([]byte(data), &memory); err != nil {
				return errors.New("宠物记忆存档无效")
			}
		default:
			return errors.New("备份包含不支持的宠物文件")
		}
	}
	return nil
}

func (a *App) RestoreCompanionBackup(files map[string]string) error {
	if err := validateCompanionBackup(files); err != nil {
		return err
	}
	dir, err := userstore.Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	memoryUnlock, err := userstore.Lock(filepath.Join(dir, ".pet_memory.lock"))
	if err != nil {
		return err
	}
	defer memoryUnlock()
	unlock, err := userstore.Lock(filepath.Join(dir, "pet_attributes.lock"))
	if err != nil {
		return err
	}
	defer unlock()
	old := make(map[string][]byte)
	for _, name := range []string{"pet_attributes.json", "pet_memory.json"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		old[name] = data
	}
	for _, name := range []string{"pet_attributes.json", "pet_memory.json"} {
		data, exists := files[name]
		if exists {
			err = userstore.WriteFile(filepath.Join(dir, name), []byte(data), 0600)
		} else {
			err = os.Remove(filepath.Join(dir, name))
			if errors.Is(err, os.ErrNotExist) {
				err = nil
			}
		}
		if err != nil {
			for restoreName, raw := range old {
				if raw != nil {
					_ = userstore.WriteFile(filepath.Join(dir, restoreName), raw, 0600)
				} else {
					_ = os.Remove(filepath.Join(dir, restoreName))
				}
			}
			return err
		}
	}
	return nil
}

func (a *App) SaveRestorePoint(payload string) error {
	if len(payload) > 64*1024*1024 || !json.Valid([]byte(payload)) {
		return errors.New("恢复点数据无效或过大")
	}
	dir, err := userstore.Dir()
	if err != nil {
		return err
	}
	protected, err := userstore.Protect([]byte(payload))
	if err != nil {
		return err
	}
	return userstore.WriteFile(filepath.Join(dir, "before-restore.protected"), protected, 0600)
}

func (a *App) LoadRestorePoint() (string, error) {
	dir, err := userstore.Dir()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(dir, "before-restore.protected"))
	if err != nil {
		return "", errors.New("尚无恢复点，请先执行一次备份恢复")
	}
	plain, err := userstore.Unprotect(data)
	return string(plain), err
}
