package sshclient

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTrimIncompleteUTF8Tail(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want []byte
	}{
		{"空数据", nil, nil},
		{"完整ASCII", []byte("hello"), []byte("hello")},
		{"完整中文", []byte("日志结束"), []byte("日志结束")},
		{"截断2字节字符", []byte{'a', 0xE4, 0xB8}, []byte{'a'}},
		{"截断3字节字符", []byte{0xE4, 0xB8}, []byte{}},
		{"截断4字节字符", []byte{'x', 0xF0, 0x9F, 0x98}, []byte{'x'}},
		{"完整4字节字符保留", []byte{'x', 0xF0, 0x9F, 0x98, 0x80}, []byte{'x', 0xF0, 0x9F, 0x98, 0x80}},
		{"中间非法但尾部ASCII", []byte{0xFF, 'a'}, []byte{0xFF, 'a'}},
	}
	for _, c := range cases {
		got := trimIncompleteUTF8Tail(c.in)
		if !bytes.Equal(got, c.want) {
			t.Errorf("%s: trimIncompleteUTF8Tail(%v) = %v，期望 %v", c.name, c.in, got, c.want)
		}
		if len(got) > 0 && !utf8.Valid(got) && utf8.Valid(c.in) {
			t.Errorf("%s: 结果应为合法 UTF-8", c.name)
		}
	}
}

func TestSFTPReadPreviewLimitAndUTF8Trim(t *testing.T) {
	root := t.TempDir()
	// 小文件：完整返回，不截断，并回报默认预览上限
	if err := os.WriteFile(filepath.Join(root, "small.txt"), []byte("hello 日志"), 0600); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	// 大文本文件：100 个 3 字节中文共 300 字节，maxBytes=100 会切在第 34 个字符中间
	bigText := strings.Repeat("中", 100)
	if err := os.WriteFile(filepath.Join(root, "big.txt"), []byte(bigText), 0600); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	// 二进制文件：含 NUL 字节
	if err := os.WriteFile(filepath.Join(root, "bin.dat"), []byte{0x00, 'E', 'L', 'F', 0x01, 0x02, 0x03}, 0600); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	client := startTestSFTPServer(t, root)

	tool := New()
	tool.mu.Lock()
	tool.sessions["s1"] = &SSHSession{ID: "s1", SFTPClient: client}
	tool.mu.Unlock()

	// 1. 小文件完整读取
	res, err := tool.sftpRead("s1", "small.txt", 0)
	if err != nil {
		t.Fatalf("读取小文件失败: %v", err)
	}
	if res["truncated"] != false || res["isBinary"] != false {
		t.Fatalf("小文件不应截断或判为二进制: %#v", res)
	}
	if res["content"] != "hello 日志" {
		t.Fatalf("小文件内容异常: %q", res["content"])
	}
	if res["maxBytes"] != int64(defaultPreviewMaxBytes) {
		t.Fatalf("默认预览上限应为 %d，实际 %v", defaultPreviewMaxBytes, res["maxBytes"])
	}
	if res["size"] != int64(len("hello 日志")) {
		t.Fatalf("应返回完整文件大小，实际 %v", res["size"])
	}

	// 2. 截断 + 回收末尾不完整 UTF-8 字节
	res, err = tool.sftpRead("s1", "big.txt", 100)
	if err != nil {
		t.Fatalf("读取大文件失败: %v", err)
	}
	if res["truncated"] != true {
		t.Fatalf("超过上限应标记 truncated: %#v", res)
	}
	content, _ := res["content"].(string)
	if len(content) != 99 || !utf8.ValidString(content) || strings.ContainsRune(content, utf8.RuneError) {
		t.Fatalf("截断内容应回收不完整字符，实际长度 %d 合法=%v", len(content), utf8.ValidString(content))
	}
	if content != strings.Repeat("中", 33) {
		t.Fatalf("截断内容应为 33 个完整汉字")
	}
	if res["maxBytes"] != int64(100) || res["size"] != int64(len(bigText)) {
		t.Fatalf("maxBytes/size 回报异常: %v / %v", res["maxBytes"], res["size"])
	}

	// 3. 二进制文件走 Base64 且不做 UTF-8 回收
	binRes, err := tool.sftpRead("s1", "bin.dat", 4)
	if err != nil {
		t.Fatalf("读取二进制文件失败: %v", err)
	}
	if binRes["isBinary"] != true || binRes["truncated"] != true {
		t.Fatalf("二进制文件应标记 isBinary/truncated: %#v", binRes)
	}
	decoded, err := base64.StdEncoding.DecodeString(binRes["content"].(string))
	if err != nil || !bytes.Equal(decoded, []byte{0x00, 'E', 'L', 'F'}) {
		t.Fatalf("二进制截断内容异常: %v %v", decoded, err)
	}

	// 4. 默认上限 3MB：超过 3MB 的 ASCII 文件仅返回前 3MB
	huge := strings.Repeat("a", defaultPreviewMaxBytes+10)
	if err := os.WriteFile(filepath.Join(root, "huge.log"), []byte(huge), 0600); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	hugeRes, err := tool.sftpRead("s1", "huge.log", 0)
	if err != nil {
		t.Fatalf("读取超大文件失败: %v", err)
	}
	if hugeRes["truncated"] != true {
		t.Fatal("超过 3MB 应标记 truncated")
	}
	if got := len(hugeRes["content"].(string)); got != defaultPreviewMaxBytes {
		t.Fatalf("默认应只返回前 %d 字节，实际 %d", defaultPreviewMaxBytes, got)
	}
	if hugeRes["size"] != int64(len(huge)) {
		t.Fatalf("应返回完整远端大小，实际 %v", hugeRes["size"])
	}
}

func TestDefaultPreviewMaxBytes(t *testing.T) {
	if defaultPreviewMaxBytes != 3*1024*1024 {
		t.Fatalf("预览上限应为 3MB（与前端请求值一致），实际 %d", defaultPreviewMaxBytes)
	}
}
