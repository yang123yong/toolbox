package hj212

import (
	"errors"
	"strings"
)

// CheckResult 是批量对照中单条报文的校验结果。
type CheckResult struct {
	Line          int      `json:"line"`          // 原始行号（从 1 开始，仅统计非空行）
	Raw           string   `json:"raw"`           // 该行报文
	InputEncoding string   `json:"inputEncoding"` // 识别到的行输入形态：ascii / hex
	Valid         bool     `json:"valid"`         // 是否通过校验
	QN            string   `json:"qn"`            // 关键字段
	ST            string   `json:"st"`            //
	CN            string   `json:"cn"`            //
	MN            string   `json:"mn"`            //
	Flag          string   `json:"flag"`          //
	LenField      string   `json:"lenField"`      // 长度字段原文
	ActualLen     int      `json:"actualLen"`     // 数据段实际字节数
	LengthMode    string   `json:"lengthMode"`    // 长度字段写法：dec（十进制口径）/ hex（历史写法）/ 空（与实际不符）
	CRCField      string   `json:"crcField"`      // 报文中携带的 CRC
	CRCExpect     string   `json:"crcExpect"`     // 计算出的 CRC
	CRCOK         bool     `json:"crcOk"`         // CRC 是否一致
	Reason        string   `json:"reason"`        // 错误原因（多条以分号连接）
	Warnings      []string `json:"warnings"`      // 提示性问题
}

// CompareResult 是批量对照的汇总结果。
type CompareResult struct {
	Total  int           `json:"total"`  // 校验条数
	Passed int           `json:"passed"` // 通过条数
	Failed int           `json:"failed"` // 失败条数
	Items  []CheckResult `json:"items"`
}

// CompareFrames 逐行解析并校验多条报文，支持 ASCII 与十六进制混排输入，输出关键字段与错误原因。
func CompareFrames(raw string) (*CompareResult, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("请输入待对照的报文，每行一条")
	}

	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	result := &CompareResult{Items: []CheckResult{}}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		result.Total++

		item := CheckResult{
			Line:          result.Total,
			Raw:           strings.TrimSpace(line),
			InputEncoding: EncodingASCII,
			Warnings:      []string{},
		}

		var (
			f   *Frame
			err error
		)
		if looksLikeHexText(line) {
			item.InputEncoding = EncodingHex
			f, err = parseFrameEncoded(line, EncodingHex, false)
		} else {
			f, err = parseFrame(line, false)
		}
		if err != nil {
			item.Reason = err.Error()
			result.Failed++
			result.Items = append(result.Items, item)
			continue
		}

		item.Valid = f.Valid
		item.QN = f.Value("QN")
		item.ST = f.Value("ST")
		item.CN = f.Value("CN")
		item.MN = f.Value("MN")
		item.Flag = f.Value("Flag")
		item.LenField = f.LenField
		item.ActualLen = f.ActualLen
		item.LengthMode = f.LengthMode
		item.CRCField = f.CRCField
		item.CRCExpect = f.CRCExpect
		item.CRCOK = f.CRCOK
		item.Reason = strings.Join(f.Errors, "；")
		if len(f.Warnings) > 0 {
			item.Warnings = f.Warnings
		}

		if item.Valid {
			result.Passed++
		} else {
			result.Failed++
		}
		result.Items = append(result.Items, item)
	}

	if result.Total == 0 {
		return nil, errors.New("未识别到有效报文行")
	}
	return result, nil
}
