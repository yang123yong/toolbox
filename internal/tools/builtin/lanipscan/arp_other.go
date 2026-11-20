//go:build !windows

package lanipscan

func sendARPWin(ipStr string) (string, bool, int64) {
	return "", false, -1
}
