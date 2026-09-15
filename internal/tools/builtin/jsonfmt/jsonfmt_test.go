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
