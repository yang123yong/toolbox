package codeeditor

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestCodeEditor_OpenFile_UTF8(t *testing.T) {
	tool := New()
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.js")

	content := "function hello() {\n  console.log('你好，世界');\n}\n"
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(Payload{Action: ActionOpenFile, FilePath: filePath})
	res, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("open file failed: %v", err)
	}

	result, ok := res.(*OpenFileResult)
	if !ok {
		t.Fatalf("invalid result type: %T", res)
	}

	if result.Content != content {
		t.Errorf("content mismatch: got %q, want %q", result.Content, content)
	}
	if result.Encoding != EncodingUTF8 {
		t.Errorf("expected encoding %s, got %s", EncodingUTF8, result.Encoding)
	}
	if result.LineEnding != LineEndingLF {
		t.Errorf("expected line ending %s, got %s", LineEndingLF, result.LineEnding)
	}
	if result.IsBinary {
		t.Errorf("expected text file, got isBinary = true")
	}
}

func TestCodeEditor_OpenFile_GBK(t *testing.T) {
	tool := New()
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "gbk_test.txt")

	rawChinese := "这是GBK中文编码的日志内容\r\n第二行内容\r\n"
	gbkBytes, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte(rawChinese))
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filePath, gbkBytes, 0644); err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(Payload{Action: ActionOpenFile, FilePath: filePath})
	res, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("open file failed: %v", err)
	}

	result := res.(*OpenFileResult)
	if result.Encoding != EncodingGBK {
		t.Errorf("expected GBK encoding, got %s", result.Encoding)
	}
	if result.LineEnding != LineEndingCRLF {
		t.Errorf("expected CRLF line ending, got %s", result.LineEnding)
	}
	if !strings.Contains(result.Content, "这是GBK中文编码的日志内容") {
		t.Errorf("GBK decoding failed, got content: %q", result.Content)
	}
}

func TestCodeEditor_SaveFile_GBK_And_CRLF(t *testing.T) {
	tool := New()
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "saved_gbk.txt")

	textToSave := "测试GBK保存\n第二行"
	payload, _ := json.Marshal(Payload{
		Action:     ActionSaveFile,
		FilePath:   filePath,
		Content:    textToSave,
		Encoding:   EncodingGBK,
		LineEnding: LineEndingCRLF,
		Create:     true,
	})

	res, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("save file failed: %v", err)
	}

	saveRes := res.(*SaveFileResult)
	if saveRes.Encoding != EncodingGBK || saveRes.LineEnding != LineEndingCRLF {
		t.Errorf("unexpected save result metadata: %+v", saveRes)
	}

	// 重新读取磁盘真实数据验证
	diskBytes, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal(err)
	}

	// 确认包含 CRLF
	if !strings.Contains(string(diskBytes), "\r\n") {
		t.Errorf("saved file does not contain CRLF")
	}

	// 用 GBK 解码验证文本一致性
	decoded, _ := simplifiedchinese.GB18030.NewDecoder().Bytes(diskBytes)
	if !strings.Contains(string(decoded), "测试GBK保存\r\n第二行") {
		t.Errorf("decoded content mismatch: %q", string(decoded))
	}
}

func TestCodeEditor_BinaryDetection(t *testing.T) {
	tool := New()
	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "binary.bin")

	binData := []byte{0x7F, 0x45, 0x4C, 0x46, 0x00, 0x01, 0x02} // ELF 头部含 0x00
	if err := os.WriteFile(binPath, binData, 0644); err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(Payload{Action: ActionOpenFile, FilePath: binPath})
	res, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatal(err)
	}

	result := res.(*OpenFileResult)
	if !result.IsBinary {
		t.Errorf("expected binary file detection to be true")
	}
}

func TestCodeEditor_NonExistentFile(t *testing.T) {
	tool := New()
	payload, _ := json.Marshal(Payload{Action: ActionOpenFile, FilePath: "C:\\non_existent_file_12345.txt"})
	_, err := tool.Run(context.Background(), string(payload))
	if err == nil {
		t.Errorf("expected error for non-existent file, got nil")
	}
}

func TestCodeEditor_SaveAndOpen_UTF16LE_And_UTF8BOM(t *testing.T) {
	tool := New()
	tmpDir := t.TempDir()

	// 1. UTF-16 LE（同时验证 "UTF-16LE" 别名和 "UTF-16 LE" 规范名）
	utf16Path := filepath.Join(tmpDir, "utf16le.txt")
	savePayload, _ := json.Marshal(Payload{
		Action:     ActionSaveFile,
		FilePath:   utf16Path,
		Content:    "Hello\n世界",
		Encoding:   "UTF-16LE",
		LineEnding: LineEndingLF,
		Create:     true,
	})
	if _, err := tool.Run(context.Background(), string(savePayload)); err != nil {
		t.Fatalf("save UTF-16LE failed: %v", err)
	}
	openPayload, _ := json.Marshal(Payload{Action: ActionOpenFile, FilePath: utf16Path})
	res, err := tool.Run(context.Background(), string(openPayload))
	if err != nil {
		t.Fatalf("open UTF-16LE failed: %v", err)
	}
	opened := res.(*OpenFileResult)
	if opened.Encoding != EncodingUTF16LE {
		t.Errorf("expected encoding %q, got %q", EncodingUTF16LE, opened.Encoding)
	}
	if opened.IsBinary {
		t.Errorf("UTF-16 LE 文本文件不应被判定为二进制文件")
	}
	if opened.Content != "Hello\n世界" {
		t.Errorf("content mismatch: got %q", opened.Content)
	}

	// 3. UTF-16 LE + CRLF：解码后应正确识别换行符（而非被 0x00 字节误判为 LF）
	utf16CrlfPath := filepath.Join(tmpDir, "utf16le_crlf.txt")
	saveCrlfPayload, _ := json.Marshal(Payload{
		Action:     ActionSaveFile,
		FilePath:   utf16CrlfPath,
		Content:    "第一行\n第二行",
		Encoding:   EncodingUTF16LE,
		LineEnding: LineEndingCRLF,
		Create:     true,
	})
	if _, err := tool.Run(context.Background(), string(saveCrlfPayload)); err != nil {
		t.Fatalf("save UTF-16LE CRLF failed: %v", err)
	}
	openCrlfPayload, _ := json.Marshal(Payload{Action: ActionOpenFile, FilePath: utf16CrlfPath})
	resCrlf, err := tool.Run(context.Background(), string(openCrlfPayload))
	if err != nil {
		t.Fatalf("open UTF-16LE CRLF failed: %v", err)
	}
	openedCrlf := resCrlf.(*OpenFileResult)
	if openedCrlf.IsBinary {
		t.Errorf("UTF-16 LE CRLF 文件不应被判定为二进制文件")
	}
	if openedCrlf.LineEnding != LineEndingCRLF {
		t.Errorf("expected line ending %q, got %q", LineEndingCRLF, openedCrlf.LineEnding)
	}
	if openedCrlf.TotalLines != 2 {
		t.Errorf("expected 2 lines, got %d", openedCrlf.TotalLines)
	}

	// 2. UTF-8 BOM
	bomPath := filepath.Join(tmpDir, "bom.txt")
	bomPayload, _ := json.Marshal(Payload{
		Action:     ActionSaveFile,
		FilePath:   bomPath,
		Content:    "BOM文本",
		Encoding:   EncodingUTF8BOM,
		LineEnding: LineEndingCRLF,
		Create:     true,
	})
	if _, err := tool.Run(context.Background(), string(bomPayload)); err != nil {
		t.Fatalf("save UTF-8 BOM failed: %v", err)
	}
	openBom, _ := json.Marshal(Payload{Action: ActionOpenFile, FilePath: bomPath})
	resBom, err := tool.Run(context.Background(), string(openBom))
	if err != nil {
		t.Fatalf("open UTF-8 BOM failed: %v", err)
	}
	if resBom.(*OpenFileResult).Encoding != EncodingUTF8BOM {
		t.Errorf("expected %q, got %q", EncodingUTF8BOM, resBom.(*OpenFileResult).Encoding)
	}
}
