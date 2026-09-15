package timestampconv

import (
	"context"
	"testing"
)

func TestTimestampConvTool(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != "timestamp-conv" {
		t.Fatalf("Tool ID 应为 timestamp-conv，实际为 %s", info.ID)
	}

	// 1. 测试获取当前时间戳
	resNow, err := tool.Run(context.Background(), `{"action":"now","timezone":"UTC"}`)
	if err != nil {
		t.Fatalf("Action now 执行失败: %v", err)
	}
	dataNow, ok := resNow.(*ConvertResult)
	if !ok {
		t.Fatalf("返回结果类型不匹配")
	}
	if dataNow.TimestampSec <= 0 {
		t.Errorf("当前秒级时间戳应大于 0")
	}

	// 2. 测试时间戳转日期 (s)
	resDate, err := tool.Run(context.Background(), `{"action":"timestamp-to-date","timestamp":"1700000000","unit":"s","timezone":"UTC"}`)
	if err != nil {
		t.Fatalf("Action timestamp-to-date 执行失败: %v", err)
	}
	dataDate := resDate.(*ConvertResult)
	if dataDate.Formatted != "2023-11-14 22:13:20.000" {
		t.Errorf("格式化结果不匹配，期望 2023-11-14 22:13:20.000，实际 %s", dataDate.Formatted)
	}

	// 3. 测试日期转时间戳
	resTS, err := tool.Run(context.Background(), `{"action":"date-to-timestamp","dateStr":"2023-11-14 22:13:20","timezone":"UTC"}`)
	if err != nil {
		t.Fatalf("Action date-to-timestamp 执行失败: %v", err)
	}
	dataTS := resTS.(*ConvertResult)
	if dataTS.TimestampSec != 1700000000 {
		t.Errorf("时间戳转换不匹配，期望 1700000000，实际 %d", dataTS.TimestampSec)
	}
}
