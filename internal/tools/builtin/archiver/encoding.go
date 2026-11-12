package archiver

import (
	"archive/zip"
	"bytes"
	"io"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// decodeZipEntryName 解码 ZIP 文件名，智能适配 UTF-8 与 GBK/GB18030/CP936 编码。
// Windows 中文环境下 WinRAR / 资源管理器压缩的文件常以 GBK 编码且未置位 bit 11。
func decodeZipEntryName(f *zip.File) string {
	raw := f.Name
	// 1. 若显式置位 UTF-8 标识 (bit 11: 0x800) 且字节流符合 UTF-8，直接使用
	if f.Flags&0x800 != 0 && utf8.ValidString(raw) {
		return raw
	}

	// 2. 若不属于有效 UTF-8，或者被标记为 NonUTF8，优先尝试作为 GB18030 解码
	if f.NonUTF8 || !utf8.ValidString(raw) {
		reader := transform.NewReader(bytes.NewReader([]byte(raw)), simplifiedchinese.GB18030.NewDecoder())
		decoded, err := io.ReadAll(reader)
		if err == nil && utf8.Valid(decoded) {
			return string(decoded)
		}
	}

	// 3. 兜底回退
	return raw
}

// decodeTarEntryName 解码 TAR 条目文件名，兼容 GBK/GB18030 与 UTF-8
func decodeTarEntryName(name string) string {
	if utf8.ValidString(name) {
		return name
	}
	reader := transform.NewReader(bytes.NewReader([]byte(name)), simplifiedchinese.GB18030.NewDecoder())
	decoded, err := io.ReadAll(reader)
	if err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}
	return name
}

