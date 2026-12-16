//go:build !windows

package screenshot

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// recognizeNativeOCR 在非 Windows 平台尝试调用系统原生离线 OCR：
// - macOS: 通过 /usr/bin/swift 调用系统内置 Vision (VNRecognizeTextRequest)
// - Linux: 若本机安装 tesseract 则自动调用 tesseract 离线识别
func recognizeNativeOCR(img *image.NRGBA) ([]ocrTextLine, string, error) {
	if img == nil {
		return nil, "", errors.New("OCR 输入图像不能为空")
	}

	tmp, err := os.CreateTemp("", "toolbox-ocr-*.png")
	if err != nil {
		return nil, "", fmt.Errorf("创建临时 OCR 图像失败: %w", err)
	}
	tmpPath := tmp.Name()
	if encErr := png.Encode(tmp, img); encErr != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return nil, "", fmt.Errorf("写入临时 OCR 图像失败: %w", encErr)
	}
	_ = tmp.Close()
	defer os.Remove(tmpPath)

	if runtime.GOOS == "darwin" {
		if swiftPath, err := exec.LookPath("swift"); err == nil {
			script := `import Vision
import AppKit
let url = URL(fileURLWithPath: CommandLine.arguments[1])
guard let img = NSImage(contentsOf: url),
      let cgImg = img.cgImage(forProposedRect: nil, context: nil, hints: nil) else {
    exit(2)
}
let req = VNRecognizeTextRequest()
req.recognitionLevel = .accurate
req.recognitionLanguages = ["zh-Hans", "en-US"]
req.usesLanguageCorrection = true
let handler = VNImageRequestHandler(cgImage: cgImg, options: [:])
try handler.perform([req])
let lines = (req.results ?? []).compactMap { $0.topCandidates(1).first?.string }
print(lines.joined(separator: "\n"))`
			cmd := exec.Command(swiftPath, "-e", script, tmpPath)
			var out bytes.Buffer
			cmd.Stdout = &out
			if runErr := cmd.Run(); runErr == nil {
				raw := strings.TrimSpace(out.String())
				if raw == "" {
					return nil, "Apple Vision (离线)", nil
				}
				lines := strings.Split(raw, "\n")
				outLines := make([]ocrTextLine, 0, len(lines))
				for _, l := range lines {
					outLines = append(outLines, ocrTextLine{text: l})
				}
				return outLines, "Apple Vision (离线)", nil
			}
		}
		return nil, "", errors.New("当前 macOS 环境缺少 swift/Vision 命令行支持，暂无法执行本地离线 OCR")
	}

	if tessPath, err := exec.LookPath("tesseract"); err == nil {
		cmd := exec.Command(tessPath, tmpPath, "stdout", "-l", "chi_sim+eng")
		var out bytes.Buffer
		cmd.Stdout = &out
		if runErr := cmd.Run(); runErr != nil {
			// 若未装 chi_sim 语言包则降级英文默认包
			out.Reset()
			cmdFallback := exec.Command(tessPath, tmpPath, "stdout")
			cmdFallback.Stdout = &out
			if fbErr := cmdFallback.Run(); fbErr != nil {
				return nil, "", fmt.Errorf("调用本地 tesseract 失败: %w", fbErr)
			}
		}
		raw := strings.TrimSpace(out.String())
		if raw == "" {
			return nil, "Tesseract OCR (离线)", nil
		}
		lines := strings.Split(raw, "\n")
		outLines := make([]ocrTextLine, 0, len(lines))
		for _, l := range lines {
			outLines = append(outLines, ocrTextLine{text: l})
		}
		return outLines, "Tesseract OCR (离线)", nil
	}

	return nil, "", errors.New("当前系统未检测到本地 OCR 引擎（Linux 请安装 tesseract-ocr）")
}
