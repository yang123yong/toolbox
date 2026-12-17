package hj212

import (
	"fmt"
	"strings"
	"testing"
)

// buildTestFrame 用数据段拼出一条长度字段与 CRC 均合法的完整报文。
func buildTestFrame(segment string) string {
	return FrameHeader + fmt.Sprintf("%04d", len(segment)) + segment + CRC16Hex([]byte(segment)) + FrameTail
}

func containsAny(list []string, sub string) bool {
	for _, item := range list {
		if strings.Contains(item, sub) {
			return true
		}
	}
	return false
}

func TestSplitSegmentTable(t *testing.T) {
	cases := []struct {
		name         string
		segment      string
		wantKeys     []string
		wantValues   map[string]string
		wantWarnings []string
	}{
		{
			name:     "标准字段按顺序拆解",
			segment:  "QN=20260101120000000001;ST=32;CN=2011;PW=123456;MN=TEST01;Flag=5;CP=&&a=1&&",
			wantKeys: []string{"QN", "ST", "CN", "PW", "MN", "Flag", "CP"},
			wantValues: map[string]string{
				"QN": "20260101120000000001", "ST": "32", "CN": "2011", "PW": "123456",
				"MN": "TEST01", "Flag": "5", "CP": "&&a=1&&",
			},
		},
		{
			name:       "CP 值包含分号时完整保留到末尾",
			segment:    "QN=1;ST=32;CP=&&a=1;b=2&&",
			wantKeys:   []string{"QN", "ST", "CP"},
			wantValues: map[string]string{"QN": "1", "ST": "32", "CP": "&&a=1;b=2&&"},
		},
		{
			name:         "重复字段取最后一次并告警",
			segment:      "QN=1;QN=2;ST=32",
			wantKeys:     []string{"QN", "ST"},
			wantValues:   map[string]string{"QN": "2", "ST": "32"},
			wantWarnings: []string{"重复字段 QN"},
		},
		{
			name:         "缺少等号的无键名片段被跳过并告警",
			segment:      "QN=1;garbage;ST=32",
			wantKeys:     []string{"QN", "ST"},
			wantValues:   map[string]string{"QN": "1", "ST": "32"},
			wantWarnings: []string{"无键名分隔片段"},
		},
		{
			name:         "空键名片段被跳过并告警",
			segment:      "=x;QN=1",
			wantKeys:     []string{"QN"},
			wantValues:   map[string]string{"QN": "1"},
			wantWarnings: []string{"空键名片段"},
		},
		{
			name:       "空值字段保留键名",
			segment:    "ST=;CN=2011",
			wantKeys:   []string{"ST", "CN"},
			wantValues: map[string]string{"ST": "", "CN": "2011"},
		},
		{
			name:       "尾部分号与连续分号不产生噪声",
			segment:    "QN=1;;ST=32;",
			wantKeys:   []string{"QN", "ST"},
			wantValues: map[string]string{"QN": "1", "ST": "32"},
		},
		{
			name:       "空数据段返回空结果",
			segment:    "",
			wantKeys:   nil,
			wantValues: map[string]string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			keys, values, warnings := splitSegment(tc.segment)
			if strings.Join(keys, ",") != strings.Join(tc.wantKeys, ",") {
				t.Fatalf("keys 不一致：实际 %v，期望 %v", keys, tc.wantKeys)
			}
			for k, want := range tc.wantValues {
				if got, ok := values[k]; !ok || got != want {
					t.Fatalf("values[%q] = %q (存在=%v)，期望 %q", k, got, ok, want)
				}
			}
			for _, wantWarn := range tc.wantWarnings {
				if !containsAny(warnings, wantWarn) {
					t.Fatalf("缺少告警 %q，实际 warnings=%v", wantWarn, warnings)
				}
			}
			if len(tc.wantWarnings) == 0 && len(warnings) > 0 {
				t.Fatalf("不应产生告警，实际 warnings=%v", warnings)
			}
		})
	}
}

func TestSplitCPTable(t *testing.T) {
	cases := []struct {
		name      string
		cp        string
		wantInner string
		wantItems []CPItem
		wantErr   string
	}{
		{
			name:      "标准单组多属性",
			cp:        "&&a=1;b=2&&",
			wantInner: "a=1;b=2",
			wantItems: []CPItem{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}},
		},
		{
			name:      "逗号分组与分号分组混用",
			cp:        "&&a=1,b=2;c=3&&",
			wantInner: "a=1,b=2;c=3",
			wantItems: []CPItem{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}, {Key: "c", Value: "3"}},
		},
		{
			name:      "空数据区",
			cp:        "&&&&",
			wantInner: "",
			wantItems: []CPItem{},
		},
		{
			name:      "无等号片段保留为键名",
			cp:        "&&a=1;flag&&",
			wantInner: "a=1;flag",
			wantItems: []CPItem{{Key: "a", Value: "1"}, {Key: "flag", Value: ""}},
		},
		{
			name:      "键值两侧空白被裁剪",
			cp:        "&& a = 1 ; b = 2 &&",
			wantInner: " a = 1 ; b = 2 ",
			wantItems: []CPItem{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}},
		},
		{
			name:      "值中包含等号时仅按首个等号切分",
			cp:        "&&a=1=2&&",
			wantInner: "a=1=2",
			wantItems: []CPItem{{Key: "a", Value: "1=2"}},
		},
		{
			name:      "等号在首位时整段作为键名",
			cp:        "&&=v&&",
			wantInner: "=v",
			wantItems: []CPItem{{Key: "=v", Value: ""}},
		},
		{
			name:    "缺少 && 包裹",
			cp:      "a=1",
			wantErr: "CP 字段格式错误",
		},
		{
			name:    "仅前缀缺少后缀",
			cp:      "&&a=1&",
			wantErr: "CP 字段格式错误",
		},
		{
			name:    "仅后缀缺少前缀",
			cp:      "&a=1&&",
			wantErr: "CP 字段格式错误",
		},
		{
			name:    "长度不足",
			cp:      "&&&",
			wantErr: "CP 字段格式错误",
		},
		{
			name:    "空字符串",
			cp:      "",
			wantErr: "CP 字段格式错误",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inner, items, err := splitCP(tc.cp)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("期望错误包含 %q，实际 err=%v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("不应返回错误: %v", err)
			}
			if inner != tc.wantInner {
				t.Fatalf("inner 不一致：实际 %q，期望 %q", inner, tc.wantInner)
			}
			if len(items) != len(tc.wantItems) {
				t.Fatalf("items 数量不一致：实际 %v，期望 %v", items, tc.wantItems)
			}
			for i := range items {
				if items[i] != tc.wantItems[i] {
					t.Fatalf("items[%d] = %+v，期望 %+v", i, items[i], tc.wantItems[i])
				}
			}
		})
	}
}

func TestFrameHelperPredicatesTable(t *testing.T) {
	hexCases := []struct {
		input string
		want  bool
	}{
		{"1a2B", true}, {"0000", true}, {"FFFF", true},
		{"123", false}, {"12345", false}, {"12G4", false}, {"", false}, {" 123", false},
	}
	for _, tc := range hexCases {
		if got := isHex4(tc.input); got != tc.want {
			t.Fatalf("isHex4(%q) = %v，期望 %v", tc.input, got, tc.want)
		}
	}

	digitCases := []struct {
		input string
		want  bool
	}{
		{"0123", true}, {"9", true},
		{"", false}, {"12a", false}, {"-1", false}, {" 1", false}, {"1.0", false},
	}
	for _, tc := range digitCases {
		if got := isDigits(tc.input); got != tc.want {
			t.Fatalf("isDigits(%q) = %v，期望 %v", tc.input, got, tc.want)
		}
	}
}

func TestParseFrameMalformedTable(t *testing.T) {
	validSegment := "QN=20260101120000000001;ST=32;CN=2011;MN=TEST01;CP=&&a21001-Rtd=1.5&&"
	validFrame := buildTestFrame(validSegment)
	lenField := fmt.Sprintf("%04d", len(validSegment))

	cases := []struct {
		name         string
		raw          string
		wantErr      string   // 函数返回的 error
		wantErrors   []string // Frame.Errors 应包含
		wantWarnings []string // Frame.Warnings 应包含
		wantValid    *bool    // nil 表示不检查 Valid
		wantCRCOK    *bool
		wantLenMode  string
	}{
		{
			name:        "标准合法报文全部通过",
			raw:         validFrame,
			wantValid:   boolPtr(true),
			wantCRCOK:   boolPtr(true),
			wantLenMode: LengthModeDec,
		},
		{
			name:    "空白输入直接报错",
			raw:     "  \r\n ",
			wantErr: "请输入待解析的 HJ212 报文",
		},
		{
			name:       "缺少包头",
			raw:        "QN=1;ST=32\r\n",
			wantErrors: []string{"缺少包头 ##"},
			wantValid:  boolPtr(false),
		},
		{
			name:       "报文长度不足",
			raw:        "##001",
			wantErrors: []string{"报文长度不足"},
			wantValid:  boolPtr(false),
		},
		{
			name:       "长度字段非数字",
			raw:        "##ZZZZQN=1ABCD",
			wantErrors: []string{"不是合法的 4 位数字"},
			wantValid:  boolPtr(false),
		},
		{
			name:       "长度字段与实际数据段不符",
			raw:        "##0001" + validSegment + "ABCD",
			wantErrors: []string{"数据段长度不符"},
			wantValid:  boolPtr(false),
		},
		{
			name:       "CRC 字段不是合法十六进制",
			raw:        "##0004QN=1ZZZZ",
			wantErrors: []string{"不是合法的 4 位十六进制数"},
			wantValid:  boolPtr(false),
		},
		{
			name:       "CRC 校验失败",
			raw:        validFrame[:len(validFrame)-6] + "0000" + FrameTail,
			wantErrors: []string{"CRC 校验失败"},
			wantValid:  boolPtr(false),
			wantCRCOK:  boolPtr(false),
		},
		{
			name:       "CRC 范围提示：按长度字段加数据段计算时给出提示",
			raw:        "##" + lenField + validSegment + CRC16Hex([]byte(lenField+validSegment)) + FrameTail,
			wantErrors: []string{"CRC 校验失败"},
			wantValid:  boolPtr(false),
			wantCRCOK:  boolPtr(false),
		},
		{
			name:       "缺少必需字段 MN 与 CP",
			raw:        buildTestFrame("QN=20260101120000000001;ST=32;CN=2011"),
			wantErrors: []string{"缺少必需字段 MN=", "缺少必需字段 CP="},
			wantValid:  boolPtr(false),
		},
		{
			name:         "字段顺序与标准不一致仅告警",
			raw:          buildTestFrame("ST=32;QN=20260101120000000001;CN=2011;MN=TEST01;CP=&&a=1&&"),
			wantWarnings: []string{"字段顺序与标准不一致"},
			wantValid:    boolPtr(true),
		},
		{
			name:         "非标准字段仅告警",
			raw:          buildTestFrame("QN=20260101120000000001;ST=32;CN=2011;MN=TEST01;XX=1;CP=&&a=1&&"),
			wantWarnings: []string{"非标准字段 XX"},
			wantValid:    boolPtr(true),
		},
		{
			name:         "QN 长度不足与 ST 非数字仅告警",
			raw:          buildTestFrame("QN=123;ST=ab;CN=2011;MN=TEST01;CP=&&a=1&&"),
			wantWarnings: []string{"QN 建议为 20 位", "ST=ab 不是纯数字"},
			wantValid:    boolPtr(true),
		},
		{
			name:       "CP 格式错误计入致命错误",
			raw:        buildTestFrame("QN=20260101120000000001;ST=32;CN=2011;MN=TEST01;CP=abc"),
			wantErrors: []string{"CP 字段格式错误"},
			wantValid:  boolPtr(false),
		},
		{
			name:         "数据段包含非 ASCII 字符时告警",
			raw:          buildTestFrame("QN=20260101120000000001;ST=32;CN=2011;MN=测试设备;CP=&&a=1&&"),
			wantWarnings: []string{"非 ASCII"},
			wantValid:    boolPtr(true),
		},
		{
			name:         "输入包含换行符时自动去除并告警",
			raw:          "##\n" + validFrame[2:],
			wantWarnings: []string{"包含换行符"},
			wantValid:    boolPtr(true),
		},
		{
			name:         "缺少包尾 CRLF 时容错解析并告警",
			raw:          strings.TrimSuffix(validFrame, FrameTail),
			wantWarnings: []string{"未以包尾 CRLF 结束"},
			wantValid:    boolPtr(true),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, err := ParseFrame(tc.raw)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("期望 error 包含 %q，实际 err=%v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseFrame 不应返回 error: %v", err)
			}
			for _, want := range tc.wantErrors {
				if !containsAny(f.Errors, want) {
					t.Fatalf("Errors 缺少 %q，实际 %v", want, f.Errors)
				}
			}
			for _, want := range tc.wantWarnings {
				if !containsAny(f.Warnings, want) {
					t.Fatalf("Warnings 缺少 %q，实际 %v", want, f.Warnings)
				}
			}
			if tc.wantValid != nil && f.Valid != *tc.wantValid {
				t.Fatalf("Valid = %v，期望 %v（Errors=%v）", f.Valid, *tc.wantValid, f.Errors)
			}
			if tc.wantCRCOK != nil && f.CRCOK != *tc.wantCRCOK {
				t.Fatalf("CRCOK = %v，期望 %v", f.CRCOK, *tc.wantCRCOK)
			}
			if tc.wantLenMode != "" && f.LengthMode != tc.wantLenMode {
				t.Fatalf("LengthMode = %q，期望 %q", f.LengthMode, tc.wantLenMode)
			}
		})
	}
}

func TestParseFrameCRCScopeHintAndValue(t *testing.T) {
	segment := "QN=20260101120000000001;ST=32;CN=2011;MN=TEST01;CP=&&a21001-Rtd=1.5&&"
	lenField := fmt.Sprintf("%04d", len(segment))
	raw := "##" + lenField + segment + CRC16Hex([]byte(lenField+segment)) + FrameTail

	f, err := ParseFrame(raw)
	if err != nil {
		t.Fatalf("ParseFrame error: %v", err)
	}
	if !strings.Contains(f.CRCHint, "长度字段 + 数据段") {
		t.Fatalf("CRC 范围提示缺失，实际 CRCHint=%q", f.CRCHint)
	}
	if f.Value("MN") != "TEST01" || f.Value("NotExist") != "" {
		t.Fatalf("Value 查询异常: MN=%q NotExist=%q", f.Value("MN"), f.Value("NotExist"))
	}
	if len(f.CPItems) != 1 || f.CPItems[0].Key != "a21001-Rtd" || f.CPItems[0].Value != "1.5" {
		t.Fatalf("CPItems 解析异常: %+v", f.CPItems)
	}
}

func boolPtr(v bool) *bool { return &v }
