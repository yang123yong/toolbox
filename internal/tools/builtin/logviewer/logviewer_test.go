package logviewer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func callTool[T any](t *testing.T, tool *Tool, payload map[string]any) (T, error) {
	t.Helper()
	var zero T
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("序列化请求失败: %v", err)
	}
	res, err := tool.Run(context.Background(), string(data))
	if err != nil {
		return zero, err
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("序列化响应失败: %v", err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("反序列化响应失败: %v", err)
	}
	return out, nil
}

func writeFile(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	return path
}

func TestTailBeforeAndAround(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 1; i <= 1000; i++ {
		fmt.Fprintf(&sb, "2026-12-24 line %d\n", i)
	}
	path := writeFile(t, dir, "app.log", []byte(sb.String()))
	tool := New()

	meta, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": path})
	if err != nil {
		t.Fatalf("open 失败: %v", err)
	}
	if meta.TotalLines != 1000 || meta.Name != "app.log" || meta.EncodingKey != encodingUTF8 {
		t.Fatalf("open 元信息异常: %+v", meta)
	}
	if meta.Size != int64(sb.Len()) {
		t.Fatalf("文件大小异常: %d != %d", meta.Size, sb.Len())
	}

	tail, err := callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": path, "lines": 10})
	if err != nil {
		t.Fatalf("tail 失败: %v", err)
	}
	if len(tail.Lines) != 10 || tail.StartLine != 991 || !tail.HasMore {
		t.Fatalf("tail 结果异常: len=%d start=%d hasMore=%v", len(tail.Lines), tail.StartLine, tail.HasMore)
	}
	if tail.Lines[0].No != 991 || tail.Lines[0].Text != "2026-12-24 line 991" {
		t.Fatalf("tail 首行异常: %+v", tail.Lines[0])
	}
	if tail.Lines[9].No != 1000 || tail.Lines[9].Text != "2026-12-24 line 1000" {
		t.Fatalf("tail 末行异常: %+v", tail.Lines[9])
	}
	if tail.ToOffset != meta.Size {
		t.Fatalf("tail 结束偏移应等于文件大小: %d != %d", tail.ToOffset, meta.Size)
	}

	before, err := callTool[ChunkResult](t, tool, map[string]any{
		"action": ActionBefore, "path": path, "lines": 10,
		"endOffset": tail.Lines[0].Off, "endLine": tail.Lines[0].No,
	})
	if err != nil {
		t.Fatalf("before 失败: %v", err)
	}
	if len(before.Lines) != 10 || before.StartLine != 981 || before.Lines[0].No != 981 || before.Lines[9].No != 990 {
		t.Fatalf("before 结果异常: start=%d first=%+v last=%+v", before.StartLine, before.Lines[0], before.Lines[len(before.Lines)-1])
	}
	if !before.HasMore {
		t.Fatal("before 应仍有更早内容")
	}

	// 持续向前翻页直到文件开头
	cursor := before
	for pages := 0; cursor.HasMore && pages < 50; pages++ {
		cursor, err = callTool[ChunkResult](t, tool, map[string]any{
			"action": ActionBefore, "path": path, "lines": 100,
			"endOffset": cursor.Lines[0].Off, "endLine": cursor.Lines[0].No,
		})
		if err != nil {
			t.Fatalf("before 翻页失败: %v", err)
		}
	}
	if cursor.HasMore {
		t.Fatal("持续翻页后仍标记 hasMore")
	}
	if len(cursor.Lines) == 0 || cursor.Lines[0].No != 1 || cursor.Lines[0].Text != "2026-12-24 line 1" {
		t.Fatalf("应翻到文件第一行: %+v", cursor.Lines[0])
	}
	if cursor.FromOffset != 0 {
		t.Fatalf("到达文件开头后 fromOffset 应为 0，实际 %d", cursor.FromOffset)
	}

	// 搜索定位 + 上下文
	search, err := callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": "line 500",
	})
	if err != nil {
		t.Fatalf("search 失败: %v", err)
	}
	if len(search.Matches) != 1 || search.Matches[0].No != 500 {
		t.Fatalf("search 命中异常: %+v", search.Matches)
	}
	around, err := callTool[ChunkResult](t, tool, map[string]any{
		"action": ActionAround, "path": path, "offset": search.Matches[0].Off, "lineNo": 500,
		"before": 5, "after": 5,
	})
	if err != nil {
		t.Fatalf("around 失败: %v", err)
	}
	if len(around.Lines) != 11 || around.StartLine != 495 || around.Lines[0].No != 495 || around.Lines[10].No != 505 {
		t.Fatalf("around 结果异常: len=%d start=%d", len(around.Lines), around.StartLine)
	}
	if around.Lines[5].No != 500 || around.Lines[5].Text != "2026-12-24 line 500" {
		t.Fatalf("around 定位行异常: %+v", around.Lines[5])
	}
	if !around.HasMore {
		t.Fatal("around 应标记前面还有更早内容")
	}
}

func TestSearchPaginationAndRegex(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 1; i <= 30; i++ {
		if i%3 == 0 {
			fmt.Fprintf(&sb, "ERROR item %d\n", i)
		} else {
			fmt.Fprintf(&sb, "INFO item %d\n", i)
		}
	}
	path := writeFile(t, dir, "search.log", []byte(sb.String()))
	tool := New()

	var collected []int64
	offset := int64(0)
	lineNo := int64(1)
	for page := 0; page < 10; page++ {
		res, err := callTool[SearchResult](t, tool, map[string]any{
			"action": ActionSearch, "path": path, "keyword": "error",
			"maxResults": 4, "offset": offset, "lineNo": lineNo,
		})
		if err != nil {
			t.Fatalf("search 分页失败: %v", err)
		}
		for _, m := range res.Matches {
			collected = append(collected, m.No)
		}
		if !res.HasMore {
			break
		}
		offset = res.NextOffset
		lineNo = res.NextLine
	}
	want := []int64{3, 6, 9, 12, 15, 18, 21, 24, 27, 30}
	if len(collected) != len(want) {
		t.Fatalf("分页命中数量异常: %v", collected)
	}
	for i := range want {
		if collected[i] != want[i] {
			t.Fatalf("分页命中行号异常: %v", collected)
		}
	}

	// 区分大小写：大写关键字找不到小写 error
	cs, err := callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": "error", "caseSensitive": true,
	})
	if err != nil {
		t.Fatalf("search 大小写失败: %v", err)
	}
	if len(cs.Matches) != 0 || cs.HasMore {
		t.Fatalf("区分大小写应无命中: %+v", cs)
	}

	// 正则匹配
	re, err := callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": `item (2[0-9])`, "regex": true, "caseSensitive": true,
	})
	if err != nil {
		t.Fatalf("正则搜索失败: %v", err)
	}
	if len(re.Matches) != 10 || re.Matches[0].No != 20 || re.Matches[9].No != 29 {
		t.Fatalf("正则搜索结果异常: len=%d", len(re.Matches))
	}

	if _, err := callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": "(", "regex": true,
	}); err == nil || !strings.Contains(err.Error(), "正则表达式无效") {
		t.Fatalf("非法正则应报错，实际: %v", err)
	}
	if _, err := callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": "   ",
	}); err == nil || !strings.Contains(err.Error(), "请输入搜索关键字") {
		t.Fatalf("空关键字应报错，实际: %v", err)
	}
}

func TestSinceIncremental(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "live.log", []byte("a\nb\n"))
	tool := New()
	appendText := func(s string) {
		t.Helper()
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatalf("打开追加失败: %v", err)
		}
		if _, err := f.WriteString(s); err != nil {
			t.Fatalf("追加失败: %v", err)
		}
		_ = f.Close()
	}

	res, err := callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 4, "lineNo": 3})
	if err != nil {
		t.Fatalf("since 无新增失败: %v", err)
	}
	if len(res.Lines) != 0 || res.NextOffset != 4 || res.NextLine != 3 || res.Reset {
		t.Fatalf("无新增结果异常: %+v", res)
	}

	appendText("c\n")
	res, err = callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 4, "lineNo": 3})
	if err != nil {
		t.Fatalf("since 新增失败: %v", err)
	}
	if len(res.Lines) != 1 || res.Lines[0].No != 3 || res.Lines[0].Text != "c" || res.NextOffset != 6 || res.NextLine != 4 {
		t.Fatalf("新增一行结果异常: %+v", res)
	}

	// 写入尚未换行的半行：不应输出，偏移保持不变
	appendText("d")
	res, err = callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 6, "lineNo": 4})
	if err != nil {
		t.Fatalf("since 半行失败: %v", err)
	}
	if len(res.Lines) != 0 || res.NextOffset != 6 || res.NextLine != 4 {
		t.Fatalf("半行不应输出: %+v", res)
	}

	// 补上换行与后续内容
	appendText("e\n")
	res, err = callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 6, "lineNo": 4})
	if err != nil {
		t.Fatalf("since 补全半行失败: %v", err)
	}
	if len(res.Lines) != 1 || res.Lines[0].No != 4 || res.Lines[0].Text != "de" || res.NextOffset != 9 || res.NextLine != 5 {
		t.Fatalf("补全半行结果异常: %+v", res)
	}

	// 文件被截断/轮转：offset 超出文件大小应返回 reset
	if err := os.WriteFile(path, []byte("x\n"), 0o644); err != nil {
		t.Fatalf("重写文件失败: %v", err)
	}
	res, err = callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 9, "lineNo": 5})
	if err != nil {
		t.Fatalf("since reset 失败: %v", err)
	}
	if !res.Reset || res.NextOffset != 2 || res.NextLine != 1 {
		t.Fatalf("截断后应返回 reset: %+v", res)
	}
}

func TestEncodingDetection(t *testing.T) {
	dir := t.TempDir()
	tool := New()

	// GBK 文件
	gbkContent := "中文日志第一行\n第二行 ERROR 测试\n"
	encoded, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(gbkContent))
	if err != nil {
		t.Fatalf("GBK 编码失败: %v", err)
	}
	gbkPath := writeFile(t, dir, "gbk.log", encoded)
	meta, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": gbkPath})
	if err != nil {
		t.Fatalf("open GBK 失败: %v", err)
	}
	if meta.EncodingKey != encodingGBK || meta.Encoding != "GBK" || meta.TotalLines != 2 {
		t.Fatalf("GBK 识别异常: %+v", meta)
	}
	tail, err := callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": gbkPath, "lines": 10})
	if err != nil {
		t.Fatalf("tail GBK 失败: %v", err)
	}
	if len(tail.Lines) != 2 || tail.Lines[0].Text != "中文日志第一行" || tail.Lines[1].Text != "第二行 ERROR 测试" {
		t.Fatalf("GBK 解码异常: %+v", tail.Lines)
	}

	// 强制指定编码
	forced, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": gbkPath, "encoding": "utf-8"})
	if err != nil {
		t.Fatalf("强制编码失败: %v", err)
	}
	if forced.EncodingKey != encodingUTF8 {
		t.Fatalf("强制 UTF-8 未生效: %+v", forced)
	}

	// UTF-8 BOM 文件
	bomContent := append([]byte{0xEF, 0xBB, 0xBF}, []byte("bom line\nsecond\n")...)
	bomPath := writeFile(t, dir, "bom.log", bomContent)
	meta, err = callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": bomPath})
	if err != nil {
		t.Fatalf("open BOM 失败: %v", err)
	}
	if meta.EncodingKey != encodingUTF8 || meta.Encoding != "UTF-8 (BOM)" {
		t.Fatalf("BOM 识别异常: %+v", meta)
	}
	tail, err = callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": bomPath, "lines": 10})
	if err != nil {
		t.Fatalf("tail BOM 失败: %v", err)
	}
	if len(tail.Lines) != 2 || tail.Lines[0].Text != "bom line" {
		t.Fatalf("BOM 未去除或行数异常: %+v", tail.Lines)
	}

	// UTF-16 LE BOM 应明确拒绝
	utf16Path := writeFile(t, dir, "utf16.log", []byte{0xFF, 0xFE, 'a', 0x00, '\n', 0x00})
	if _, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": utf16Path}); err == nil || !strings.Contains(err.Error(), "UTF-16") {
		t.Fatalf("UTF-16 应报错，实际: %v", err)
	}

	// 含 NUL 的二进制文件应拒绝
	binPath := writeFile(t, dir, "bin.dat", []byte("abc\x00def\n"))
	if _, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": binPath}); err == nil || !strings.Contains(err.Error(), "二进制") {
		t.Fatalf("二进制文件应报错，实际: %v", err)
	}
}

func TestLongLineTruncationAndCRLF(t *testing.T) {
	dir := t.TempDir()
	tool := New()

	longASCII := strings.Repeat("x", maxLineBytes+500)
	path := writeFile(t, dir, "long.log", []byte(longASCII+"\nshort\r\n"))
	tail, err := callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": path, "lines": 2})
	if err != nil {
		t.Fatalf("tail 长行失败: %v", err)
	}
	if len(tail.Lines) != 2 {
		t.Fatalf("长行文件应返回 2 行，实际 %d", len(tail.Lines))
	}
	if !tail.Lines[0].Truncated || len(tail.Lines[0].Text) != maxLineBytes || !tail.Truncated {
		t.Fatalf("超长行截断异常: truncated=%v len=%d", tail.Lines[0].Truncated, len(tail.Lines[0].Text))
	}
	if tail.Lines[1].Text != "short" || tail.Lines[1].Truncated {
		t.Fatalf("CRLF 去 \\r 异常: %+v", tail.Lines[1])
	}

	// 单行取最后一行时不应被截断标记污染
	lastOnly, err := callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": path, "lines": 1})
	if err != nil {
		t.Fatalf("tail 最后一行失败: %v", err)
	}
	if len(lastOnly.Lines) != 1 || lastOnly.Lines[0].Text != "short" || lastOnly.Truncated {
		t.Fatalf("最后一行结果异常: %+v", lastOnly)
	}

	// 超长中文行截断后仍是合法 UTF-8，不出现替换符
	longCN := strings.Repeat("汉", 4000)
	cnPath := writeFile(t, dir, "long-cn.log", []byte(longCN+"\n"))
	cnTail, err := callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": cnPath, "lines": 1})
	if err != nil {
		t.Fatalf("tail 中文长行失败: %v", err)
	}
	if len(cnTail.Lines) != 1 || !cnTail.Lines[0].Truncated {
		t.Fatalf("中文长行应被截断: %+v", cnTail.Lines)
	}
	if !utf8.ValidString(cnTail.Lines[0].Text) || strings.Contains(cnTail.Lines[0].Text, "\uFFFD") {
		t.Fatal("中文长行截断后应保持合法 UTF-8")
	}

	// 搜索超长行同样返回截断文本
	search, err := callTool[SearchResult](t, tool, map[string]any{"action": ActionSearch, "path": path, "keyword": "xxxx"})
	if err != nil {
		t.Fatalf("搜索长行失败: %v", err)
	}
	if len(search.Matches) != 1 || !search.Matches[0].Truncated || len(search.Matches[0].Text) != maxLineBytes {
		t.Fatalf("搜索长行结果异常: %+v", search.Matches)
	}
}

func TestEmptyFileAndErrors(t *testing.T) {
	dir := t.TempDir()
	tool := New()

	emptyPath := writeFile(t, dir, "empty.log", nil)
	meta, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": emptyPath})
	if err != nil {
		t.Fatalf("open 空文件失败: %v", err)
	}
	if meta.TotalLines != 0 || meta.EncodingKey != encodingUTF8 {
		t.Fatalf("空文件元信息异常: %+v", meta)
	}
	tail, err := callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": emptyPath})
	if err != nil {
		t.Fatalf("tail 空文件失败: %v", err)
	}
	if len(tail.Lines) != 0 || tail.TotalLines != 0 || tail.HasMore || tail.FromOffset != 0 || tail.ToOffset != 0 {
		t.Fatalf("空文件 tail 结果异常: %+v", tail)
	}

	// 无末尾换行 + 无换行单行
	noTailPath := writeFile(t, dir, "notail.log", []byte("a\nb"))
	meta, err = callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": noTailPath})
	if err != nil {
		t.Fatalf("open 无末尾换行失败: %v", err)
	}
	if meta.TotalLines != 2 {
		t.Fatalf("无末尾换行行数应为 2，实际 %d", meta.TotalLines)
	}
	tail, err = callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": noTailPath, "lines": 5})
	if err != nil {
		t.Fatalf("tail 无末尾换行失败: %v", err)
	}
	if len(tail.Lines) != 2 || tail.Lines[0].Text != "a" || tail.Lines[1].Text != "b" || tail.HasMore {
		t.Fatalf("无末尾换行结果异常: %+v", tail)
	}

	singlePath := writeFile(t, dir, "single.log", []byte("only-one-line"))
	tail, err = callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": singlePath, "lines": 10})
	if err != nil {
		t.Fatalf("tail 单行失败: %v", err)
	}
	if len(tail.Lines) != 1 || tail.Lines[0].Text != "only-one-line" || tail.Lines[0].No != 1 || tail.TotalLines != 1 {
		t.Fatalf("单行文件结果异常: %+v", tail)
	}

	if _, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": filepath.Join(dir, "missing.log")}); err == nil || !strings.Contains(err.Error(), "文件不存在") {
		t.Fatalf("不存在文件应报错，实际: %v", err)
	}
	if _, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": dir}); err == nil || !strings.Contains(err.Error(), "目录") {
		t.Fatalf("目录路径应报错，实际: %v", err)
	}
	if _, err := callTool[FileMeta](t, tool, map[string]any{"action": ActionOpen, "path": "  "}); err == nil || !strings.Contains(err.Error(), "请提供日志文件路径") {
		t.Fatalf("空路径应报错，实际: %v", err)
	}
	if _, err := tool.Run(context.Background(), ""); err == nil || !strings.Contains(err.Error(), "参数解析失败") {
		t.Fatalf("空 payload 应报错，实际: %v", err)
	}
	if _, err := tool.Run(context.Background(), "{"); err == nil || !strings.Contains(err.Error(), "参数解析失败") {
		t.Fatalf("非法 JSON 应报错，实际: %v", err)
	}
	if _, err := callTool[ChunkResult](t, tool, map[string]any{"action": "unknown"}); err == nil || !strings.Contains(err.Error(), "不支持的操作") {
		t.Fatalf("未知 action 应报错，实际: %v", err)
	}
	if _, err := callTool[ChunkResult](t, tool, map[string]any{}); err == nil || !strings.Contains(err.Error(), "缺少 action") {
		t.Fatalf("缺少 action 应报错，实际: %v", err)
	}
	if _, err := callTool[ChunkResult](t, tool, map[string]any{"action": ActionAround, "path": noTailPath, "offset": 9999, "lineNo": 1}); err == nil || !strings.Contains(err.Error(), "超出文件末尾") {
		t.Fatalf("around 越界应报错，实际: %v", err)
	}
}

func TestSearchGBKAndKeywordModes(t *testing.T) {
	dir := t.TempDir()
	tool := New()
	content := "第一行 中文 错误 报告\n第二行 hello ERROR world\n第三行 普通日志内容\n"
	encoded, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(content))
	if err != nil {
		t.Fatalf("GBK 编码失败: %v", err)
	}
	path := writeFile(t, dir, "gbk-search.log", encoded)

	// 中文关键字区分大小写搜索
	res, err := callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": "错误", "caseSensitive": true,
	})
	if err != nil {
		t.Fatalf("GBK 中文搜索失败: %v", err)
	}
	if len(res.Matches) != 1 || res.Matches[0].No != 1 || res.Matches[0].Text != "第一行 中文 错误 报告" {
		t.Fatalf("GBK 中文搜索命中异常: %+v", res.Matches)
	}

	// ASCII 关键字大小写不敏感搜索（原始字节预筛 + 解码复核）
	res, err = callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": "error",
	})
	if err != nil {
		t.Fatalf("GBK ASCII 搜索失败: %v", err)
	}
	if len(res.Matches) != 1 || res.Matches[0].No != 2 || res.Matches[0].Text != "第二行 hello ERROR world" {
		t.Fatalf("GBK ASCII 搜索命中异常: %+v", res.Matches)
	}

	// 中文关键字大小写不敏感模式（退化为逐行解码匹配）
	res, err = callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": "普通",
	})
	if err != nil {
		t.Fatalf("GBK 中文忽略大小写搜索失败: %v", err)
	}
	if len(res.Matches) != 1 || res.Matches[0].No != 3 {
		t.Fatalf("GBK 中文忽略大小写命中异常: %+v", res.Matches)
	}

	// 不存在的关键字返回空结果且不报错
	res, err = callTool[SearchResult](t, tool, map[string]any{
		"action": ActionSearch, "path": path, "keyword": "NOT-EXISTS",
	})
	if err != nil || len(res.Matches) != 0 || res.HasMore {
		t.Fatalf("无命中结果异常: %+v err=%v", res, err)
	}
}

func TestSinceMidLineContinuation(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "partial.log", []byte("a\nb"))
	tool := New()
	appendText := func(s string) {
		t.Helper()
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatalf("打开追加失败: %v", err)
		}
		if _, err := f.WriteString(s); err != nil {
			t.Fatalf("追加失败: %v", err)
		}
		_ = f.Close()
	}

	// 末尾半行已由 tail 展示为第 2 行：补上换行不应多出一条空行
	appendText("\n")
	res, err := callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 3, "lineNo": 3})
	if err != nil {
		t.Fatalf("since 半行换行失败: %v", err)
	}
	if len(res.Lines) != 0 || res.NextOffset != 4 || res.NextLine != 3 {
		t.Fatalf("半行换行不应输出新行: %+v", res)
	}

	// 后续完整行正常输出为第 3 行
	appendText("c\n")
	res, err = callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 4, "lineNo": 3})
	if err != nil {
		t.Fatalf("since 后续行失败: %v", err)
	}
	if len(res.Lines) != 1 || res.Lines[0].No != 3 || res.Lines[0].Text != "c" || res.NextLine != 4 {
		t.Fatalf("后续行结果异常: %+v", res)
	}

	// 末尾半行先写入一半：等待换行后再输出，不拆成新行
	appendText("d")
	res, err = callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 6, "lineNo": 4})
	if err != nil {
		t.Fatalf("since 半行等待失败: %v", err)
	}
	if len(res.Lines) != 0 || res.NextOffset != 6 || res.NextLine != 4 {
		t.Fatalf("半行不应提前输出: %+v", res)
	}
	appendText("e\nf\n")
	res, err = callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path, "offset": 6, "lineNo": 4})
	if err != nil {
		t.Fatalf("since 多行失败: %v", err)
	}
	if len(res.Lines) != 2 || res.Lines[0].No != 4 || res.Lines[0].Text != "de" || res.Lines[1].No != 5 || res.Lines[1].Text != "f" {
		t.Fatalf("多行结果异常: %+v", res)
	}

	// 起始偏移位于行中间：跳过该行续写部分，只输出后续完整行
	path2 := writeFile(t, dir, "partial2.log", []byte("x\ny"))
	f2, err := os.OpenFile(path2, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("打开追加失败: %v", err)
	}
	if _, err := f2.WriteString("z\nw\n"); err != nil {
		t.Fatalf("追加失败: %v", err)
	}
	_ = f2.Close()
	res, err = callTool[SinceResult](t, tool, map[string]any{"action": ActionSince, "path": path2, "offset": 3, "lineNo": 3})
	if err != nil {
		t.Fatalf("since 行中间续写失败: %v", err)
	}
	if len(res.Lines) != 1 || res.Lines[0].No != 3 || res.Lines[0].Text != "w" || res.NextOffset != 7 || res.NextLine != 4 {
		t.Fatalf("行中间续写结果异常: %+v", res)
	}
}

func TestTailWindowBoundaryAlignedLines(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	line := strings.Repeat("x", 1023) + "\n" // 每行 1024 字节，256KB 窗口正好对齐行首
	for i := 1; i <= 1000; i++ {
		sb.WriteString(line)
	}
	path := writeFile(t, dir, "aligned.log", []byte(sb.String()))
	tool := New()

	tail, err := callTool[ChunkResult](t, tool, map[string]any{"action": ActionTail, "path": path, "lines": 300})
	if err != nil {
		t.Fatalf("tail 对齐窗口失败: %v", err)
	}
	if len(tail.Lines) != 300 || tail.Lines[0].No != 701 || tail.Lines[299].No != 1000 || !tail.HasMore {
		t.Fatalf("tail 对齐窗口结果异常: len=%d first=%+v", len(tail.Lines), tail.Lines[0])
	}
	if tail.FromOffset != 700*1024 {
		t.Fatalf("tail fromOffset 异常: %d", tail.FromOffset)
	}
	if len(tail.Lines[0].Text) != 1023 || tail.Lines[0].Truncated {
		t.Fatalf("1023 字节行不应被截断: len=%d truncated=%v", len(tail.Lines[0].Text), tail.Lines[0].Truncated)
	}

	before, err := callTool[ChunkResult](t, tool, map[string]any{
		"action": ActionBefore, "path": path, "lines": 200,
		"endOffset": tail.Lines[0].Off, "endLine": tail.Lines[0].No,
	})
	if err != nil {
		t.Fatalf("before 对齐窗口失败: %v", err)
	}
	if len(before.Lines) != 200 || before.Lines[0].No != 501 || before.Lines[199].No != 700 || !before.HasMore {
		t.Fatalf("before 对齐窗口结果异常: len=%d first=%+v last=%+v", len(before.Lines), before.Lines[0], before.Lines[len(before.Lines)-1])
	}
}

func TestContextCancelledAndInfo(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 0; i < 200; i++ {
		sb.WriteString("line\n")
	}
	path := writeFile(t, dir, "ctx.log", []byte(sb.String()))
	tool := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	data, _ := json.Marshal(map[string]any{"action": ActionOpen, "path": path})
	if _, err := tool.Run(ctx, string(data)); err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("已取消的上下文应中止扫描，实际: %v", err)
	}

	info := tool.Info()
	if info.ID != ToolID || info.Category != "text" || info.DocPath == "" || info.Runtime != "backend" {
		t.Fatalf("工具元信息异常: %+v", info)
	}
	if len(info.Keywords) == 0 || len(info.Tags) == 0 {
		t.Fatal("工具应填写 Keywords 与 Tags")
	}
}
