package logviewer

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

const (
	encodingUTF8 = "utf-8"
	encodingGBK  = "gbk"

	defaultTailLines   = 500
	maxTailLines       = 5000
	defaultAroundLines = 200
	defaultSearchMax   = 200
	maxSearchMax       = 1000
	maxLineBytes       = 8 * 1024         // 单行最多展示的字节数，超出截断
	initialWindowBytes = 256 * 1024       // 从尾部向前扫描的初始窗口
	maxWindowBytes     = 64 * 1024 * 1024 // 单次回读窗口上限
	maxSinceBytes      = 1024 * 1024      // 实时跟踪单次增量上限
	sampleBytes        = 64 * 1024        // 编码识别采样字节数
	maxCountCache      = 16               // 行数统计缓存条目上限
)

// rawLine 是从文件中读出的原始行（尚未解码）。
type rawLine struct {
	raw       []byte
	off       int64 // 行起始字节偏移
	truncated bool  // 是否因超过 maxLineBytes 被截断
	complete  bool  // 是否以换行符结束（末尾无换行的半行视为不完整）
}

// encodingInfo 描述识别或指定的编码。
type encodingInfo struct {
	Label string
	Key   string
}

// lineScanner 以固定缓冲区从指定偏移逐行流式扫描文件，避免整文件载入内存。
type lineScanner struct {
	reader    *bufio.Reader
	off       int64 // 下一行起始字节偏移
	maxLine   int
	pending   []byte
	truncated bool
}

func newLineScanner(f *os.File, startOffset int64, maxLine int) (*lineScanner, error) {
	if _, err := f.Seek(startOffset, io.SeekStart); err != nil {
		return nil, err
	}
	return &lineScanner{
		reader:  bufio.NewReaderSize(f, 256*1024),
		off:     startOffset,
		maxLine: maxLine,
	}, nil
}

func (s *lineScanner) offset() int64 { return s.off }

func (s *lineScanner) appendChunk(chunk []byte) {
	if len(chunk) == 0 {
		return
	}
	if len(s.pending) >= s.maxLine {
		s.truncated = true
		return
	}
	remain := s.maxLine - len(s.pending)
	if len(chunk) > remain {
		s.pending = append(s.pending, chunk[:remain]...)
		s.truncated = true
		return
	}
	s.pending = append(s.pending, chunk...)
}

// next 读取下一行；ok=false 表示已到达文件末尾且无剩余内容。
// 返回的 rawLine.raw 复用内部缓冲区，调用方应在下一次 next 调用前完成解码或复制。
func (s *lineScanner) next(ctx context.Context) (rawLine, bool, error) {
	lineOff := s.off
	s.pending = s.pending[:0]
	s.truncated = false
	for {
		if err := ctx.Err(); err != nil {
			return rawLine{}, false, err
		}
		chunk, err := s.reader.ReadSlice('\n')
		if len(chunk) > 0 {
			s.off += int64(len(chunk))
			if err == nil {
				s.appendChunk(chunk[:len(chunk)-1])
				return rawLine{raw: s.pending, off: lineOff, truncated: s.truncated, complete: true}, true, nil
			}
			if errors.Is(err, bufio.ErrBufferFull) {
				s.appendChunk(chunk)
				continue
			}
			s.appendChunk(chunk)
			if errors.Is(err, io.EOF) {
				return rawLine{raw: s.pending, off: lineOff, truncated: s.truncated}, true, nil
			}
			return rawLine{}, false, err
		}
		if errors.Is(err, io.EOF) {
			return rawLine{}, false, nil
		}
		if err != nil {
			return rawLine{}, false, err
		}
	}
}

func makeRawLine(raw []byte, off int64, maxLine int) rawLine {
	truncated := false
	if len(raw) > maxLine {
		raw = raw[:maxLine]
		truncated = true
	}
	cp := make([]byte, len(raw))
	copy(cp, raw)
	return rawLine{raw: cp, off: off, truncated: truncated, complete: true}
}

// decodeLine 把原始行字节按指定编码解码为展示文本，去除行尾 \r 与行首 BOM。
func decodeLine(raw []byte, key string, truncated bool) (string, bool) {
	raw = bytes.TrimSuffix(raw, []byte{'\r'})
	if key == encodingGBK {
		out, _, _ := transform.Bytes(simplifiedchinese.GBK.NewDecoder(), raw)
		return string(out), truncated
	}
	if truncated {
		// 截断可能落在 UTF-8 多字节字符中间，回收末尾不完整字节
		for i := 0; i < 4 && len(raw) > 0 && !utf8.Valid(raw); i++ {
			raw = raw[:len(raw)-1]
		}
	}
	s := string(raw)
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "\uFFFD")
	}
	s = strings.TrimPrefix(s, "\uFEFF")
	return s, truncated
}

// buildLogLines 把原始行列表转换为带行号的展示行。
func buildLogLines(rawLines []rawLine, startNo int64, key string) ([]LogLine, bool) {
	out := make([]LogLine, 0, len(rawLines))
	anyTruncated := false
	for i, rl := range rawLines {
		text, truncated := decodeLine(rl.raw, key, rl.truncated)
		if truncated {
			anyTruncated = true
		}
		out = append(out, LogLine{
			No:        startNo + int64(i),
			Text:      text,
			Off:       rl.off,
			Truncated: truncated,
		})
	}
	return out, anyTruncated
}

// readLastLines 从 endOffset 向前读取最多 want 行完整行（按 \n 切分）。
// 返回的 fromOffset 为第一行的起始偏移，hasMore 表示 fromOffset 之前仍有内容。
func readLastLines(ctx context.Context, f *os.File, endOffset int64, want, maxLine int) ([]rawLine, int64, bool, error) {
	if endOffset <= 0 || want <= 0 {
		return nil, 0, false, nil
	}
	window := int64(initialWindowBytes)
	for {
		if err := ctx.Err(); err != nil {
			return nil, 0, false, err
		}
		if window > endOffset {
			window = endOffset
		}
		if window > maxWindowBytes {
			window = maxWindowBytes
		}
		start := endOffset - window
		buf := make([]byte, window)
		n, readErr := f.ReadAt(buf, start)
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return nil, 0, false, readErr
		}
		buf = buf[:n]
		segStart := 0
		if start > 0 {
			// 仅当 start 落在某行中间时才跳过开头的半行，避免误丢刚好对齐行首的完整行
			var prev [1]byte
			if pn, perr := f.ReadAt(prev[:], start-1); perr == nil && pn == 1 && prev[0] != '\n' {
				idx := bytes.IndexByte(buf, '\n')
				if idx < 0 {
					if window >= maxWindowBytes {
						// 极端情况：单行长度超过回读窗口上限，放弃继续向前
						return nil, endOffset, true, nil
					}
					window *= 2
					continue
				}
				segStart = idx + 1
			}
		}
		candidates := make([]rawLine, 0, want)
		pos := segStart
		for pos < len(buf) {
			nl := bytes.IndexByte(buf[pos:], '\n')
			if nl < 0 {
				candidates = append(candidates, makeRawLine(buf[pos:], start+int64(pos), maxLine))
				pos = len(buf)
				break
			}
			candidates = append(candidates, makeRawLine(buf[pos:pos+nl], start+int64(pos), maxLine))
			pos += nl + 1
		}
		if len(candidates) >= want || start == 0 || window >= maxWindowBytes {
			if len(candidates) > want {
				candidates = candidates[len(candidates)-want:]
			}
			from := endOffset
			if len(candidates) > 0 {
				from = candidates[0].off
			}
			return candidates, from, from > 0, nil
		}
		window *= 2
		if window > maxWindowBytes {
			window = maxWindowBytes
		}
	}
}

func normalizeEncodingKey(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "utf-8", "utf8", "utf-8 bom", "utf-8-bom":
		return encodingUTF8
	case "gbk", "gb2312", "gb18030":
		return encodingGBK
	}
	return ""
}

func encodingLabel(key string) string {
	if key == encodingGBK {
		return "GBK"
	}
	return "UTF-8"
}

// validUTF8Sample 判断采样是否为合法 UTF-8（允许末尾被截断在多字节字符中间）。
func validUTF8Sample(sample []byte) bool {
	if utf8.Valid(sample) {
		return true
	}
	for cut := 1; cut <= 3 && cut < len(sample); cut++ {
		if utf8.Valid(sample[:len(sample)-cut]) {
			return true
		}
	}
	return false
}

// validGBKSample 判断采样能否按 GBK 正常解码（允许末尾被截断）。
func validGBKSample(sample []byte) bool {
	for cut := 0; cut <= 2 && cut < len(sample); cut++ {
		part := sample[:len(sample)-cut]
		out, err := simplifiedchinese.GBK.NewDecoder().Bytes(part)
		if err == nil && !bytes.ContainsRune(out, utf8.RuneError) {
			return true
		}
	}
	return false
}

// detectEncoding 通过文件头部采样识别编码；UTF-16 与二进制文件返回明确错误。
func detectEncoding(f *os.File, size int64) (encodingInfo, error) {
	if size <= 0 {
		return encodingInfo{Label: "UTF-8", Key: encodingUTF8}, nil
	}
	sampleLen := int64(sampleBytes)
	if size < sampleLen {
		sampleLen = size
	}
	sample := make([]byte, sampleLen)
	n, err := f.ReadAt(sample, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return encodingInfo{}, fmt.Errorf("读取文件头部失败: %w", err)
	}
	sample = sample[:n]
	if len(sample) >= 2 {
		if sample[0] == 0xFF && sample[1] == 0xFE {
			return encodingInfo{}, fmt.Errorf("检测到 UTF-16 LE 编码，当前仅支持 UTF-8 / GBK 文本日志，请先转换为 UTF-8 再查看")
		}
		if sample[0] == 0xFE && sample[1] == 0xFF {
			return encodingInfo{}, fmt.Errorf("检测到 UTF-16 BE 编码，当前仅支持 UTF-8 / GBK 文本日志，请先转换为 UTF-8 再查看")
		}
	}
	head := sample
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return encodingInfo{}, fmt.Errorf("该文件包含二进制内容（检测到 NUL 字节），无法按文本日志查看")
	}
	control := 0
	for _, b := range head {
		if b == 0x1B {
			continue // 忽略 ANSI 转义序列起始符
		}
		if b < 0x09 || (b >= 0x0E && b < 0x20) {
			control++
		}
	}
	if len(head) > 0 && control*3 > len(head) {
		return encodingInfo{}, fmt.Errorf("该文件看起来是二进制文件，无法按文本日志查看")
	}
	if len(sample) >= 3 && sample[0] == 0xEF && sample[1] == 0xBB && sample[2] == 0xBF {
		return encodingInfo{Label: "UTF-8 (BOM)", Key: encodingUTF8}, nil
	}
	if validUTF8Sample(sample) {
		return encodingInfo{Label: "UTF-8", Key: encodingUTF8}, nil
	}
	if validGBKSample(sample) {
		return encodingInfo{Label: "GBK", Key: encodingGBK}, nil
	}
	return encodingInfo{Label: "UTF-8", Key: encodingUTF8}, nil
}

// resolveEncoding 优先使用前端指定的编码，否则自动识别。
func resolveEncoding(f *os.File, size int64, override string) (encodingInfo, error) {
	if key := normalizeEncodingKey(override); key != "" {
		return encodingInfo{Label: encodingLabel(key), Key: key}, nil
	}
	return detectEncoding(f, size)
}

// countLinesInFile 流式统计 [0, limit) 范围内的行数。
func countLinesInFile(ctx context.Context, f *os.File, limit int64) (int64, error) {
	if limit <= 0 {
		return 0, nil
	}
	buf := make([]byte, 1<<20)
	var count, read int64
	var lastByte byte
	for read < limit {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		want := int64(len(buf))
		if limit-read < want {
			want = limit - read
		}
		n, err := f.ReadAt(buf[:want], read)
		if n > 0 {
			count += int64(bytes.Count(buf[:n], []byte{'\n'}))
			lastByte = buf[n-1]
			read += int64(n)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, err
		}
		if n == 0 {
			break
		}
	}
	if read > 0 && lastByte != '\n' {
		count++
	}
	return count, nil
}

// countLines 带缓存地统计文件总行数（缓存键包含路径、大小与修改时间）。
func (t *Tool) countLines(ctx context.Context, path string, f *os.File, info os.FileInfo) (int64, error) {
	key := fmt.Sprintf("%s|%d|%d", path, info.Size(), info.ModTime().UnixNano())
	t.mu.Lock()
	entry, ok := t.lineCounts[key]
	t.mu.Unlock()
	if ok {
		return entry.lineCount, nil
	}
	lines, err := countLinesInFile(ctx, f, info.Size())
	if err != nil {
		return 0, err
	}
	t.mu.Lock()
	if len(t.lineCounts) >= maxCountCache {
		t.lineCounts = make(map[string]lineCountEntry)
	}
	t.lineCounts[key] = lineCountEntry{size: info.Size(), modNano: info.ModTime().UnixNano(), lineCount: lines}
	t.mu.Unlock()
	return lines, nil
}

func clampInt(value, def, max int) int {
	if value <= 0 {
		return def
	}
	if value > max {
		return max
	}
	return value
}

// rawMatchMode 描述搜索时对原始行字节的预筛方式。
type rawMatchMode int

const (
	rawMatchNone rawMatchMode = iota
	rawMatchExact
	rawMatchFoldASCII
)

// lineMatcher 封装搜索匹配逻辑：
//   - 普通关键字优先在原始字节上预筛（UTF-8 直接匹配；GBK 把关键字转成 GBK 字节），
//     只有命中的行才解码，避免对每一行都做解码与大小写折叠；
//   - 正则表达式在 UTF-8 下直接匹配原始字节，命中后再解码展示；
//   - 无法安全预筛的情况（非 ASCII 关键字的大小写不敏感匹配）回退到逐行解码匹配。
type lineMatcher struct {
	encodingKey   string
	keyword       string
	lowerKey      string
	caseSensitive bool
	needle        []byte
	rawMode       rawMatchMode
	verifyDecoded bool
	regex         *regexp.Regexp
	rawRegex      bool
}

func isASCIIBytes(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return false
		}
	}
	return true
}

func lowerASCII(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + 32
	}
	return b
}

// containsASCIIFold 在 hay 中查找 needle 的 ASCII 大小写不敏感匹配（非 ASCII 字节按原样比较）。
func containsASCIIFold(hay, needle []byte) bool {
	n := len(needle)
	if n == 0 {
		return true
	}
	if len(hay) < n {
		return false
	}
	first := lowerASCII(needle[0])
	limit := len(hay) - n
	for i := 0; i <= limit; i++ {
		if lowerASCII(hay[i]) != first {
			continue
		}
		ok := true
		for j := 1; j < n; j++ {
			if lowerASCII(hay[i+j]) != lowerASCII(needle[j]) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func newLineMatcher(keyword string, isRegex, caseSensitive bool, encKey string, re *regexp.Regexp) *lineMatcher {
	m := &lineMatcher{
		encodingKey:   encKey,
		keyword:       keyword,
		lowerKey:      strings.ToLower(keyword),
		caseSensitive: caseSensitive,
		regex:         re,
	}
	if isRegex {
		m.rawRegex = encKey == encodingUTF8
		return m
	}
	var needle []byte
	if encKey == encodingGBK {
		encoded, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(keyword))
		if err != nil || len(encoded) == 0 {
			return m
		}
		needle = encoded
		// GBK 双字节字符的尾字节可能落在 ASCII 区间，原始字节命中后需按解码文本复核
		m.verifyDecoded = true
	} else {
		needle = []byte(keyword)
	}
	m.needle = needle
	if caseSensitive {
		m.rawMode = rawMatchExact
	} else if isASCIIBytes(needle) {
		m.rawMode = rawMatchFoldASCII
	}
	return m
}

// match 判断原始行是否命中，命中时返回解码后的文本。
func (m *lineMatcher) match(raw []byte, truncated bool) (bool, string, bool) {
	if m.regex != nil {
		if m.rawRegex && !m.regex.Match(raw) {
			return false, "", false
		}
		text, tr := decodeLine(raw, m.encodingKey, truncated)
		if m.regex.MatchString(text) {
			return true, text, tr
		}
		return false, "", false
	}
	if m.rawMode != rawMatchNone {
		var hit bool
		if m.rawMode == rawMatchExact {
			hit = bytes.Contains(raw, m.needle)
		} else {
			hit = containsASCIIFold(raw, m.needle)
		}
		if !hit {
			return false, "", false
		}
		text, tr := decodeLine(raw, m.encodingKey, truncated)
		if m.verifyDecoded {
			lowerText := strings.ToLower(text)
			if m.caseSensitive {
				if !strings.Contains(text, m.keyword) {
					return false, "", false
				}
			} else if !strings.Contains(lowerText, m.lowerKey) {
				return false, "", false
			}
		}
		return true, text, tr
	}
	text, tr := decodeLine(raw, m.encodingKey, truncated)
	if m.caseSensitive {
		return strings.Contains(text, m.keyword), text, tr
	}
	return strings.Contains(strings.ToLower(text), m.lowerKey), text, tr
}

func resolvePath(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", fmt.Errorf("请提供日志文件路径")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("解析文件路径失败: %w", err)
	}
	return abs, nil
}

func openRegularFile(path string) (*os.File, os.FileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("文件不存在: %s", path)
		}
		if os.IsPermission(err) {
			return nil, nil, fmt.Errorf("没有权限读取文件: %s", path)
		}
		return nil, nil, fmt.Errorf("打开文件失败: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, nil, fmt.Errorf("读取文件信息失败: %w", err)
	}
	if info.IsDir() {
		_ = f.Close()
		return nil, nil, fmt.Errorf("所选路径是目录，请选择具体的日志文件")
	}
	if !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, nil, fmt.Errorf("仅支持查看普通文件")
	}
	return f, info, nil
}
