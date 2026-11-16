//go:build !windows

// connections_other.go: 非 Windows 平台的 Win32 API 占位桩实现
package portinspector

func getProcessMapNative() (map[int]string, error) {
	return nil, nil
}

func getProcessExePathNative(pid int) string {
	return ""
}

func getConnectionsNativeDirect() ([]PortItem, error) {
	return nil, nil
}
