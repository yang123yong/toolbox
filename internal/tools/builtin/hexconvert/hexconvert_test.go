// Package hexconvert hexconvert_test.go: Hex 进制转换工具内置自动化单测。
package hexconvert

import (
	"context"
	"encoding/json"
	"math"
	"testing"
)

func TestHexConvert_Info(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ID %s, got %s", ToolID, info.ID)
	}
	if info.Category != "convert" {
		t.Fatalf("expected Category convert, got %s", info.Category)
	}
}

func TestHexConvert_HexToNum(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 1. 测试 Float32 = 1.0 (大端 3F 80 00 00)
	payload, _ := json.Marshal(RequestPayload{
		Action: ActionHexToNum,
		Hex:    "3F 80 00 00",
		Endian: "big",
	})
	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("HexToNum failed: %v", err)
	}
	r := res.(HexToNumResult)
	if math.Abs(float64(r.Float32-1.0)) > 1e-6 {
		t.Fatalf("expected Float32 1.0, got %f", r.Float32)
	}

	// 2. 测试小端 00 00 80 3F -> 1.0
	payloadLit, _ := json.Marshal(RequestPayload{
		Action: ActionHexToNum,
		Hex:    "00 00 80 3F",
		Endian: "little",
	})
	resLit, err := tool.Run(ctx, string(payloadLit))
	if err != nil {
		t.Fatalf("HexToNum little endian failed: %v", err)
	}
	rLit := resLit.(HexToNumResult)
	if math.Abs(float64(rLit.Float32-1.0)) > 1e-6 {
		t.Fatalf("expected Float32 1.0, got %f", rLit.Float32)
	}

	// 3. 测试 IEEE-754 NaN / +Inf JSON 序列化安全性
	for _, tc := range []struct {
		hexHex string
		want32 string
	}{
		{"7F C0 00 00", "NaN"},
		{"7F 80 00 00 00 00 00 00", "+Inf"},
	} {
		pNaN, _ := json.Marshal(RequestPayload{
			Action: ActionHexToNum,
			Hex:    tc.hexHex,
			Endian: "big",
		})
		resNaN, err := tool.Run(ctx, string(pNaN))
		if err != nil {
			t.Fatalf("HexToNum(%s) error: %v", tc.hexHex, err)
		}
		numRes := resNaN.(HexToNumResult)
		if numRes.Float32Text != tc.want32 {
			t.Fatalf("HexToNum(%s) Float32Text=%q, want %q", tc.hexHex, numRes.Float32Text, tc.want32)
		}
		if _, err := json.Marshal(numRes); err != nil {
			t.Fatalf("json.Marshal failed for %s: %v", tc.hexHex, err)
		}
	}
}

func TestHexConvert_NumToHex(t *testing.T) {
	tool := New()
	ctx := context.Background()

	payload, _ := json.Marshal(RequestPayload{
		Action:  ActionNumToHex,
		Number:  "1000",
		NumType: "int32",
	})
	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("NumToHex failed: %v", err)
	}
	r := res.(NumToHexResult)
	if r.HexBig != "000003E8" {
		t.Fatalf("expected 000003E8, got %s", r.HexBig)
	}
	if r.HexLittle != "E8030000" {
		t.Fatalf("expected E8030000, got %s", r.HexLittle)
	}
}

func TestHexConvert_Base64AndHex(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// "Hello" -> Hex: 48656C6C6F -> Base64: SGVsbG8=
	payloadB64, _ := json.Marshal(RequestPayload{
		Action: ActionBase64ToHex,
		Base64: "SGVsbG8=",
	})
	resB64, err := tool.Run(ctx, string(payloadB64))
	if err != nil {
		t.Fatalf("Base64ToHex failed: %v", err)
	}
	rB64 := resB64.(Base64HexResult)
	if rB64.CleanHex != "48656C6C6F" {
		t.Fatalf("expected 48656C6C6F, got %s", rB64.CleanHex)
	}
	if rB64.TextUTF8 != "Hello" {
		t.Fatalf("expected text Hello, got %s", rB64.TextUTF8)
	}

	// 反向 Hex -> Base64
	payloadHex, _ := json.Marshal(RequestPayload{
		Action: ActionHexToBase64,
		Hex:    "48 65 6C 6C 6F",
	})
	resHex, err := tool.Run(ctx, string(payloadHex))
	if err != nil {
		t.Fatalf("HexToBase64 failed: %v", err)
	}
	rHex := resHex.(Base64HexResult)
	if rHex.Base64Standard != "SGVsbG8=" {
		t.Fatalf("expected SGVsbG8=, got %s", rHex.Base64Standard)
	}
}

func TestHexConvert_StrToHexAndBack(t *testing.T) {
	tool := New()
	ctx := context.Background()

	payload, _ := json.Marshal(RequestPayload{
		Action:   ActionStrToHex,
		Text:     "Toolbox",
		Encoding: "utf-8",
	})
	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("StrToHex failed: %v", err)
	}
	r := res.(StringHexResult)
	if r.CleanHex != "546F6F6C626F78" {
		t.Fatalf("expected 546F6F6C626F78, got %s", r.CleanHex)
	}

	// 反向
	payloadBack, _ := json.Marshal(RequestPayload{
		Action:   ActionHexToStr,
		Hex:      "54 6F 6F 6C 62 6F 78",
		Encoding: "utf-8",
	})
	resBack, err := tool.Run(ctx, string(payloadBack))
	if err != nil {
		t.Fatalf("HexToStr failed: %v", err)
	}
	rBack := resBack.(StringHexResult)
	if rBack.Text != "Toolbox" {
		t.Fatalf("expected Toolbox, got %s", rBack.Text)
	}
}

func TestHexConvert_RadixConvert(t *testing.T) {
	tool := New()
	ctx := context.Background()

	payload, _ := json.Marshal(RequestPayload{
		Action:   ActionRadixConvert,
		RadixVal: "100",
		FromBase: 10,
	})
	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("RadixConvert failed: %v", err)
	}
	r := res.(RadixChecksumResult)
	if r.Hex != "64" || r.Bin != "1100100" || r.Oct != "144" {
		t.Fatalf("unexpected radix result: %+v", r)
	}
}
