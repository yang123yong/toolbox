//go:build windows

package pet

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

const (
	lockRetryInterval = 20 * time.Millisecond
	lockTimeout       = 2 * time.Second
)

// lockStore 对锁文件加独占字节锁，让多个进程串行读写宠物存档。
// 锁文件首次创建时，并发 CreateFile 可能瞬时返回 ERROR_ACCESS_DENIED 或
// ERROR_SHARING_VIOLATION；锁被占用时返回 ERROR_LOCK_VIOLATION。
// 这些都属于可恢复的竞争，在超时前重试。
func lockStore(path string) (func(), error) {
	deadline := time.Now().Add(lockTimeout)
	for {
		unlock, err := tryLockStore(path)
		if err == nil {
			return unlock, nil
		}
		if !isRetryableLockError(err) || time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(lockRetryInterval)
	}
}

func tryLockStore(path string) (func(), error) {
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
