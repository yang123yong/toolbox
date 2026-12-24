package logviewer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (t *Tool) handleSelectFile(ctx context.Context, p Payload) (any, error) {
	defaultDir := ""
	if raw := strings.TrimSpace(p.Path); raw != "" {
		if info, err := os.Stat(raw); err == nil {
			if info.IsDir() {
				defaultDir = raw
			} else {
				defaultDir = filepath.Dir(raw)
			}
		}
	}
	selected, err := wailsRuntime.OpenFileDialog(ctx, wailsRuntime.OpenDialogOptions{
		DefaultDirectory: defaultDir,
		Title:            "选择要查看的日志文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "日志文件 (*.log;*.txt;*.out;*.jsonl)", Pattern: "*.log;*.txt;*.out;*.jsonl"},
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || selected == "" {
		return map[string]string{"path": ""}, nil
	}
	abs, err := filepath.Abs(selected)
	if err != nil {
		abs = selected
	}
	return map[string]string{"path": abs}, nil
}

func (t *Tool) handleOpen(ctx context.Context, p Payload) (any, error) {
	path, err := resolvePath(p.Path)
	if err != nil {
		return nil, err
	}
	f, info, err := openRegularFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	enc, err := resolveEncoding(f, info.Size(), p.Encoding)
	if err != nil {
		return nil, err
	}
	total, err := t.countLines(ctx, path, f, info)
	if err != nil {
		return nil, fmt.Errorf("统计行数失败: %w", err)
	}
	return FileMeta{
		Path:        path,
		Name:        filepath.Base(path),
		Size:        info.Size(),
		ModifiedAt:  info.ModTime().UnixMilli(),
		Encoding:    enc.Label,
		EncodingKey: enc.Key,
		TotalLines:  total,
	}, nil
}

func (t *Tool) handleTail(ctx context.Context, p Payload) (any, error) {
	path, err := resolvePath(p.Path)
	if err != nil {
		return nil, err
	}
	f, info, err := openRegularFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	size := info.Size()
	enc, err := resolveEncoding(f, size, p.Encoding)
	if err != nil {
		return nil, err
	}
	total, err := t.countLines(ctx, path, f, info)
	if err != nil {
		return nil, fmt.Errorf("统计行数失败: %w", err)
	}
	want := clampInt(p.Lines, defaultTailLines, maxTailLines)
	rawLines, fromOff, hasMore, err := readLastLines(ctx, f, size, want, maxLineBytes)
	if err != nil {
		return nil, fmt.Errorf("读取日志末尾失败: %w", err)
	}
	startNo := total - int64(len(rawLines)) + 1
	if startNo < 1 {
		startNo = 1
	}
	lines, truncated := buildLogLines(rawLines, startNo, enc.Key)
	return ChunkResult{
		Lines:       lines,
		TotalLines:  total,
		StartLine:   startNo,
		HasMore:     hasMore,
		FromOffset:  fromOff,
		ToOffset:    size,
		Size:        size,
		ModifiedAt:  info.ModTime().UnixMilli(),
		Encoding:    enc.Label,
		EncodingKey: enc.Key,
		Truncated:   truncated,
	}, nil
}

func (t *Tool) handleBefore(ctx context.Context, p Payload) (any, error) {
	path, err := resolvePath(p.Path)
	if err != nil {
		return nil, err
	}
	f, info, err := openRegularFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	size := info.Size()
	enc, err := resolveEncoding(f, size, p.Encoding)
	if err != nil {
		return nil, err
	}
	total, err := t.countLines(ctx, path, f, info)
	if err != nil {
		return nil, fmt.Errorf("统计行数失败: %w", err)
	}
	endOffset := p.EndOffset
	if endOffset < 0 {
		endOffset = 0
	}
	if endOffset > size {
		endOffset = size
	}
	base := ChunkResult{
		Lines:       []LogLine{},
		TotalLines:  total,
		FromOffset:  endOffset,
		ToOffset:    endOffset,
		Size:        size,
		ModifiedAt:  info.ModTime().UnixMilli(),
		Encoding:    enc.Label,
		EncodingKey: enc.Key,
	}
	if endOffset == 0 {
		return base, nil
	}
	want := clampInt(p.Lines, defaultTailLines, maxTailLines)
	rawLines, fromOff, hasMore, err := readLastLines(ctx, f, endOffset, want, maxLineBytes)
	if err != nil {
		return nil, fmt.Errorf("读取更早日志失败: %w", err)
	}
	endLine := p.EndLine
	if endLine <= 0 {
		endLine = total + 1
	}
	startNo := endLine - int64(len(rawLines))
	if startNo < 1 {
		startNo = 1
	}
	lines, truncated := buildLogLines(rawLines, startNo, enc.Key)
	base.Lines = lines
	base.StartLine = startNo
	base.HasMore = hasMore
	base.FromOffset = fromOff
	base.Truncated = truncated
	return base, nil
}

func (t *Tool) handleAround(ctx context.Context, p Payload) (any, error) {
	path, err := resolvePath(p.Path)
	if err != nil {
		return nil, err
	}
	f, info, err := openRegularFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	size := info.Size()
	enc, err := resolveEncoding(f, size, p.Encoding)
	if err != nil {
		return nil, err
	}
	total, err := t.countLines(ctx, path, f, info)
	if err != nil {
		return nil, fmt.Errorf("统计行数失败: %w", err)
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}
	if offset >= size {
		return nil, fmt.Errorf("定位位置已超出文件末尾（文件可能已被轮转或截断），请重新打开或搜索")
	}
	if p.LineNo <= 0 {
		return nil, fmt.Errorf("缺少定位行号")
	}
	before := clampInt(p.Before, defaultAroundLines, maxTailLines)
	after := clampInt(p.After, defaultAroundLines, maxTailLines)

	beforeRaw, beforeFrom, beforeHasMore, err := readLastLines(ctx, f, offset, before, maxLineBytes)
	if err != nil {
		return nil, fmt.Errorf("读取定位上下文失败: %w", err)
	}
	scanner, err := newLineScanner(f, offset, maxLineBytes)
	if err != nil {
		return nil, fmt.Errorf("读取定位上下文失败: %w", err)
	}
	forward := make([]rawLine, 0, after+1)
	for len(forward) < after+1 {
		rl, ok, err := scanner.next(ctx)
		if err != nil {
			return nil, fmt.Errorf("读取定位上下文失败: %w", err)
		}
		if !ok {
			break
		}
		cp := make([]byte, len(rl.raw))
		copy(cp, rl.raw)
		forward = append(forward, rawLine{raw: cp, off: rl.off, truncated: rl.truncated, complete: rl.complete})
	}
	allRaw := append(beforeRaw, forward...)
	startNo := p.LineNo - int64(len(beforeRaw))
	if startNo < 1 {
		startNo = 1
	}
	lines, truncated := buildLogLines(allRaw, startNo, enc.Key)
	fromOff := beforeFrom
	if len(beforeRaw) == 0 {
		fromOff = offset
	}
	return ChunkResult{
		Lines:       lines,
		TotalLines:  total,
		StartLine:   startNo,
		HasMore:     beforeHasMore,
		FromOffset:  fromOff,
		ToOffset:    scanner.offset(),
		Size:        size,
		ModifiedAt:  info.ModTime().UnixMilli(),
		Encoding:    enc.Label,
		EncodingKey: enc.Key,
		Truncated:   truncated,
	}, nil
}

func (t *Tool) handleSince(ctx context.Context, p Payload) (any, error) {
	path, err := resolvePath(p.Path)
	if err != nil {
		return nil, err
	}
	f, info, err := openRegularFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	size := info.Size()
	enc, err := resolveEncoding(f, size, p.Encoding)
	if err != nil {
		return nil, err
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}
	nextLine := p.LineNo
	if nextLine <= 0 {
		nextLine = 1
	}
	base := SinceResult{
		Lines:       []LogLine{},
		NextOffset:  offset,
		NextLine:    nextLine,
		Size:        size,
		ModifiedAt:  info.ModTime().UnixMilli(),
		Encoding:    enc.Label,
		EncodingKey: enc.Key,
	}
	if size < offset {
		base.Reset = true
		base.NextOffset = size
		base.NextLine = 1
		return base, nil
	}
	if size == offset {
		return base, nil
	}
	scanner, err := newLineScanner(f, offset, maxLineBytes)
	if err != nil {
		return nil, fmt.Errorf("读取新增日志失败: %w", err)
	}
	lines := make([]LogLine, 0, 16)
	lineNo := nextLine
	nextOffset := offset
	hasMore := false
	// 若起始偏移位于尚未换行的半行中间（例如末尾半行已在初始视图中展示），
	// 跳过该行剩余字节直到换行，避免把续写内容当成一条新行
	if offset > 0 {
		var prev [1]byte
		if pn, perr := f.ReadAt(prev[:], offset-1); perr == nil && pn == 1 && prev[0] != '\n' {
			for {
				rl, ok, skipErr := scanner.next(ctx)
				if skipErr != nil {
					return nil, fmt.Errorf("读取新增日志失败: %w", skipErr)
				}
				if !ok {
					base.NextOffset = scanner.offset()
					base.NextLine = lineNo
					return base, nil
				}
				if rl.complete {
					nextOffset = scanner.offset()
					break
				}
			}
		}
	}
	for {
		rl, ok, err := scanner.next(ctx)
		if err != nil {
			return nil, fmt.Errorf("读取新增日志失败: %w", err)
		}
		if !ok {
			nextOffset = scanner.offset()
			break
		}
		if !rl.complete {
			// 末尾尚未换行的半行先不输出，等写入完整后下一次轮询再读
			nextOffset = rl.off
			break
		}
		text, truncated := decodeLine(rl.raw, enc.Key, rl.truncated)
		lines = append(lines, LogLine{No: lineNo, Text: text, Off: rl.off, Truncated: truncated})
		lineNo++
		nextOffset = scanner.offset()
		if scanner.offset()-offset >= maxSinceBytes {
			hasMore = scanner.offset() < size
			break
		}
	}
	base.Lines = lines
	base.NextOffset = nextOffset
	base.NextLine = lineNo
	base.HasMore = hasMore
	return base, nil
}

func (t *Tool) handleSearch(ctx context.Context, p Payload) (any, error) {
	if strings.TrimSpace(p.Keyword) == "" {
		return nil, fmt.Errorf("请输入搜索关键字")
	}
	var re *regexp.Regexp
	if p.Regex {
		pattern := p.Keyword
		if !p.CaseSensitive {
			pattern = "(?i)" + pattern
		}
		compiled, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("正则表达式无效: %w", err)
		}
		re = compiled
	}

	path, err := resolvePath(p.Path)
	if err != nil {
		return nil, err
	}
	f, info, err := openRegularFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	size := info.Size()
	enc, err := resolveEncoding(f, size, p.Encoding)
	if err != nil {
		return nil, err
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}
	if offset > size {
		offset = size
	}
	startLine := p.LineNo
	if startLine <= 0 {
		startLine = 1
	}
	maxResults := clampInt(p.MaxResults, defaultSearchMax, maxSearchMax)
	result := SearchResult{
		Matches:     []LogLine{},
		NextOffset:  offset,
		NextLine:    startLine,
		Size:        size,
		Encoding:    enc.Label,
		EncodingKey: enc.Key,
	}
	if offset >= size {
		return result, nil
	}
	scanner, err := newLineScanner(f, offset, maxLineBytes)
	if err != nil {
		return nil, fmt.Errorf("搜索失败: %w", err)
	}
	matcher := newLineMatcher(p.Keyword, p.Regex, p.CaseSensitive, enc.Key, re)
	lineNo := startLine
	for {
		rl, ok, err := scanner.next(ctx)
		if err != nil {
			return nil, fmt.Errorf("搜索失败: %w", err)
		}
		if !ok {
			result.NextOffset = size
			result.NextLine = lineNo
			result.HasMore = false
			break
		}
		if matched, text, truncated := matcher.match(rl.raw, rl.truncated); matched {
			result.Matches = append(result.Matches, LogLine{No: lineNo, Text: text, Off: rl.off, Truncated: truncated})
			if len(result.Matches) >= maxResults {
				result.NextOffset = scanner.offset()
				result.NextLine = lineNo + 1
				result.HasMore = scanner.offset() < size
				lineNo++
				break
			}
		}
		lineNo++
	}
	result.ScannedLines = lineNo - startLine
	result.ScannedBytes = result.NextOffset - offset
	return result, nil
}
