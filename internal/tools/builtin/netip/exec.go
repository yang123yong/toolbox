package netip

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// 本地命令的超时时间，按命令类型区分。
const (
	timeoutQuick = 10 * time.Second // ipconfig / 刷新 DNS 缓存
	timeoutPing  = 20 * time.Second // ping（默认 4 个包，含等待回复的时间）
)

// ipconfig 的两种读取模式，对应界面上的两个「刷新」按钮。
const (
	ipconfigModeBasic = "basic"
	ipconfigModeAll   = "all"
)

// ping 发包数量的默认值与上限。
const (
	defaultPingCount = 4
	maxPingCount     = 10
)

// CmdResult 是一次本地命令的执行结果，供前端直接展示。
type CmdResult struct {
	Command string `json:"command"` // 完整命令行（仅回显，便于现场核对）
	Output  string `json:"output"`  // 命令输出（已解码为 UTF-8）
	OK      bool   `json:"ok"`      // 命令是否正常退出
	Message string `json:"message"` // 结论性提示（成功文案 / 失败原因）
	Summary string `json:"summary"` // 结果摘要（Ping 等命令使用，其余命令为空）
}

// runIPConfig 读取本机网络配置（只读查询，不做任何改动）。
func runIPConfig(ctx context.Context, mode string) (CmdResult, error) {
	switch mode {
	case "", ipconfigModeBasic:
		return execLocal(ctx, timeoutQuick, "ipconfig"), nil
	case ipconfigModeAll:
		return execLocal(ctx, timeoutQuick, "ipconfig", "/all"), nil
	default:
		return CmdResult{}, fmt.Errorf("不支持的 ipconfig 模式：%q（可选 basic / all）", mode)
	}
}

// runFlushDNS 刷新本机 DNS 解析缓存。
// 该动作由界面按钮显式触发，命令与参数均写死；仅清空缓存，系统会自动重建，不改动网络配置。
func runFlushDNS(ctx context.Context) CmdResult {
	return execLocal(ctx, timeoutQuick, "ipconfig", "/flushdns")
}

// buildPingArgs 构造 ping 命令参数并限制发包数量范围。
func buildPingArgs(target string, count int) []string {
	if count <= 0 {
		count = defaultPingCount
	}
	if count > maxPingCount {
		count = maxPingCount
	}

	args := []string{"-n", strconv.Itoa(count)}
	if ip := net.ParseIP(strings.Trim(target, "[]")); ip != nil && ip.To4() == nil {
		args = append(args, "-6") // IPv6 目标显式指定协议，避免解析成错误族
	}
	args = append(args, target)
	return args
}

// runPing 对目标主机做连通性测试。
// host 先经 normalizeHost 严格校验，再作为独立参数传给 ping，全程不经过 shell。
func runPing(ctx context.Context, host string, count int) (CmdResult, error) {
	target, err := normalizeHost(host)
	if err != nil {
		return CmdResult{}, err
	}

	args := buildPingArgs(target, count)
	result := execLocal(ctx, timeoutPing, "ping", args...)
	result.Summary = summarizePing(result)
	return result, nil
}

// execLocal 执行一次本地系统命令。
//
// 安全约束见包注释：name 与 args 均为代码内写死的字面量（唯一来自用户输入的参数
// 已在各调用点完成严格校验），且不经过 shell，因此不存在命令注入与通配符展开风险。
func execLocal(ctx context.Context, timeout time.Duration, name string, args ...string) CmdResult {
	command := strings.Join(append([]string{name}, args...), " ")

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := newHiddenCmd(runCtx, name, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()

	result := CmdResult{
		Command: command,
		Output:  normalizeOutput(decodeConsole(buf.Bytes())),
		OK:      err == nil,
	}

	switch {
	case err == nil:
		result.Message = "命令执行完成"
	case runCtx.Err() == context.DeadlineExceeded:
		result.Message = fmt.Sprintf("命令执行超时（超过 %s），已终止", timeout)
	default:
		result.Message = fmt.Sprintf("命令返回非零退出码：%v", err)
	}

	return result
}

// newHiddenCmd 构造一条不弹出控制台窗口的命令。
// 打包后的桌面应用没有控制台，若不隐藏子进程窗口会闪出黑框。
func newHiddenCmd(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = hiddenSysProcAttr()
	return cmd
}

// decodeConsole 把控制台命令输出解码为 UTF-8。
//
// Windows 中文环境（CP936）下 ipconfig / ping 的本地化输出为 GBK 编码，
// 直接按 UTF-8 读取会乱码；英文系统或纯 ASCII 输出则可原样透传。
func decodeConsole(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	if utf8.Valid(raw) {
		return string(raw)
	}
	text, err := simplifiedchinese.GBK.NewDecoder().Bytes(raw)
	if err != nil {
		return string(raw)
	}
	return string(text)
}

// normalizeOutput 统一换行符并去掉尾部空行，便于前端在等宽文本框中展示。
func normalizeOutput(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.TrimRight(text, "\n")
}

// —— Ping 输出解析（中英文输出均兼容）——

var (
	pingSentPattern = regexp.MustCompile(`(?:已发送|Sent)\s*[=:：]\s*(\d+)`)
	pingRecvPattern = regexp.MustCompile(`(?:已接收|Received)\s*[=:：]\s*(\d+)`)
	pingLostPattern = regexp.MustCompile(`(?:丢失|Lost)\s*[=:：]\s*(\d+)`)
	pingLossPattern = regexp.MustCompile(`(\d+)\s*%`)
	pingMinPattern  = regexp.MustCompile(`(?:最短|Minimum)\s*[=:：]\s*(\d+)\s*ms`)
	pingMaxPattern  = regexp.MustCompile(`(?:最长|Maximum)\s*[=:：]\s*(\d+)\s*ms`)
	pingAvgPattern  = regexp.MustCompile(`(?:平均|Average)\s*[=:：]\s*(\d+)\s*ms`)
)

// summarizePing 把 ping 输出归纳成一句话（丢包与往返时延），便于状态提示。
// 解析不出统计信息时回落到命令本身的结论文案（如「命令执行超时」）。
func summarizePing(result CmdResult) string {
	parts := make([]string, 0, 3)

	if sent, ok := matchInt(pingSentPattern, result.Output); ok {
		if received, ok2 := matchInt(pingRecvPattern, result.Output); ok2 {
			parts = append(parts, fmt.Sprintf("发送 %d / 接收 %d", sent, received))
		}
	}
	if lost, ok := matchInt(pingLostPattern, result.Output); ok {
		lossText := fmt.Sprintf("丢失 %d", lost)
		if percent, ok2 := matchInt(pingLossPattern, result.Output); ok2 {
			lossText += fmt.Sprintf("（%d%%）", percent)
		}
		parts = append(parts, lossText)
	}

	rtt := make([]string, 0, 3)
	if minMs, ok := matchInt(pingMinPattern, result.Output); ok {
		rtt = append(rtt, fmt.Sprintf("最短 %dms", minMs))
	}
	if avgMs, ok := matchInt(pingAvgPattern, result.Output); ok {
		rtt = append(rtt, fmt.Sprintf("平均 %dms", avgMs))
	}
	if maxMs, ok := matchInt(pingMaxPattern, result.Output); ok {
		rtt = append(rtt, fmt.Sprintf("最长 %dms", maxMs))
	}
	if len(rtt) > 0 {
		parts = append(parts, "往返 "+strings.Join(rtt, " / "))
	}

	if len(parts) == 0 {
		return result.Message
	}
	return strings.Join(parts, "；")
}

// matchInt 取正则首个捕获组的整数值。
func matchInt(pattern *regexp.Regexp, text string) (int, bool) {
	match := pattern.FindStringSubmatch(text)
	if match == nil {
		return 0, false
	}
	value, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, false
	}
	return value, true
}
