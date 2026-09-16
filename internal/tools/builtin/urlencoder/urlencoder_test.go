package urlencoder

import (
	"context"
	"testing"
)

func TestURLEncoder(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != "url-encoder" {
		t.Fatalf("Tool ID 应为 url-encoder，实际为 %s", info.ID)
	}

	// 1. 测试 URL Encode
	encPayload := `{"action":"encode","raw":"hello world&foo=bar","mode":"query"}`
	resEnc, err := tool.Run(context.Background(), encPayload)
	if err != nil {
		t.Fatalf("URL Encode 失败: %v", err)
	}
	eRes := resEnc.(*CodecResult)
	if eRes.Result != "hello+world%26foo%3Dbar" {
		t.Errorf("Encode 结果异常: %s", eRes.Result)
	}

	// 2. 测试 URL Decode
	decPayload := `{"action":"decode","raw":"hello+world%26foo%3Dbar"}`
	resDec, err := tool.Run(context.Background(), decPayload)
	if err != nil {
		t.Fatalf("URL Decode 失败: %v", err)
	}
	dRes := resDec.(*CodecResult)
	if dRes.Result != "hello world&foo=bar" {
		t.Errorf("Decode 结果异常: %s", dRes.Result)
	}

	// 3. 测试 URL Parse
	parsePayload := `{"action":"parse","raw":"https://api.example.com:8080/v1/user?id=1001&name=alice#profile"}`
	resParse, err := tool.Run(context.Background(), parsePayload)
	if err != nil {
		t.Fatalf("URL Parse 失败: %v", err)
	}
	pRes := resParse.(*ParseURLResult)
	if pRes.Scheme != "https" || pRes.Host != "api.example.com" || pRes.Port != "8080" || pRes.Path != "/v1/user" {
		t.Errorf("Parse 结构异常: %+v", pRes)
	}
	if len(pRes.Params) != 2 {
		t.Errorf("Parse Query 参数个数异常: %d", len(pRes.Params))
	}
}
