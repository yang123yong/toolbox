package userstore

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type StorageConfig struct {
	CustomDir string `json:"customDir"`
}

// StorageInfo 返回给前端展示的存储概况
type StorageInfo struct {
	CurrentDir string `json:"currentDir"`
	DefaultDir string `json:"defaultDir"`
	IsCustom   bool   `json:"isCustom"`
	DataSize   string `json:"dataSize"`
	FileCount  int    `json:"fileCount"`
	FreeSpace  string `json:"freeSpace"`
}

var (
	activeDirMu sync.RWMutex
	cachedDir   string
)

// DefaultDir 返回系统默认的用户数据存储目录 (例如 C:\Users\xxx\AppData\Roaming\Toolbox)
func DefaultDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Toolbox"), nil
}

// Dir 获取当前生效的数据存储根目录
func Dir() (string, error) {
	if env := os.Getenv("TOOLBOX_DATA_DIR"); env != "" {
		return filepath.Clean(env), nil
	}

	activeDirMu.RLock()
	cur := cachedDir
	activeDirMu.RUnlock()
	if cur != "" {
		return cur, nil
	}

	defDir, err := DefaultDir()
	if err != nil {
		return "", err
	}

	cfgPath := filepath.Join(defDir, "storage_config.json")
	if data, err := os.ReadFile(cfgPath); err == nil {
		var cfg StorageConfig
		if err := json.Unmarshal(data, &cfg); err == nil && strings.TrimSpace(cfg.CustomDir) != "" {
			clean := filepath.Clean(cfg.CustomDir)
			activeDirMu.Lock()
			cachedDir = clean
			activeDirMu.Unlock()
			return clean, nil
		}
	}

	activeDirMu.Lock()
	cachedDir = defDir
	activeDirMu.Unlock()
	return defDir, nil
}

// GetStorageInfo 获取当前存储目录的详细统计信息
func GetStorageInfo() (StorageInfo, error) {
	curDir, err := Dir()
	if err != nil {
		return StorageInfo{}, err
	}
	defDir, _ := DefaultDir()
	isCustom := !strings.EqualFold(filepath.Clean(curDir), filepath.Clean(defDir))

	var totalBytes int64
	var fileCount int

	_ = filepath.WalkDir(curDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d == nil {
			return nil
		}
		if !d.IsDir() {
			name := d.Name()
			if strings.HasSuffix(name, ".lock") || strings.HasPrefix(name, ".toolbox-") || name == "storage_config.json" {
				return nil
			}
			if info, err := d.Info(); err == nil {
				totalBytes += info.Size()
				fileCount++
			}
		}
		return nil
	})

	freeSpace, _ := GetDiskFreeSpace(curDir)

	return StorageInfo{
		CurrentDir: curDir,
		DefaultDir: defDir,
		IsCustom:   isCustom,
		DataSize:   FormatBytes(totalBytes),
		FileCount:  fileCount,
		FreeSpace:  freeSpace,
	}, nil
}

// SetCustomDir 设置自定义存储路径，并按需迁移已有数据
func SetCustomDir(newPath string, migrate bool) error {
	newPath = strings.TrimSpace(newPath)
	if newPath == "" {
		return errors.New("存储路径不能为空")
	}

	absPath, err := filepath.Abs(newPath)
	if err != nil {
		return fmt.Errorf("解析路径失败: %w", err)
	}
	absPath = filepath.Clean(absPath)

	// 安全检查：禁止将根驱动器或系统关键目录作为应用数据目录
	vol := filepath.VolumeName(absPath)
	if absPath == vol+`\` || absPath == vol+`/` || absPath == `/` || absPath == `\` {
		return errors.New("不能直接选择磁盘根目录作为存储路径，请新建或选择具体文件夹")
	}
	winDir := os.Getenv("WINDIR")
	if winDir != "" && strings.HasPrefix(strings.ToLower(absPath), strings.ToLower(winDir)) {
		return errors.New("不允许将 Windows 系统目录用作数据存储路径")
	}

	// 确保目录可创建且具备写入权限
	if err := os.MkdirAll(absPath, 0700); err != nil {
		return fmt.Errorf("无法创建目标存储目录: %w", err)
	}

	testFile := filepath.Join(absPath, ".write_test.tmp")
	if err := os.WriteFile(testFile, []byte("test"), 0600); err != nil {
		return fmt.Errorf("目标目录不可写，请检查权限: %w", err)
	}
	_ = os.Remove(testFile)

	curDir, _ := Dir()
	// Flush WAL and close any open SQLite handle before migrating or switching directories.
	_ = CloseDB()
	if migrate && !strings.EqualFold(curDir, absPath) {
		if err := CopyDir(curDir, absPath); err != nil {
			return fmt.Errorf("数据迁移失败: %w", err)
		}
	}

	defDir, err := DefaultDir()
	if err != nil {
		return err
	}
	_ = os.MkdirAll(defDir, 0700)
	cfgPath := filepath.Join(defDir, "storage_config.json")
	cfgData, _ := json.MarshalIndent(StorageConfig{CustomDir: absPath}, "", "  ")
	if err := WriteFile(cfgPath, cfgData, 0600); err != nil {
		return fmt.Errorf("保存存储路径配置失败: %w", err)
	}

	activeDirMu.Lock()
	cachedDir = absPath
	activeDirMu.Unlock()

	return nil
}

// ResetCustomDir 恢复使用默认存储路径
func ResetCustomDir(migrate bool) error {
	defDir, err := DefaultDir()
	if err != nil {
		return err
	}

	curDir, _ := Dir()
	_ = CloseDB()
	if migrate && !strings.EqualFold(curDir, defDir) {
		if err := CopyDir(curDir, defDir); err != nil {
			return fmt.Errorf("数据回迁失败: %w", err)
		}
	}

	cfgPath := filepath.Join(defDir, "storage_config.json")
	_ = os.Remove(cfgPath)

	activeDirMu.Lock()
	cachedDir = defDir
	activeDirMu.Unlock()

	return nil
}

// CopyDir 递归复制源目录下的全部有效数据到目标目录
func CopyDir(src, dst string) error {
	src = filepath.Clean(src)
	dst = filepath.Clean(dst)
	if strings.EqualFold(src, dst) {
		return nil
	}

	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d == nil {
			return nil
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}

		targetPath := filepath.Join(dst, rel)
		name := d.Name()

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0700)
		}

		// 忽略临时文件、锁文件、SQLite WAL/SHM 临时文件以及主配置指针文件
		if strings.HasSuffix(name, ".lock") ||
			strings.HasPrefix(name, ".toolbox-") ||
			strings.HasSuffix(name, ".db-wal") ||
			strings.HasSuffix(name, ".db-shm") ||
			name == "storage_config.json" {
			return nil
		}

		return copyFile(path, targetPath)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func FormatBytes(bytes int64) string {
	if bytes <= 0 {
		return "0 B"
	}
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
