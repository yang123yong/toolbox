// Package timestampconv 提供「时间戳转换」工具模块：
//   - Unix 时间戳（秒/毫秒/微秒/纳秒）转换为格式化日期时间字符串
//   - 日期时间字符串（支持多种标准格式）解析转换为各精度 Unix 时间戳
//   - 实时当前时间戳显示与多时区转换（UTC、北京时间、东京、纽约、伦敦等）
package timestampconv

import (
	"context"
	"encoding/json"
	"fmt"

	"strconv"
	"strings"
	"time"

	"toolbox/internal/tools"
)

const ToolID = "timestamp-conv"

const (
	ActionNow             = "now"
	ActionTimestampToDate = "timestamp-to-date"
	ActionDateToTimestamp = "date-to-timestamp"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "时间戳转换",
		Description: "Unix 时间戳与日期时间互转工具：支持秒(s)、毫秒(ms)、微秒(µs)、纳秒(ns)自动识别与多时区（UTC、北京时间、纽约等）转换",
		Category:    tools.CatConvert, // 归入「转换与格式化」分类
		Tags:        []string{"时间戳", "timestamp", "datetime", "unix", "日期", "时区", "utc"},
		Keywords: []string{
			"时间戳", "timestamp", "unix时间戳", "时间戳转换", "日期转时间戳", "时间戳转日期",
			"秒", "毫秒", "微秒", "纳秒", "utc", "北京时间", "时区", "date", "datetime",
		},
		Icon:     "clock",
		Order:    30,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/时间戳转换使用说明.md",
		Degraded: "本地时间算法，离线完全正常使用",
	}
}

type Payload struct {
	Action    string `json:"action"`
	Timestamp string `json:"timestamp"` // 时间戳数值字符串
	Unit      string `json:"unit"`      // s | ms | us | ns | auto
	DateStr   string `json:"dateStr"`   // 日期时间字符串
	Timezone  string `json:"timezone"`  // local | UTC | Asia/Shanghai | Asia/Tokyo | America/New_York | Europe/London
}

type ConvertResult struct {
	TimestampSec int64  `json:"timestampSec"`
	TimestampMS  int64  `json:"timestampMS"`
	TimestampUS  int64  `json:"timestampUS"`
	TimestampNS  int64  `json:"timestampNS"`
	Formatted    string `json:"formatted"`    // 2026-09-15 16:59:48
	ISO8601      string `json:"iso8601"`      // 2026-09-15T16:59:48+08:00
	RFC2822      string `json:"rfc2822"`      // Tue, 15 Sep 2026 16:59:48 CST
	TimezoneName string `json:"timezoneName"` // CST / UTC
	DayOfWeek    string `json:"dayOfWeek"`    // 星期二
	DayOfYear    int    `json:"dayOfYear"`    // 258
	DetectedUnit string `json:"detectedUnit"` // s | ms | us | ns
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	switch p.Action {
	case ActionNow:
		return getNowResult(p.Timezone)
	case ActionTimestampToDate:
		return convertTimestampToDate(p.Timestamp, p.Unit, p.Timezone)
	case ActionDateToTimestamp:
		return convertDateToTimestamp(p.DateStr, p.Timezone)
	default:
		return getNowResult(p.Timezone)
	}
}

func parseLocation(tz string) *time.Location {
	if tz == "" || strings.EqualFold(tz, "local") {
		return time.Local
	}
	if strings.EqualFold(tz, "utc") {
		return time.UTC
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.Local
	}
	return loc
}

func buildConvertResult(tm time.Time, unit string) *ConvertResult {
	weekdays := []string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}
	sec := tm.Unix()
	ms := tm.UnixMilli()
	us := tm.UnixMicro()
	ns := tm.UnixNano()

	zoneName, _ := tm.Zone()

	return &ConvertResult{
		TimestampSec: sec,
		TimestampMS:  ms,
		TimestampUS:  us,
		TimestampNS:  ns,
		Formatted:    tm.Format("2006-01-02 15:04:05.000"),
		ISO8601:      tm.Format(time.RFC3339),
		RFC2822:      tm.Format(time.RFC1123),
		TimezoneName: zoneName,
		DayOfWeek:    weekdays[tm.Weekday()],
		DayOfYear:    tm.YearDay(),
		DetectedUnit: unit,
	}
}

func getNowResult(tz string) (*ConvertResult, error) {
	loc := parseLocation(tz)
	now := time.Now().In(loc)
	return buildConvertResult(now, "s"), nil
}

func convertTimestampToDate(tsStr, unit, tz string) (*ConvertResult, error) {
	tsStr = strings.TrimSpace(tsStr)
	if tsStr == "" {
		return nil, fmt.Errorf("时间戳不能为空")
	}

	val, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("非法的时间戳数值: %s", tsStr)
	}

	// 单位自动推断
	if unit == "" || unit == "auto" {
		digits := len(tsStr)
		if tsStr[0] == '-' {
			digits--
		}
		if digits <= 10 {
			unit = "s"
		} else if digits <= 13 {
			unit = "ms"
		} else if digits <= 16 {
			unit = "us"
		} else {
			unit = "ns"
		}
	}

	var tm time.Time
	switch unit {
	case "s":
		tm = time.Unix(val, 0)
	case "ms":
		tm = time.UnixMilli(val)
	case "us":
		tm = time.UnixMicro(val)
	case "ns":
		tm = time.Unix(0, val)
	default:
		tm = time.Unix(val, 0)
	}

	loc := parseLocation(tz)
	tm = tm.In(loc)

	return buildConvertResult(tm, unit), nil
}

func convertDateToTimestamp(dateStr, tz string) (*ConvertResult, error) {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return nil, fmt.Errorf("日期时间字符串不能为空")
	}

	loc := parseLocation(tz)

	// 支持的常见日期格式
	formats := []string{
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02 15:04",
		"2006/01/02",
		time.RFC3339Nano,
		time.RFC3339,
		time.RFC1123,
	}

	var parsedTime time.Time
	var parseErr error

	for _, fmtStr := range formats {
		if strings.Contains(fmtStr, "Z07:00") || strings.Contains(fmtStr, "MST") {
			// 包含时区信息
			if t, err := time.Parse(fmtStr, dateStr); err == nil {
				parsedTime = t.In(loc)
				parseErr = nil
				break
			}
		} else {
			// 不包含时区，使用传入的时区解析
			if t, err := time.ParseInLocation(fmtStr, dateStr, loc); err == nil {
				parsedTime = t
				parseErr = nil
				break
			}
		}
		parseErr = fmt.Errorf("无法解析日期字符串: %s", dateStr)
	}

	if parseErr != nil {
		return nil, parseErr
	}

	return buildConvertResult(parsedTime, "s"), nil
}
