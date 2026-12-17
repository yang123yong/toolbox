//go:build windows

package userstore

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
)

// Lock 对锁文件加独占字节锁，让多个进程串行访问共享数据。
// 锁文件首次创建时，并发 CreateFile 可能瞬时返回 ERROR_ACCESS_DENIED 或
// ERROR_SHARING_VIOLATION；锁被占用时返回 ERROR_LOCK_VIOLATION。
// 这些都属于可恢复的竞争，在超时前重试。
func Lock(path string) (func(), error) {
	deadline := time.Now().Add(2 * time.Second)
	for {
		unlock, err := tryLock(path)
		if err == nil {
			return unlock, nil
		}
		if !isRetryableLockError(err) || time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func tryLock(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	overlapped := &windows.Overlapped{}
	err = windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, overlapped)
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return func() {
		_ = windows.UnlockFileEx(windows.Handle(file.Fd()), 0, 1, 0, overlapped)
		_ = file.Close()
	}, nil
}

func isRetryableLockError(err error) bool {
	return errors.Is(err, windows.ERROR_LOCK_VIOLATION) ||
		errors.Is(err, windows.ERROR_SHARING_VIOLATION) ||
		errors.Is(err, windows.ERROR_ACCESS_DENIED)
}

func replaceFile(source, target string) error {
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}

func GetDiskFreeSpace(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "未知", err
	}
	vol := filepath.VolumeName(abs)
	if vol == "" {
		vol = "C:"
	}
	root := vol + `\`
	ptr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return "未知", err
	}
	var freeBytes, totalBytes, totalFreeBytes uint64
	err = windows.GetDiskFreeSpaceEx(ptr, &freeBytes, &totalBytes, &totalFreeBytes)
	if err != nil {
		return "未知", err
	}
	return FormatBytes(int64(freeBytes)), nil
}
