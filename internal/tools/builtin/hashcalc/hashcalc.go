// Package hashcalc 提供「Hash 计算器」工具模块：
//   - 文本哈希计算（MD5、SHA-1、SHA-224、SHA-256、SHA-384、SHA-512、CRC32），支持盐值加盐（前缀/后缀）
//   - 本地文件哈希流式计算（大文件分片缓冲，不占用额外内存）
//   - 支持调用 Windows 原生文件选择对话框
package hashcalc

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/tools"
)

const ToolID = "hash-calc"

const (
	ActionCalcText   = "calc-text"
	ActionCalcFile   = "calc-file"
	ActionCalcBytes  = "calc-bytes"
	ActionSelectFile = "select-file"
)

type Payload struct {
	Action     string `json:"action"`
	Text       string `json:"text,omitempty"`
	Salt       string `json:"salt,omitempty"`
	SaltPos    string `json:"saltPos,omitempty"` // "none" | "prefix" | "suffix"
	FilePath   string `json:"filePath,omitempty"`
	DataBase64 string `json:"dataBase64,omitempty"` // 拖拽文件的 Base64 内容
	FileName   string `json:"fileName,omitempty"`   // 拖拽文件名
}

type TextHashResult struct {
	Length int    `json:"length"` // 字节长度
	MD5    string `json:"md5"`
	SHA1   string `json:"sha1"`
	SHA224 string `json:"sha224"`
	SHA256 string `json:"sha256"`
	SHA384 string `json:"sha384"`
	SHA512 string `json:"sha512"`
	CRC32  string `json:"crc32"`
}

type FileHashResult struct {
	FilePath          string `json:"filePath"`
	FileName          string `json:"fileName"`
	FileSize          int64  `json:"fileSize"`
	FileSizeFormatted string `json:"fileSizeFormatted"`
	MD5               string `json:"md5"`
	SHA1              string `json:"sha1"`
	SHA224            string `json:"sha224"`
	SHA256            string `json:"sha256"`
	SHA384            string `json:"sha384"`
	SHA512            string `json:"sha512"`
	CRC32             string `json:"crc32"`
}

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "Hash 计算器",
		Description: "文本与文件哈希摘要计算（MD5、SHA-1/256/512、CRC32），支持加盐与哈希一致性比对",
		Category:    tools.CatCrypto,
		Tags:        []string{"Hash", "哈希", "MD5", "SHA256", "SHA1", "SHA512", "CRC32", "摘要", "校验"},
		Keywords: []string{
			"hash", "md5", "sha1", "sha256", "sha512", "crc32", "digest", "checksum",
			"哈希", "散列", "文件校验", "校验和",
		},
		Icon:     "lock",
		Order:    10,
		DocPath:  "docs/Hash计算器使用说明.md",
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		Degraded: "纯本地离线计算，文件按数据流分块计算摘要",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionCalcText:
		return t.calcTextHash(p.Text, p.Salt, p.SaltPos), nil

	case ActionCalcFile:
		return t.calcFileHash(ctx, p.FilePath)

	case ActionCalcBytes:
		return t.calcBytesHash(ctx, p.DataBase64, p.FileName)

	case ActionSelectFile:
		return t.selectFile(ctx, p.FilePath)

	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

func calcHMAC(newHash func() hash.Hash, key, data []byte) string {
	mac := hmac.New(newHash, key)
	_, _ = mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil))
}

func (t *Tool) calcTextHash(rawText, salt, saltPos string) TextHashResult {
	inputBytes := []byte(rawText)
	if saltPos == "hmac" {
		keyBytes := []byte(salt)
		return TextHashResult{
			Length: len(inputBytes),
			MD5:    calcHMAC(md5.New, keyBytes, inputBytes),
			SHA1:   calcHMAC(sha1.New, keyBytes, inputBytes),
			SHA224: calcHMAC(sha256.New224, keyBytes, inputBytes),
			SHA256: calcHMAC(sha256.New, keyBytes, inputBytes),
			SHA384: calcHMAC(sha512.New384, keyBytes, inputBytes),
			SHA512: calcHMAC(sha512.New, keyBytes, inputBytes),
			CRC32:  "",
		}
	}

	finalStr := rawText
	if salt != "" {
		if saltPos == "prefix" {
			finalStr = salt + rawText
		} else if saltPos == "suffix" {
			finalStr = rawText + salt
		}
	}
	bytesData := []byte(finalStr)

	m := md5.Sum(bytesData)
	s1 := sha1.Sum(bytesData)
	s224 := sha256.Sum224(bytesData)
	s256 := sha256.Sum256(bytesData)
	s384 := sha512.Sum384(bytesData)
	s512 := sha512.Sum512(bytesData)
	c32 := crc32.ChecksumIEEE(bytesData)

	return TextHashResult{
		Length: len(inputBytes),
		MD5:    hex.EncodeToString(m[:]),
		SHA1:   hex.EncodeToString(s1[:]),
		SHA224: hex.EncodeToString(s224[:]),
		SHA256: hex.EncodeToString(s256[:]),
		SHA384: hex.EncodeToString(s384[:]),
		SHA512: hex.EncodeToString(s512[:]),
		CRC32:  fmt.Sprintf("%08X", c32),
	}
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (cr *ctxReader) Read(p []byte) (int, error) {
	if cr.ctx != nil {
		if err := cr.ctx.Err(); err != nil {
			return 0, err
		}
	}
	return cr.r.Read(p)
}

type digestSet struct {
	md5    string
	sha1   string
	sha224 string
	sha256 string
	sha384 string
	sha512 string
	crc32  string
}

// computeDigests 单趟流式计算全部摘要，供文件与内存字节共用。
func computeDigests(ctx context.Context, r io.Reader) (digestSet, error) {
	hMD5 := md5.New()
	hSHA1 := sha1.New()
	hSHA224 := sha256.New224()
	hSHA256 := sha256.New()
	hSHA384 := sha512.New384()
	hSHA512 := sha512.New()
	hCRC32 := crc32.NewIEEE()

	mw := io.MultiWriter(hMD5, hSHA1, hSHA224, hSHA256, hSHA384, hSHA512, hCRC32)

	buf := make([]byte, 64*1024) // 64KB 缓冲区
	if _, err := io.CopyBuffer(mw, &ctxReader{ctx: ctx, r: r}, buf); err != nil {
		return digestSet{}, err
	}

	return digestSet{
		md5:    hex.EncodeToString(hMD5.Sum(nil)),
		sha1:   hex.EncodeToString(hSHA1.Sum(nil)),
		sha224: hex.EncodeToString(hSHA224.Sum(nil)),
		sha256: hex.EncodeToString(hSHA256.Sum(nil)),
		sha384: hex.EncodeToString(hSHA384.Sum(nil)),
		sha512: hex.EncodeToString(hSHA512.Sum(nil)),
		crc32:  fmt.Sprintf("%08X", hCRC32.Sum32()),
	}, nil
}

func (t *Tool) calcFileHash(ctx context.Context, filePath string) (*FileHashResult, error) {
	if strings.TrimSpace(filePath) == "" {
		return nil, fmt.Errorf("文件路径不能为空")
	}

	cleanPath := filepath.Clean(filePath)
	info, err := os.Stat(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("读取文件信息失败: %w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("指定的路径是目录，请选择文件")
	}

	file, err := os.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	digests, err := computeDigests(ctx, file)
	if err != nil {
		return nil, fmt.Errorf("计算文件哈希出错: %w", err)
	}

	return &FileHashResult{
		FilePath:          cleanPath,
		FileName:          filepath.Base(cleanPath),
		FileSize:          info.Size(),
		FileSizeFormatted: formatFileSize(info.Size()),
		MD5:               digests.md5,
		SHA1:              digests.sha1,
		SHA224:            digests.sha224,
		SHA256:            digests.sha256,
		SHA384:            digests.sha384,
		SHA512:            digests.sha512,
		CRC32:             digests.crc32,
	}, nil
}

// calcBytesHash 计算前端拖拽文件（Base64 传输）的哈希摘要。
func (t *Tool) calcBytesHash(ctx context.Context, dataBase64, fileName string) (*FileHashResult, error) {
	if strings.TrimSpace(dataBase64) == "" {
		return nil, fmt.Errorf("文件内容不能为空")
	}
	data, err := base64.StdEncoding.DecodeString(dataBase64)
	if err != nil {
		return nil, fmt.Errorf("文件内容解码失败: %w", err)
	}
	if strings.TrimSpace(fileName) == "" {
		fileName = "dropped-file"
	}

	digests, err := computeDigests(ctx, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("计算文件哈希出错: %w", err)
	}

	size := int64(len(data))
	return &FileHashResult{
		FileName:          filepath.Base(fileName),
		FileSize:          size,
		FileSizeFormatted: formatFileSize(size),
		MD5:               digests.md5,
		SHA1:              digests.sha1,
		SHA224:            digests.sha224,
		SHA256:            digests.sha256,
		SHA384:            digests.sha384,
		SHA512:            digests.sha512,
		CRC32:             digests.crc32,
	}, nil
}

func (t *Tool) selectFile(ctx context.Context, defaultPath string) (map[string]any, error) {
	var selected string
	var err error

	defaultDir := ""
	if defaultPath != "" {
		defaultDir = filepath.Dir(defaultPath)
	}

	if ctx != nil {
		selected, err = wailsRuntime.OpenFileDialog(ctx, wailsRuntime.OpenDialogOptions{
			DefaultDirectory: defaultDir,
			Title:            "选择要计算哈希的文件",
		})
	}

	if err != nil || selected == "" {
		return map[string]any{"filePath": defaultPath, "cancelled": true}, nil
	}

	absSelected, _ := filepath.Abs(selected)
	return map[string]any{"filePath": absSelected, "cancelled": false}, nil
}

func formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
