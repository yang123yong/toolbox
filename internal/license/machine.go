package license

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// GetMachineID 获取当前机器的唯一硬件特征标识码
// 格式如：TBX-A1B2-C3D4-E5F6-7890
func GetMachineID() string {
	var rawId string

	if runtime.GOOS == "windows" {
		rawId = getWindowsMachineGuid()
	}

	// 结合主机名与系统信息兜底
	if rawId == "" {
		host, _ := os.Hostname()
		rawId = fmt.Sprintf("%s-%s-%s", host, runtime.GOOS, runtime.GOARCH)
	}

	// 统一做 SHA-256 哈希并取前 16 位字符作为格式化机器码
	hash := sha256.Sum256([]byte("TOOLBOX_SALT_2026_" + rawId))
	hexStr := strings.ToUpper(fmt.Sprintf("%x", hash))

	// 格式化为 TBX-XXXX-XXXX-XXXX-XXXX
	if len(hexStr) >= 16 {
		return fmt.Sprintf("TBX-%s-%s-%s-%s", hexStr[0:4], hexStr[4:8], hexStr[8:12], hexStr[12:16])
	}
	return "TBX-DEFAULT-DEVICE"
}

func getWindowsMachineGuid() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Cryptography`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()

	val, _, err := k.GetStringValue("MachineGuid")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(val)
}
