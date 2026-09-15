package sysinfo

import (
	"context"
	"testing"
)

func TestSysInfoTool(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != "sys-info" {
		t.Fatalf("Tool ID 应为 sys-info, 实际为 %s", info.ID)
	}

	res, err := tool.Run(context.Background(), "")
	if err != nil {
		t.Fatalf("Run() 执行失败: %v", err)
	}

	data, ok := res.(*SystemInfoData)
	if !ok {
		t.Fatalf("返回数据类型不匹配, 应为 *SystemInfoData")
	}

	if data.OS.Caption == "" {
		t.Errorf("操作系统 Caption 不能为空")
	}

	if data.CPU.LogicalCores <= 0 {
		t.Errorf("CPU 核心数应大于 0")
	}

	if data.Memory.TotalMB <= 0 {
		t.Errorf("内存总量应大于 0")
	}

	t.Logf("系统: %s, CPU: %s (%d核), 内存: %dMB (已用 %.1f%%), 磁盘挂载数: %d",
		data.OS.Caption, data.CPU.Model, data.CPU.LogicalCores,
		data.Memory.TotalMB, data.Memory.UsedPercent, len(data.Disks))
}
