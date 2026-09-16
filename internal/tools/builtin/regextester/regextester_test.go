package regextester

import (
	"context"
	"testing"
)

func TestRegexTester(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != "regex-tester" {
		t.Fatalf("Tool ID 应为 regex-tester，实际为 %s", info.ID)
	}

	// 1. 测试基础匹配与捕获组
	payload := `{"action":"match","pattern":"(\\d{4})-(\\d{2})-(\\d{2})","text":"Today is 2026-09-16 and tomorrow is 2026-09-17","flags":""}`
	resMatch, err := tool.Run(context.Background(), payload)
	if err != nil {
		t.Fatalf("正则表达式匹配失败: %v", err)
	}

	mRes, ok := resMatch.(*MatchResult)
	if !ok {
		t.Fatalf("返回匹配结果类型错误")
	}

	if mRes.TotalCount != 2 {
		t.Errorf("期望匹配到 2 处，实际 %d 处", mRes.TotalCount)
	}
	if len(mRes.Matches[0].Groups) != 3 {
		t.Errorf("期望 3 个捕获组，实际 %d 个", len(mRes.Matches[0].Groups))
	}

	// 2. 测试正则表达式替换
	repPayload := `{"action":"replace","pattern":"(\\d{4})-(\\d{2})-(\\d{2})","replaceWith":"$1/$2/$3","text":"2026-09-16"}`
	resReplace, err := tool.Run(context.Background(), repPayload)
	if err != nil {
		t.Fatalf("正则表达式替换失败: %v", err)
	}
	rRes := resReplace.(*MatchResult)
	if rRes.Replaced != "2026/09/16" {
		t.Errorf("替换结果异常，期望 2026/09/16，实际 %s", rRes.Replaced)
	}

	// 3. 测试错误语法
	badPayload := `{"action":"match","pattern":"[abc","text":"abc"}`
	if _, err := tool.Run(context.Background(), badPayload); err == nil {
		t.Errorf("非法正则应该报错")
	}
}
