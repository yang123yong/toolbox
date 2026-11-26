package hj212

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// 通讯包结构常量。
const (
	// FrameHeader 是通讯包包头，固定为 ##。
	FrameHeader = "##"
	// FrameTail 是通讯包包尾，固定为 CRLF。
	FrameTail = "\r\n"

	// LengthModeDec 是本工具的标准口径：长度字段为数据段字节数的十进制写法，
	// 固定 4 位、不足左补 0，例如 132 字节写作 0132、86 字节写作 0086。
	LengthModeDec = "dec"
	// LengthModeHex 是历史（非标准）写法：长度字段按十六进制书写，例如 132 字节写作 0084。
	// 解析时仅作兼容识别并在提示中说明，不作为默认口径。
	LengthModeHex = "hex"
)

// standardOrder 是数据段中各字段的标准顺序（HJ 212-2017 6.4）。
var standardOrder = []string{"QN", "ST", "CN", "PW", "MN", "Flag", "CP"}

// requiredFields 是数据段中必须出现的字段。
var requiredFields = []string{"QN", "ST", "CN", "MN", "CP"}

// fieldNotes 给出标准字段的语义说明，仅用于展示。
var fieldNotes = map[string]string{
	"QN":   "请求编号（yyyyMMddHHmmssSSS + 3 位序号，共 20 位）",
	"ST":   "系统编码（站点类型）",
	"CN":   "命令编码",
	"PW":   "访问密码（可省略）",
	"MN":   "设备唯一标识（MN 号）",
	"Flag": "标志位",
	"CP":   "指令参数，格式 &&数据区&&",
}

// Field 是数据段中被拆解出的单个字段。
type Field struct {
	Key   string `json:"key"`   // 字段名
	Value string `json:"value"` // 字段值
	Note  string `json:"note"`  // 语义说明
}

// CPItem 是 CP 数据区中的单个键值对。
type CPItem struct {
	Key   string `json:"key"`   // 参数名，如 a21001-Rtd
	Value string `json:"value"` // 参数值
}

// Frame 是一条报文的完整解析结果。
type Frame struct {
	Valid    bool   `json:"valid"`    // 是否通过全部校验
	Header   string `json:"header"`   // 包头
	LenField string `json:"lenField"` // 长度字段原文

	DeclaredLen int    `json:"declaredLen"` // 长度字段按认定口径（LengthMode）解释出的字节数
	DeclaredDec int    `json:"declaredDec"` // 长度字段按十进制解释的字节数（标准口径；无法解释时为 0）
	DeclaredHex int    `json:"declaredHex"` // 长度字段按历史十六进制写法解释的字节数（仅供对照，无法解释时为 0）
	LengthMode  string `json:"lengthMode"`  // 与实际数据段字节数一致的编码：dec / hex / 空
	ActualLen   int    `json:"actualLen"`   // 数据段实际字节数

	Segment   string `json:"segment"`   // 数据段原文
	CRCField  string `json:"crcField"`  // 报文中携带的 CRC 字段
	CRCExpect string `json:"crcExpect"` // 按数据段计算出的 CRC
	CRCOK     bool   `json:"crcOk"`     // CRC 是否一致
	CRCHint   string `json:"crcHint"`   // CRC 不一致时的范围提示

	Fields  []Field  `json:"fields"`  // 数据段字段拆解
	CPInner string   `json:"cpInner"` // CP 内部数据区
	CPItems []CPItem `json:"cpItems"` // CP 内部键值对

	// 输入编码与整帧形态：输入 ASCII 报文时给出整帧十六进制字符串，
	// 输入十六进制字符串时给出还原后的完整报文。
	InputEncoding string `json:"inputEncoding"` // 本次解析采用的输入编码：ascii / hex
	FormRole      string `json:"formRole"`      // 附加形态的呈现方式：hex / decoded / raw
	ASCIIFrame    string `json:"asciiFrame"`    // 整帧 ASCII 报文（hex 输入时为还原结果，含包尾 CRLF）
	HexFrame      string `json:"hexFrame"`      // 整帧对应的十六进制字符串（大写、无分隔）
	FrameBytes    int    `json:"frameBytes"`    // 整帧字节数
	HasCRLF       bool   `json:"hasCrlf"`       // 整帧是否以包尾 CRLF 结束

	Errors   []string `json:"errors"`   // 致命问题
	Warnings []string `json:"warnings"` // 提示性问题
}

// Value 返回指定字段的值，字段不存在时返回空字符串。
func (f *Frame) Value(key string) string {
	for _, item := range f.Fields {
		if item.Key == key {
			return item.Value
		}
	}
	return ""
}

// ParseFrame 解析一条完整报文，严格校验包尾。
func ParseFrame(raw string) (*Frame, error) {
	return parseFrame(raw, true)
}

// parseFrame 是解析主流程。
// strictTail 为 true 时（单条报文解析）要求报文以 CRLF 结尾；批量对照场景传 false。
func parseFrame(raw string, strictTail bool) (*Frame, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("请输入待解析的 HJ212 报文")
	}

	f := &Frame{
		Fields:   []Field{},
		CPItems:  []CPItem{},
		Errors:   []string{},
		Warnings: []string{},
	}

	text := strings.TrimSpace(raw)
	if strings.ContainsAny(text, "\r\n") {
		text = strings.NewReplacer("\r\n", "", "\r", "", "\n", "").Replace(text)
		f.Warnings = append(f.Warnings, "输入中包含换行符，已自动去除后解析")
	}
	if strictTail && !strings.HasSuffix(raw, FrameTail) {
		f.Warnings = append(f.Warnings, "报文未以包尾 CRLF 结束，已按容错方式解析")
	}

	if !strings.HasPrefix(text, FrameHeader) {
		f.Errors = append(f.Errors, "缺少包头 ##，不是合法的 HJ212 通讯包")
		return f, nil
	}
	f.Header = FrameHeader

	if len(text) < 10 {
		f.Errors = append(f.Errors, "报文长度不足：通讯包结构为 ## + 4 位数据段长度 + 数据段 + 4 位 CRC + CRLF")
		return f, nil
	}

	// 数据段边界以「CRC 占末尾 4 位」为准，避免长度字段写错时连字段都拆不出来
	f.LenField = text[2:6]
	segment := text[6 : len(text)-4]
	f.Segment = segment
	f.CRCField = text[len(text)-4:]
	f.ActualLen = len(segment)

	// 长度字段口径：本工具以「数据段字节数的十进制写法、固定 4 位左补 0」为标准
	// （如 182 字节写作 0182），先按十进制解读并与数据段实际字节数比对；
	// 现网早期报文存在按十六进制书写的历史写法，仅作兼容识别并在提示中说明，
	// 不作为默认口径，也不参与「是否通过」的判定。
	hexLen, hexErr := strconv.ParseUint(f.LenField, 16, 32)
	decLen, decErr := strconv.ParseUint(f.LenField, 10, 32)
	if decErr == nil {
		f.DeclaredDec = int(decLen)
	}
	if hexErr == nil {
		f.DeclaredHex = int(hexLen)
	}
	switch {
	case decErr == nil && int(decLen) == f.ActualLen:
		// 十进制是标准口径，长度字段与实际数据段一致即为正常，无需额外提示。
		f.DeclaredLen, f.LengthMode = int(decLen), LengthModeDec
	case hexErr == nil && int(hexLen) == f.ActualLen:
		f.DeclaredLen, f.LengthMode = int(hexLen), LengthModeHex
		f.Warnings = append(f.Warnings, fmt.Sprintf(
			"长度字段 %s 按十进制解读为 %d 字节，与实际数据段 %d 字节不符；按历史十六进制写法解读为 %d 字节才与其一致。"+
				"本工具口径为数据段字节数的十进制写法、固定 4 位左补 0（该长度应写作 %04d），请与对端核对长度字段口径",
			f.LenField, f.DeclaredDec, f.ActualLen, int(hexLen), f.ActualLen))
	default:
		if decErr != nil && hexErr != nil {
			f.Errors = append(f.Errors, fmt.Sprintf("数据段长度字段 %q 不是合法的 4 位数字", f.LenField))
			return f, nil
		}
		f.DeclaredLen = f.DeclaredDec
		switch {
		case decErr != nil:
			f.Errors = append(f.Errors, fmt.Sprintf(
				"数据段长度不符：长度字段 %s 无法按十进制解读，实际数据段为 %d 字节", f.LenField, f.ActualLen))
		case hexErr == nil:
			f.Errors = append(f.Errors, fmt.Sprintf(
				"数据段长度不符：长度字段 %s 按十进制解读为 %d 字节，实际数据段为 %d 字节（按历史十六进制写法解读为 %d 字节，同样不符）",
				f.LenField, f.DeclaredDec, f.ActualLen, f.DeclaredHex))
		default:
			f.Errors = append(f.Errors, fmt.Sprintf(
				"数据段长度不符：长度字段 %s 按十进制解读为 %d 字节，实际数据段为 %d 字节",
				f.LenField, f.DeclaredDec, f.ActualLen))
		}
	}

	if utf8.RuneCountInString(segment) != len(segment) {
		f.Warnings = append(f.Warnings, "数据段包含非 ASCII 字符，建议核对报文编码")
	}
	if strings.Contains(segment, FrameHeader) {
		f.Warnings = append(f.Warnings, "数据段内出现 ##，可能粘贴了多条报文，建议改用「批量对照」")
	}

	// CRC 校验：计算范围为数据段
	expect := CRC16Hex([]byte(segment))
	f.CRCExpect = expect
	switch {
	case strings.EqualFold(f.CRCField, expect):
		f.CRCOK = true
	case !isHex4(f.CRCField):
		f.Errors = append(f.Errors, fmt.Sprintf("CRC 字段 %q 不是合法的 4 位十六进制数", f.CRCField))
	default:
		if alt := CRC16Hex([]byte(f.LenField + segment)); strings.EqualFold(f.CRCField, alt) {
			f.CRCHint = fmt.Sprintf("该帧 CRC 与「长度字段 + 数据段」范围一致（%s），请核对发送端的 CRC 计算范围", alt)
		}
		f.Errors = append(f.Errors, fmt.Sprintf("CRC 校验失败：报文中的 CRC 为 %s，按数据段计算的 CRC16 为 %s", f.CRCField, expect))
	}

	// 数据段字段拆解
	keys, values, segWarnings := splitSegment(segment)
	f.Warnings = append(f.Warnings, segWarnings...)
	if len(keys) == 0 {
		f.Errors = append(f.Errors, "数据段为空或格式异常，未解析出任何字段")
		f.Valid = false
		return f, nil
	}
	for _, key := range keys {
		f.Fields = append(f.Fields, Field{Key: key, Value: values[key], Note: fieldNotes[key]})
	}

	for _, key := range requiredFields {
		if _, ok := values[key]; !ok {
			f.Errors = append(f.Errors, fmt.Sprintf("数据段缺少必需字段 %s=", key))
		}
	}
	present := []string{}
	for _, key := range standardOrder {
		if _, ok := values[key]; ok {
			present = append(present, key)
		}
	}
	if strings.Join(present, ";") != strings.Join(keys, ";") {
		f.Warnings = append(f.Warnings, "字段顺序与标准不一致（标准顺序："+strings.Join(standardOrder, ";")+"，可选字段可省略）")
	}
	for _, key := range keys {
		if _, ok := fieldNotes[key]; !ok {
			f.Warnings = append(f.Warnings, "数据段包含非标准字段 "+key)
		}
	}

	// CP 数据区拆解
	if cp, ok := values["CP"]; ok {
		inner, items, err := splitCP(cp)
		if err != nil {
			f.Errors = append(f.Errors, err.Error())
		} else {
			f.CPInner = inner
			f.CPItems = items
		}
	}

	// 轻量语义提示
	if qn := values["QN"]; qn != "" && len(qn) != 20 {
		f.Warnings = append(f.Warnings, fmt.Sprintf("QN 建议为 20 位，当前为 %d 位", len(qn)))
	}
	for _, key := range []string{"ST", "CN"} {
		if v := values[key]; v != "" && !isDigits(v) {
			f.Warnings = append(f.Warnings, fmt.Sprintf("%s=%s 不是纯数字，请核对", key, v))
		}
	}

	f.Valid = len(f.Errors) == 0
	return f, nil
}

// splitSegment 按「键=值」结构拆解数据段。
// CP 的值可能包含分号（数据区内部的字段分隔符），因此 CP 取值到数据段末尾；
// 若遇到重复字段或缺少 '=' 的异常残片，会记录告警并继续解析后续字段。
func splitSegment(segment string) ([]string, map[string]string, []string) {
	keys := []string{}
	values := map[string]string{}
	warnings := []string{}

	rest := segment
	for rest != "" {
		semi := strings.Index(rest, ";")
		eq := strings.Index(rest, "=")
		if eq < 0 || (semi >= 0 && semi < eq) {
			var tok string
			if semi < 0 {
				tok = strings.TrimSpace(rest)
				rest = ""
			} else {
				tok = strings.TrimSpace(rest[:semi])
				rest = rest[semi+1:]
			}
			if tok != "" {
				warnings = append(warnings, fmt.Sprintf("数据段包含无键名分隔片段 %q，已跳过继续解析", tok))
			}
			continue
		}

		key := strings.TrimSpace(rest[:eq])
		if key == "" {
			var tok string
			if semi < 0 {
				tok = strings.TrimSpace(rest)
				rest = ""
			} else {
				tok = strings.TrimSpace(rest[:semi])
				rest = rest[semi+1:]
			}
			warnings = append(warnings, fmt.Sprintf("数据段包含空键名片段 %q，已跳过继续解析", tok))
			continue
		}

		valuePart := rest[eq+1:]
		if key == "CP" {
			if _, exists := values[key]; exists {
				warnings = append(warnings, "数据段存在重复字段 CP（将使用最后一次出现的值）")
			} else {
				keys = append(keys, key)
			}
			values[key] = valuePart
			break
		}

		semiVal := strings.Index(valuePart, ";")
		var val string
		if semiVal < 0 {
			val = valuePart
			rest = ""
		} else {
			val = valuePart[:semiVal]
			rest = valuePart[semiVal+1:]
		}
		if _, exists := values[key]; exists {
			warnings = append(warnings, fmt.Sprintf("数据段存在重复字段 %s（将使用最后一次出现的值 %q）", key, val))
		} else {
			keys = append(keys, key)
		}
		values[key] = val
	}

	return keys, values, warnings
}

// splitCP 拆解 CP 字段：外层必须是 &&数据区&&；数据区内以分号分组、以逗号分隔同一组内的多个属性。
func splitCP(cp string) (string, []CPItem, error) {
	v := strings.TrimSpace(cp)
	if len(v) < 4 || !strings.HasPrefix(v, "&&") || !strings.HasSuffix(v, "&&") {
		return "", nil, fmt.Errorf("CP 字段格式错误：应为 &&数据区&&，当前为 %q", v)
	}

	inner := v[2 : len(v)-2]
	items := []CPItem{}
	for _, group := range strings.Split(inner, ";") {
		group = strings.TrimSpace(group)
		if group == "" {
			continue
		}
		for _, part := range strings.Split(group, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if idx := strings.Index(part, "="); idx > 0 {
				items = append(items, CPItem{
					Key:   strings.TrimSpace(part[:idx]),
					Value: strings.TrimSpace(part[idx+1:]),
				})
				continue
			}
			items = append(items, CPItem{Key: part})
		}
	}
	return inner, items, nil
}

// isHex4 判断字符串是否为 4 位十六进制数。
func isHex4(s string) bool {
	if len(s) != 4 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			continue
		}
		return false
	}
	return true
}

// isDigits 判断字符串是否全部由数字组成。
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
