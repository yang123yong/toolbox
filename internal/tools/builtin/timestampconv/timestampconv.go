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
	_ "time/tzdata"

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
	TimestampSec    int64  `json:"timestampSec"`
	TimestampMS     int64  `json:"timestampMS"`
	TimestampUS     int64  `json:"timestampUS"`
	TimestampNS     int64  `json:"timestampNS"`
	TimestampSecStr string `json:"timestampSecStr"`
	TimestampMSStr  string `json:"timestampMSStr"`
	TimestampUSStr  string `json:"timestampUSStr"`
	TimestampNSStr  string `json:"timestampNSStr"`
	Formatted       string `json:"formatted"`    // 2026-09-15 16:59:48.000
	ISO8601         string `json:"iso8601"`      // 2026-09-15T16:59:48+08:00
	RFC2822         string `json:"rfc2822"`      // Tue, 15 Sep 2026 16:59:48 CST
	TimezoneName    string `json:"timezoneName"` // CST (UTC+08:00)
	DayOfWeek       string `json:"dayOfWeek"`    // 星期二
	DayOfYear       int    `json:"dayOfYear"`    // 258
	DetectedUnit    string `json:"detectedUnit"` // s | ms | us | ns
	Relative        string `json:"relative"`     // 相对当前时间描述
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	switch p.Action {
	case "", ActionNow:
		return getNowResult(p.Timezone)
	case ActionTimestampToDate:
		return convertTimestampToDate(p.Timestamp, p.Unit, p.Timezone)
	case ActionDateToTimestamp:
		return convertDateToTimestamp(p.DateStr, p.Timezone)
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

func parseLocation(tz string) (*time.Location, error) {
	if tz == "" || strings.EqualFold(tz, "local") {
		return time.Local, nil
	}
	if strings.EqualFold(tz, "utc") {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("无法加载时区 %q: %w", tz, err)
	}
	return loc, nil
}

func formatRelativeTime(target, now time.Time) string {
	diff := target.Sub(now)
	suffix := "前"
	if diff > 0 {
		suffix = "后"
	} else {
		diff = -diff
	}
	if diff < time.Second {
		return "就是此刻"
	}
	secs := int64(diff.Seconds())
	switch {
	case secs < 60:
		return fmt.Sprintf("%d 秒%s", secs, suffix)
	case secs < 3600:
		return fmt.Sprintf("%d 分钟%s", secs/60, suffix)
	case secs < 86400:
		hours := secs / 3600
		mins := (secs % 3600) / 60
		if mins > 0 {
			return fmt.Sprintf("%d 小时 %d 分钟%s", hours, mins, suffix)
		}
		return fmt.Sprintf("%d 小时%s", hours, suffix)
	case secs < 86400*30:
		return fmt.Sprintf("%d 天%s", secs/86400, suffix)
	case secs < 86400*365:
		return fmt.Sprintf("约 %d 个月%s", secs/(86400*30), suffix)
	default:
		return fmt.Sprintf("约 %d 年%s", secs/(86400*365), suffix)
	}
}

func buildConvertResult(tm time.Time, unit string) *ConvertResult {
	weekdays := []string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}
	sec := tm.Unix()
	ms := tm.UnixMilli()
	us := tm.UnixMicro()
	ns := tm.UnixNano()

	zoneName, offsetSec := tm.Zone()
	sign := "+"
	absOff := offsetSec
	if absOff < 0 {
		sign = "-"
		absOff = -absOff
	}
	offsetLabel := fmt.Sprintf("UTC%s%02d:%02d", sign, absOff/3600, (absOff%3600)/60)
	if zoneName != "" && zoneName != "UTC" && !strings.HasPrefix(zoneName, "UTC") {
		zoneName = fmt.Sprintf("%s (%s)", zoneName, offsetLabel)
	} else {
		zoneName = offsetLabel
	}

	return &ConvertResult{
		TimestampSec:    sec,
		TimestampMS:     ms,
		TimestampUS:     us,
		TimestampNS:     ns,
		TimestampSecStr: strconv.FormatInt(sec, 10),
		TimestampMSStr:  strconv.FormatInt(ms, 10),
		TimestampUSStr:  strconv.FormatInt(us, 10),
		TimestampNSStr:  strconv.FormatInt(ns, 10),
		Formatted:       tm.Format("2006-01-02 15:04:05.000"),
		ISO8601:         tm.Format(time.RFC3339),
		RFC2822:         tm.Format(time.RFC1123),
		TimezoneName:    zoneName,
		DayOfWeek:       weekdays[tm.Weekday()],
		DayOfYear:       tm.YearDay(),
		DetectedUnit:    unit,
		Relative:        formatRelativeTime(tm, time.Now()),
	}
}

func getNowResult(tz string) (*ConvertResult, error) {
	loc, err := parseLocation(tz)
	if err != nil {
		return nil, err
	}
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
		return nil, fmt.Errorf("不支持的时间戳单位: %q (支持 s/ms/us/ns/auto)", unit)
	}

	loc, err := parseLocation(tz)
	if err != nil {
		return nil, err
	}
	tm = tm.In(loc)

	return buildConvertResult(tm, unit), nil
}

func convertDateToTimestamp(dateStr, tz string) (*ConvertResult, error) {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return nil, fmt.Errorf("日期时间字符串不能为空")
	}

	loc, err := parseLocation(tz)
	if err != nil {
		return nil, err
	}

	// 支持的常见日期格式（含无时区 T 分隔、毫秒、带时区偏移、紧凑数字日期等）
	formats := []string{
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05 -0700",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006/01/02 15:04:05.999999999",
		"2006/01/02 15:04:05",
		"2006/01/02 15:04",
		"2006/01/02",
		"20060102150405",
		"20060102",
		time.RFC3339Nano,
		time.RFC3339,
		time.RFC1123Z,
		time.RFC1123,
	}

	var parsedTime time.Time
	var parseErr error

	for _, fmtStr := range formats {
		if strings.Contains(fmtStr, "Z07:00") || strings.Contains(fmtStr, "MST") || strings.Contains(fmtStr, "-0700") {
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
