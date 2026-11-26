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

	// 4. 测试 IANA 时区转换 (America/New_York & Asia/Shanghai) 与纳秒字符串精度
	resNY, err := tool.Run(context.Background(), `{"action":"date-to-timestamp","dateStr":"2026-01-15T12:00:00","timezone":"America/New_York"}`)
	if err != nil {
		t.Fatalf("America/New_York 时区转换失败: %v", err)
	}
	ny := resNY.(*ConvertResult)
	if ny.ISO8601 != "2026-01-15T12:00:00-05:00" {
		t.Errorf("纽约冬季应为 -05:00，实际 %s", ny.ISO8601)
	}
	if ny.TimestampNSStr != "1768496400000000000" {
		t.Errorf("纳秒字符串结果不匹配: %s", ny.TimestampNSStr)
	}

	// 5. 测试纪元零值与紧凑日期格式
	resZero, err := tool.Run(context.Background(), `{"action":"date-to-timestamp","dateStr":"1970-01-01 00:00:00","timezone":"UTC"}`)
	if err != nil {
		t.Fatalf("Unix 纪元 0 解析失败: %v", err)
	}
	if resZero.(*ConvertResult).TimestampSecStr != "0" {
		t.Errorf("期望纪元秒字符串为 0，实际 %s", resZero.(*ConvertResult).TimestampSecStr)
	}

	resCompact, err := tool.Run(context.Background(), `{"action":"date-to-timestamp","dateStr":"20260115080000","timezone":"Asia/Shanghai"}`)
	if err != nil {
		t.Fatalf("紧凑日期格式解析失败: %v", err)
	}
	if resCompact.(*ConvertResult).ISO8601 != "2026-01-15T08:00:00+08:00" {
		t.Errorf("紧凑日期解析异常: %s", resCompact.(*ConvertResult).ISO8601)
	}

	// 6. 测试未知 action / 未知 unit 报错及带偏移量的日期时间转换
	if _, err := tool.Run(context.Background(), `{"action":"bad-action"}`); err == nil {
		t.Errorf("未知 action 应当返回错误")
	}
	if _, err := tool.Run(context.Background(), `{"action":"timestamp-to-date","timestamp":"1700000000","unit":"bad"}`); err == nil {
		t.Errorf("未知 unit 应当返回错误")
	}
	resOffset, err := tool.Run(context.Background(), `{"action":"date-to-timestamp","dateStr":"2026-01-15 08:00:00+08:00","timezone":"UTC"}`)
	if err != nil {
		t.Fatalf("带时区偏移量的空格日期解析失败: %v", err)
	}
	if resOffset.(*ConvertResult).ISO8601 != "2026-01-15T00:00:00Z" {
		t.Errorf("时区换算结果异常: %s", resOffset.(*ConvertResult).ISO8601)
	}
}
