// Package cryptohash 提供「加密与哈希」工具模块：
//   - 哈希摘要计算：MD5（32位 / 16位）、SHA-1、SHA-256、SHA-512
//   - 密钥哈希：HMAC-SHA256
//   - 编解码转换：Base64 编码/解码、URL 编码/解码、Hex 十六进制转换
package cryptohash

import (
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
	"net/url"
	"strings"

	"toolbox/internal/tools"
)

const ToolID = "crypto-hash"

const (
	ActionCalc = "calc"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "加密与哈希",
		Description: "常用哈希计算与编解码工具：支持 MD5、SHA-1、SHA-256、SHA-512、HMAC-SHA256、Base64 编解码与 URL 编解码",
		Category:    tools.CatCrypto, // 归入「加密与哈希」分类
		Tags:        []string{"加密", "哈希", "hash", "md5", "sha256", "hmac", "base64", "urlencode"},
		Keywords: []string{
			"加密", "哈希", "hash", "md5", "sha1", "sha256", "sha512", "hmac", "hmac-sha256",
			"base64", "base64编码", "base64解码", "url编码", "url解码", "urlencode", "urldecode", "hex",
		},
		Icon:     "lock",
		Order:    10,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "",
		Degraded: "纯算法逻辑，离线完全正常使用",
	}
}

type Payload struct {
	Action  string `json:"action"`
	Text    string `json:"text"`    // 明文文本
	HmacKey string `json:"hmacKey"` // HMAC 密钥
}

type HashResult struct {
	InputText    string `json:"inputText"`
	MD5          string `json:"md5"`
	MD5Upper     string `json:"md5Upper"`
	MD5_16       string `json:"md516"`
	SHA1         string `json:"sha1"`
	SHA256       string `json:"sha256"`
	SHA512       string `json:"sha512"`
	HMACSHA256   string `json:"hmacSha256"`
	Base64Encode string `json:"base64Encode"`
	Base64Decode string `json:"base64Decode"`
	Base64Err    string `json:"base64Err"`
	URLEncode    string `json:"urlEncode"`
	URLDecode    string `json:"urlDecode"`
	HexEncode    string `json:"hexEncode"`
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	return calculateHashes(p.Text, p.HmacKey), nil
}

func calculateHashes(inputText, hmacKey string) *HashResult {
	data := []byte(inputText)

	// 1. MD5
	md5Bytes := md5.Sum(data)
	md5Hex := hex.EncodeToString(md5Bytes[:])
	md5Upper := strings.ToUpper(md5Hex)
	md516 := md5Hex[8:24]

	// 2. SHA-1
	sha1Bytes := sha1.Sum(data)
	sha1Hex := hex.EncodeToString(sha1Bytes[:])

	// 3. SHA-256
	sha256Bytes := sha256.Sum256(data)
	sha256Hex := hex.EncodeToString(sha256Bytes[:])

	// 4. SHA-512
	sha512Bytes := sha512.Sum512(data)
	sha512Hex := hex.EncodeToString(sha512Bytes[:])

	// 5. HMAC-SHA256
	var hmacHex string
	if hmacKey != "" {
		mac := hmac.New(sha256.New, []byte(hmacKey))
		mac.Write(data)
		hmacHex = hex.EncodeToString(mac.Sum(nil))
	} else {
		mac := hmac.New(sha256.New, []byte(""))
		mac.Write(data)
		hmacHex = hex.EncodeToString(mac.Sum(nil))
	}

	// 6. Base64 编解码
	b64Encode := base64.StdEncoding.EncodeToString(data)
	var b64Decode, b64Err string
	decodedB64, err := base64.StdEncoding.DecodeString(strings.TrimSpace(inputText))
	if err == nil {
		b64Decode = string(decodedB64)
	} else {
		b64Err = "输入不是有效的 Base64 编码"
	}

	// 7. URL 编解码
	urlEnc := url.QueryEscape(inputText)
	urlDec, err := url.QueryUnescape(inputText)
	if err != nil {
		urlDec = inputText
	}

	// 8. Hex 十六进制编码
	hexEnc := hex.EncodeToString(data)

	return &HashResult{
		InputText:    inputText,
		MD5:          md5Hex,
		MD5Upper:     md5Upper,
		MD5_16:       md516,
		SHA1:         sha1Hex,
		SHA256:       sha256Hex,
		SHA512:       sha512Hex,
		HMACSHA256:   hmacHex,
		Base64Encode: b64Encode,
		Base64Decode: b64Decode,
		Base64Err:    b64Err,
		URLEncode:    urlEnc,
		URLDecode:    urlDec,
		HexEncode:    hexEnc,
	}
}
