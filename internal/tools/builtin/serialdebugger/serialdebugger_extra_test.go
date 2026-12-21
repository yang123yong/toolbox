package serialdebugger

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.bug.st/serial"
)

type fakeSerialPort struct {
	reads    [][]byte
	readErr  error
	onRead   func()
	writes   [][]byte
	writeErr error
	closed   bool
	dtr      bool
	rts      bool
	dtrErr   error
	rtsErr   error
}

func (f *fakeSerialPort) SetMode(*serial.Mode) error { return nil }

func (f *fakeSerialPort) Read(p []byte) (int, error) {
	if f.onRead != nil {
		f.onRead()
	}
	if len(f.reads) > 0 {
		chunk := f.reads[0]
		f.reads = f.reads[1:]
		copy(p, chunk)
		return len(chunk), nil
	}
	if f.readErr != nil {
		return 0, f.readErr
	}
	return 0, io.EOF
}

func (f *fakeSerialPort) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	cp := append([]byte(nil), p...)
	f.writes = append(f.writes, cp)
	return len(p), nil
}

func (f *fakeSerialPort) Drain() error                       { return nil }
func (f *fakeSerialPort) ResetInputBuffer() error            { return nil }
func (f *fakeSerialPort) ResetOutputBuffer() error           { return nil }
func (f *fakeSerialPort) SetReadTimeout(time.Duration) error { return nil }
func (f *fakeSerialPort) Break(time.Duration) error          { return nil }
func (f *fakeSerialPort) Close() error                       { f.closed = true; return nil }

func (f *fakeSerialPort) GetModemStatusBits() (*serial.ModemStatusBits, error) {
	return &serial.ModemStatusBits{}, nil
}

func (f *fakeSerialPort) SetDTR(dtr bool) error {
	if f.dtrErr != nil {
		return f.dtrErr
	}
	f.dtr = dtr
	return nil
}

func (f *fakeSerialPort) SetRTS(rts bool) error {
	if f.rtsErr != nil {
		return f.rtsErr
	}
	f.rts = rts
	return nil
}

var _ serial.Port = (*fakeSerialPort)(nil)

func TestSerialDebugger_ParsePortModeBranches(t *testing.T) {
	if _, _, _, err := parsePortMode(RequestPayload{}); err == nil {
		t.Fatal("空端口应报错")
	}
	if _, _, _, err := parsePortMode(RequestPayload{Port: "COM1", BaudRate: -1}); err == nil {
		t.Fatal("负波特率应报错")
	}
	if _, _, _, err := parsePortMode(RequestPayload{Port: "COM1", DataBits: 4}); err == nil {
		t.Fatal("数据位 4 应报错")
	}
	if _, _, _, err := parsePortMode(RequestPayload{Port: "COM1", DataBits: 9}); err == nil {
		t.Fatal("数据位 9 应报错")
	}
	if _, _, _, err := parsePortMode(RequestPayload{Port: "COM1", StopBits: 3}); err == nil {
		t.Fatal("非法停止位应报错")
	}
	if _, _, _, err := parsePortMode(RequestPayload{Port: "COM1", Parity: "weird"}); err == nil {
		t.Fatal("非法校验位应报错")
	}

	port, mode, cfg, err := parsePortMode(RequestPayload{Port: " COM1 "})
	if err != nil {
		t.Fatalf("默认参数解析失败: %v", err)
	}
	if port != "COM1" || mode.BaudRate != 115200 || mode.DataBits != 8 || mode.Parity != serial.NoParity || mode.StopBits != serial.OneStopBit {
		t.Fatalf("默认模式异常: port=%q mode=%+v", port, mode)
	}
	if cfg.Port != "COM1" || cfg.BaudRate != 115200 || cfg.DataBits != 8 || cfg.StopBits != 1 || cfg.Parity != "none" {
		t.Fatalf("默认配置异常: %+v", cfg)
	}

	_, mode, cfg, err = parsePortMode(RequestPayload{Port: "COM2", BaudRate: 9600, DataBits: 7, StopBits: 1.5, Parity: " EVEN "})
	if err != nil {
		t.Fatalf("自定义参数解析失败: %v", err)
	}
	if mode.BaudRate != 9600 || mode.DataBits != 7 || mode.StopBits != serial.OnePointFiveStopBits || mode.Parity != serial.EvenParity {
		t.Fatalf("自定义模式异常: %+v", mode)
	}
	if cfg.Parity != "even" || cfg.StopBits != 1.5 {
		t.Fatalf("自定义配置异常: %+v", cfg)
	}

	for _, p := range []string{"odd", "mark", "space"} {
		if _, _, cfg, err := parsePortMode(RequestPayload{Port: "COM3", StopBits: 2, Parity: p}); err != nil || cfg.Parity != p {
			t.Fatalf("校验位 %q 解析失败: %+v err=%v", p, cfg, err)
		}
	}
}

func TestSerialDebugger_OpenErrorsAndClose(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if _, err := tool.Run(ctx, `{bad`); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"unknown"}`); err == nil {
		t.Fatal("未知操作应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"open","port":""}`); err == nil {
		t.Fatal("空端口打开应报错")
	}

	missingPort := filepath.Join(t.TempDir(), "missing-serial-port")
	if _, err := tool.Run(ctx, `{"action":"open","port":"`+strings.ReplaceAll(missingPort, `\`, `\\`)+`"}`); err == nil || !strings.Contains(err.Error(), "打开串口") {
		t.Fatalf("不存在的串口应返回打开失败，实际: %v", err)
	}

	// 已连接状态下关闭端口：应释放句柄、记录关闭日志且重复关闭幂等
	fake := &fakeSerialPort{}
	tool.port = fake
	tool.connected = true
	tool.config.Port = "COM9"
	tool.stopChan = make(chan struct{})
	res, err := tool.handleClose()
	if err != nil {
		t.Fatalf("handleClose 失败: %v", err)
	}
	st := res.(StatusResult)
	if st.Connected || !fake.closed {
		t.Fatalf("关闭后状态异常: connected=%v closed=%v", st.Connected, fake.closed)
	}
	if len(st.Logs) != 1 || st.Logs[0].Direction != "sys" || !strings.Contains(st.Logs[0].Text, "COM9 已关闭") {
		t.Fatalf("关闭日志异常: %+v", st.Logs)
	}
	if res2, err := tool.handleClose(); err != nil || len(res2.(StatusResult).Logs) != 1 {
		t.Fatalf("重复关闭应幂等: %+v err=%v", res2, err)
	}

	// DTR / RTS 设置成功与失败
	fake2 := &fakeSerialPort{}
	tool.port = fake2
	tool.connected = true
	tool.stopChan = make(chan struct{})
	if _, err := tool.handleSetDTR(RequestPayload{DTR: true}); err != nil || !fake2.dtr {
		t.Fatalf("设置 DTR 失败: dtr=%v err=%v", fake2.dtr, err)
	}
	if _, err := tool.handleSetRTS(RequestPayload{RTS: true}); err != nil || !fake2.rts {
		t.Fatalf("设置 RTS 失败: rts=%v err=%v", fake2.rts, err)
	}
	fake2.dtrErr = errors.New("dtr failed")
	if _, err := tool.handleSetDTR(RequestPayload{DTR: false}); err == nil || !strings.Contains(err.Error(), "设置 DTR 引脚失败") {
		t.Fatalf("DTR 失败应返回错误，实际: %v", err)
	}
	fake2.rtsErr = errors.New("rts failed")
	if _, err := tool.handleSetRTS(RequestPayload{RTS: false}); err == nil || !strings.Contains(err.Error(), "设置 RTS 引脚失败") {
		t.Fatalf("RTS 失败应返回错误，实际: %v", err)
	}
	_ = fake2.Close()
}

func TestSerialDebugger_HandleSendWithFakePort(t *testing.T) {
	tool := New()
	fake := &fakeSerialPort{}
	tool.port = fake
	tool.connected = true
	tool.config.Port = "COM7"
	tool.stopChan = make(chan struct{})
	defer func() {
		_ = fake.Close()
		tool.port = nil
		tool.connected = false
	}()

	res, err := tool.handleSend(RequestPayload{DataType: "text", Data: "AT", AppendCrlf: true})
	if err != nil {
		t.Fatalf("发送文本失败: %v", err)
	}
	if len(fake.writes) != 1 || string(fake.writes[0]) != "AT\r\n" {
		t.Fatalf("文本写入内容异常: %q", fake.writes)
	}
	st := res.(StatusResult)
	if st.TxBytes != 4 || len(st.Logs) != 1 || st.Logs[0].Direction != "tx" || st.Logs[0].Format != "text" {
		t.Fatalf("发送文本状态异常: %+v", st)
	}

	if _, err := tool.handleSend(RequestPayload{DataType: "hex", Data: "0x01 0x0A"}); err != nil {
		t.Fatalf("发送 HEX 失败: %v", err)
	}
	if len(fake.writes) != 2 || string(fake.writes[1]) != "\x01\x0a" {
		t.Fatalf("HEX 写入内容异常: %x", fake.writes)
	}
	st = tool.getOverallStatus()
	last := st.Logs[len(st.Logs)-1]
	if last.Format != "hex" || last.Hex != "01 0A" || last.Size != 2 {
		t.Fatalf("HEX 日志异常: %+v", last)
	}

	if _, err := tool.handleSend(RequestPayload{DataType: "hex", Data: "A"}); err == nil {
		t.Fatal("奇数位 HEX 应报错")
	}
	if _, err := tool.handleSend(RequestPayload{DataType: "text", Data: ""}); err == nil {
		t.Fatal("空文本发送应报错")
	}
	fake.writeErr = errors.New("write failed")
	if _, err := tool.handleSend(RequestPayload{DataType: "text", Data: "x"}); err == nil || !strings.Contains(err.Error(), "串口写入失败") {
		t.Fatalf("写入失败应返回错误，实际: %v", err)
	}
}

func TestSerialDebugger_ReadLoop(t *testing.T) {
	// 读取到数据后遇到错误：记录 RX、累加字节数并自动断开
	tool := New()
	fake := &fakeSerialPort{reads: [][]byte{[]byte("ok")}, readErr: io.EOF}
	tool.port = fake
	tool.connected = true
	tool.config.Port = "COM4"
	tool.stopChan = make(chan struct{})
	tool.readLoop("COM4", fake, tool.stopChan)

	if !fake.closed || tool.connected {
		t.Fatalf("读取中断后应关闭端口: closed=%v connected=%v", fake.closed, tool.connected)
	}
	st := tool.getOverallStatus()
	if st.RxBytes != 2 || len(st.Logs) != 2 {
		t.Fatalf("读取日志/统计异常: rx=%d logs=%+v", st.RxBytes, st.Logs)
	}
	if st.Logs[0].Direction != "rx" || st.Logs[0].Text != "ok" || st.Logs[0].Hex != "6F 6B" {
		t.Fatalf("RX 日志异常: %+v", st.Logs[0])
	}
	if st.Logs[1].Direction != "sys" || !strings.Contains(st.Logs[1].Text, "串口读取中断") {
		t.Fatalf("中断日志异常: %+v", st.Logs[1])
	}

	// 主动关闭信号触发时，读取错误不应再记录中断日志
	tool2 := New()
	stop := make(chan struct{})
	fake2 := &fakeSerialPort{readErr: io.EOF, onRead: func() { close(stop) }}
	tool2.port = fake2
	tool2.connected = true
	tool2.stopChan = stop
	tool2.readLoop("COM5", fake2, stop)
	if fake2.closed || !tool2.connected || len(tool2.getOverallStatus().Logs) != 0 {
		t.Fatalf("主动停止不应关闭端口或记录日志: closed=%v connected=%v", fake2.closed, tool2.connected)
	}
}
