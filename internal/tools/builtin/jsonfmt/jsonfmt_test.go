package jsonfmt

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunFormat(t *testing.T) {
	tool := New()

	payload, _ := json.Marshal(Payload{Input: `{"a":1,"b":[2,3]}`, Indent: 2, Mode: ModeFormat})
	got, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("Run 返回错误: %v", err)
	}

	res, ok := got.(*Result)
	if !ok {
		t.Fatalf("返回类型异常: %T", got)
	}
	if !strings.Contains(res.Output, "\n") {
		t.Fatalf("期望格式化后的多行输出，实际: %q", res.Output)
	}
	if res.Bytes == 0 {
		t.Fatal("期望输出字节数大于 0")
	}
}

func TestRunCompact(t *testing.T) {
	tool := New()

	payload, _ := json.Marshal(Payload{Input: "{\n  \"a\": 1\n}", Mode: ModeCompact})
	got, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("Run 返回错误: %v", err)
	}

	res := got.(*Result)
	if res.Output != `{"a":1}` {
		t.Fatalf("压缩结果不符合预期: %q", res.Output)
	}
}

func TestRunEmptyInput(t *testing.T) {
	tool := New()

	payload, _ := json.Marshal(Payload{Input: "   "})
	if _, err := tool.Run(context.Background(), string(payload)); err == nil {
		t.Fatal("空输入应当返回错误")
	}
}

func TestRunSortKeysPreservesBigIntAndHTML(t *testing.T) {
	tool := New()

	raw := `{"z":1,"id":9007199254740993,"a":{"d":"x&y","c":2}}`
	payload, _ := json.Marshal(Payload{Input: raw, Indent: 2, Mode: ModeFormat, SortKeys: true})
	got, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("Run 返回错误: %v", err)
	}

	res := got.(*Result)
	if !strings.Contains(res.Output, `"id": 9007199254740993`) {
		t.Fatalf("大整数精度丢失: %s", res.Output)
	}
	if !strings.Contains(res.Output, `"x&y"`) {
		t.Fatalf("HTML 字符不应被转义: %s", res.Output)
	}
	idxA := strings.Index(res.Output, `"a"`)
	idxID := strings.Index(res.Output, `"id"`)
	idxZ := strings.Index(res.Output, `"z"`)
	if !(idxA >= 0 && idxA < idxID && idxID < idxZ) {
		t.Fatalf("Key 顺序未正确排序: %s", res.Output)
	}
}

func TestRunRepairLooseJSON(t *testing.T) {
	tool := New()

	loose := "\uFEFF{\n  // 注释\n  foo: 'bar\\'baz',\n  /* 块注释 */ list: [1, 2,],\n  ok: True,\n  empty: None,\n}"
	payload, _ := json.Marshal(Payload{Input: loose, Indent: 2, Mode: ModeRepair})
	got, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("Run repair 返回错误: %v", err)
	}

	res := got.(*Result)
	var check map[string]any
	if err := json.Unmarshal([]byte(res.Output), &check); err != nil {
		t.Fatalf("修复结果非合法 JSON: %v\n%s", err, res.Output)
	}
	if check["foo"] != "bar'baz" || check["ok"] != true || check["empty"] != nil {
		t.Fatalf("修复字段值不符合预期: %#v", check)
	}
}

func TestRunInvalidMode(t *testing.T) {
	tool := New()
	payload, _ := json.Marshal(Payload{Input: `{"a":1}`, Mode: "invalid-mode"})
	if _, err := tool.Run(context.Background(), string(payload)); err == nil {
		t.Fatal("未知 mode 应当返回错误")
	}
}
