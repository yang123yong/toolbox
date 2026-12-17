// Package userstore provides private, atomic files and cross-process coordination.
package userstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func WriteFile(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".toolbox-*.tmp")
	if err != nil {
		return err
	}
	temp := f.Name()
	defer os.Remove(temp)
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return replaceFile(temp, path)
}

// Resolve rejects root deletion, traversal, alternate streams and link traversal.
// Backends must check paths even when the UI normally sends trusted node IDs.
func Resolve(root, relative string, allowRoot bool) (string, error) {
	relative = strings.ReplaceAll(relative, "\\", "/")
	if relative == "" || relative == "." {
		if !allowRoot {
			return "", errors.New("不能操作存储根目录")
		}
		relative = "."
	}
	if strings.Contains(relative, ":") || strings.HasPrefix(relative, "/") || !filepath.IsLocal(filepath.FromSlash(relative)) {
		return "", errors.New("文件路径超出允许范围")
	}
	for _, part := range strings.Split(relative, "/") {
		if part == ".." {
			return "", errors.New("文件路径不能包含父目录")
		}
	}
	base, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	target := filepath.Join(base, filepath.FromSlash(relative))
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || (!allowRoot && rel == ".") {
		return "", errors.New("文件路径超出允许范围")
	}
	// The root's ancestors may themselves be Windows directory junctions.
	for ancestor := base; ; ancestor = filepath.Dir(ancestor) {
		if runtime.GOOS == "darwin" && (ancestor == "/var" || ancestor == "/tmp" || ancestor == "/etc") {
			if parent := filepath.Dir(ancestor); parent == ancestor {
				break
			}
			continue
		}
		info, e := os.Lstat(ancestor)
		if e != nil && !errors.Is(e, os.ErrNotExist) {
			return "", e
		}
		if e == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("存储目录不能通过链接访问")
		}
		if parent := filepath.Dir(ancestor); parent == ancestor {
			break
		}
	}
	current := base
	parts := append([]string{"."}, strings.Split(rel, string(filepath.Separator))...)
	for _, part := range parts {
		current = filepath.Join(current, part)
		info, statErr := os.Lstat(current)
		if errors.Is(statErr, os.ErrNotExist) {
			continue
		}
		if statErr != nil {
			return "", statErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("不允许通过链接操作文件: %s", part)
		}
	}
	return target, nil
}
