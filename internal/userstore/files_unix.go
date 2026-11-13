//go:build !windows

package userstore

import (
	"errors"
	"os"
	"syscall"
	"time"
)

func Lock(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() {
				_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
				_ = file.Close()
			}, nil
		}
		if (!errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN)) || time.Now().After(deadline) {
			file.Close()
			return nil, err
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func replaceFile(source, target string) error { return os.Rename(source, target) }

func GetDiskFreeSpace(path string) (string, error) {
	return "充足", nil
}
