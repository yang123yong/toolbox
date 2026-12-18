// capture_cache.go: 截图历史缓存文件管理，将历史截图暂存到用户缓存目录供前端按需加载，避免前端常驻多张全分辨率图片
package screenshot

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	captureCachePrefix        = "shot_"
	captureCacheSuffix        = ".png"
	captureCacheMaxAge        = 24 * time.Hour
	captureCachePruneInterval = 30 * time.Minute
)

var (
	captureCacheDirOverride string
	captureCacheSeq         uint64
	captureCachePruneMu     sync.Mutex
	captureCacheLastPrune   time.Time
)

func captureCacheDir() (string, error) {
	if captureCacheDirOverride != "" {
		if err := os.MkdirAll(captureCacheDirOverride, 0755); err != nil {
			return "", err
		}
		return captureCacheDirOverride, nil
	}
	base, err := os.UserCacheDir()
	if err != nil || strings.TrimSpace(base) == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "Toolbox", "screenshot-history")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func isValidCaptureCacheID(cacheID string) bool {
	if cacheID == "" || len(cacheID) > 96 {
		return false
	}
	if !strings.HasPrefix(cacheID, captureCachePrefix) || !strings.HasSuffix(cacheID, captureCacheSuffix) {
		return false
	}
	if filepath.Base(cacheID) != cacheID {
		return false
	}
	for _, r := range cacheID {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.' {
			continue
		}
		return false
	}
	return true
}

func captureCachePath(cacheID string) (string, error) {
	if !isValidCaptureCacheID(cacheID) {
		return "", errors.New("无效的截图缓存标识")
	}
	dir, err := captureCacheDir()
	if err != nil {
		return "", fmt.Errorf("获取截图缓存目录失败: %w", err)
	}
	return filepath.Join(dir, cacheID), nil
}

func extractDataURLBytes(dataURL string) ([]byte, error) {
	trimmed := strings.TrimSpace(dataURL)
	if trimmed == "" {
		return nil, errors.New("图像数据不能为空")
	}
	rawB64 := trimmed
	if idx := strings.Index(strings.ToLower(trimmed), ";base64,"); idx != -1 {
		rawB64 = trimmed[idx+8:]
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(rawB64))
	if err != nil {
		return nil, fmt.Errorf("解码图片 Base64 失败: %w", err)
	}
	return raw, nil
}

func saveCaptureToCache(dataURL string) (string, error) {
	raw, err := extractDataURLBytes(dataURL)
	if err != nil {
		return "", err
	}
	dir, err := captureCacheDir()
	if err != nil {
		return "", fmt.Errorf("获取截图缓存目录失败: %w", err)
	}
	pruneCaptureCacheIfNeeded(dir)
	cacheID := fmt.Sprintf("%s%d_%d%s", captureCachePrefix, time.Now().UnixNano(), atomic.AddUint64(&captureCacheSeq, 1), captureCacheSuffix)
	if err := os.WriteFile(filepath.Join(dir, cacheID), raw, 0644); err != nil {
		return "", fmt.Errorf("写入截图缓存失败: %w", err)
	}
	return cacheID, nil
}

func loadCaptureFromCache(cacheID string) (string, error) {
	path, err := captureCachePath(cacheID)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", errors.New("历史截图缓存已失效")
		}
		return "", fmt.Errorf("读取截图缓存失败: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw), nil
}

func releaseCaptureFromCache(cacheID string) error {
	path, err := captureCachePath(cacheID)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除截图缓存失败: %w", err)
	}
	return nil
}

// pruneCaptureCacheIfNeeded 定期清理异常退出遗留的过期截图缓存文件
func pruneCaptureCacheIfNeeded(dir string) {
	captureCachePruneMu.Lock()
	if !captureCacheLastPrune.IsZero() && time.Since(captureCacheLastPrune) < captureCachePruneInterval {
		captureCachePruneMu.Unlock()
		return
	}
	captureCacheLastPrune = time.Now()
	captureCachePruneMu.Unlock()

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-captureCacheMaxAge)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, captureCachePrefix) || !strings.HasSuffix(name, captureCacheSuffix) {
			continue
		}
		info, err := entry.Info()
		if err != nil || info.ModTime().After(cutoff) {
			continue
		}
		_ = os.Remove(filepath.Join(dir, name))
	}
}
