package textdiff

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"toolbox/internal/tools"
)

func TestTextDiffInfo(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ID %q, got %q", ToolID, info.ID)
	}
	if info.Category != tools.CatText {
		t.Fatalf("expected Category %q, got %q", tools.CatText, info.Category)
	}
}

func TestTextDiffIdentical(t *testing.T) {
	tool := New()
	ctx := context.Background()

	text := "line 1\nline 2\nline 3"
	payload, _ := json.Marshal(Payload{
		Original: text,
		Modified: text,
	})

	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	diffRes := res.(DiffResult)
	if diffRes.Stats.Additions != 0 || diffRes.Stats.Deletions != 0 {
		t.Fatalf("expected 0 diffs, got +%d -%d", diffRes.Stats.Additions, diffRes.Stats.Deletions)
	}
	if diffRes.Stats.Unchanged != 3 {
		t.Fatalf("expected 3 unchanged lines, got %d", diffRes.Stats.Unchanged)
	}
}

func TestTextDiffChanges(t *testing.T) {
	tool := New()
	ctx := context.Background()

	orig := "apple\nbanana\ncherry"
	mod := "apple\nblueberry\ncherry\ndate"

	payload, _ := json.Marshal(Payload{
		Original: orig,
		Modified: mod,
	})

	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	diffRes := res.(DiffResult)
	// banana 被删 (-1)，blueberry 被增 (+1)，date 被增 (+1)
	if diffRes.Stats.Deletions != 1 {
		t.Errorf("expected 1 deletion, got %d", diffRes.Stats.Deletions)
	}
	if diffRes.Stats.Additions != 2 {
		t.Errorf("expected 2 additions, got %d", diffRes.Stats.Additions)
	}
	if diffRes.Stats.Unchanged != 2 {
		t.Errorf("expected 2 unchanged lines (apple, cherry), got %d", diffRes.Stats.Unchanged)
	}
}

func TestTextDiffOptions(t *testing.T) {
	tool := New()
	ctx := context.Background()

	orig := "HELLO   \nworld"
	mod := "hello\nworld"

	// 开启忽略大小写与忽略空白
	payload, _ := json.Marshal(Payload{
		Original:         orig,
		Modified:         mod,
		IgnoreWhitespace: true,
		IgnoreCase:       true,
	})

	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	diffRes := res.(DiffResult)
	if diffRes.Stats.Additions != 0 || diffRes.Stats.Deletions != 0 {
		t.Errorf("expected 0 diffs when ignoring whitespace and case, got +%d -%d", diffRes.Stats.Additions, diffRes.Stats.Deletions)
	}
}

func TestTextDiffLargeCommonPrefixSuffix(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 构造 3000 行几乎相同的文本，仅中间 1 行有差异：裁剪前后缀后应迅速完成对比
	var linesA, linesB []string
	for i := 0; i < 3000; i++ {
		linesA = append(linesA, fmt.Sprintf("common-line-%d", i))
		if i == 1500 {
			linesB = append(linesB, "modified-middle-line")
		} else {
			linesB = append(linesB, fmt.Sprintf("common-line-%d", i))
		}
	}

	payload, _ := json.Marshal(Payload{
		Original: strings.Join(linesA, "\n"),
		Modified: strings.Join(linesB, "\n"),
	})

	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("large prefix/suffix diff failed: %v", err)
	}
	diffRes := res.(DiffResult)
	if diffRes.Stats.Deletions != 1 || diffRes.Stats.Additions != 1 || diffRes.Stats.Unchanged != 2999 {
		t.Fatalf("unexpected stats: %+v", diffRes.Stats)
	}
}

func TestTextDiffInvalidActionAndCancel(t *testing.T) {
	tool := New()
	if _, err := tool.Run(context.Background(), `{"action":"bad","original":"a","modified":"b"}`); err == nil {
		t.Fatal("expected error for invalid action")
	}
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := tool.Run(cancelCtx, `{"action":"diff","original":"a","modified":"b"}`); err == nil {
		t.Fatal("expected error when context is canceled")
	}
}
