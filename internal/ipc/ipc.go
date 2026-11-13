package ipc

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"toolbox/internal/userstore"
)

// ForwardPayload 跨进程转发的文件与动作载荷
type ForwardPayload struct {
	Tool   string `json:"tool"`
	Action string `json:"action"`
	File   string `json:"file"`
}

type PortInfo struct {
	Port int `json:"port"`
	PID  int `json:"pid"`
}

// Instance 封装运行中的主实例 IPC 服务
type Instance struct {
	listener net.Listener
	portFile string
	lockFile string
	mu       sync.Mutex
	closed   bool
}

// TryForwardOrListen 检查是否已有运行中的同类工具实例。
// 若已有实例，则将当前文件载荷转发给已有实例并返回 (nil, true, nil)；
// 若无实例，则将当前进程提升为主实例，启动本地监听并返回 (inst, false, nil)。
func TryForwardOrListen(tool, action, file string, onReceive func(ForwardPayload)) (*Instance, bool, error) {
	if tool == "" {
		return nil, false, nil
	}

	tempDir := os.TempDir()
	lockPath := filepath.Join(tempDir, fmt.Sprintf(".toolbox_ipc_%s.lock", tool))
	portPath := filepath.Join(tempDir, fmt.Sprintf(".toolbox_ipc_%s.port", tool))

	// 获取文件互斥锁，避免多进程并发启动竞争
	unlock, err := userstore.Lock(lockPath)
	if err != nil {
		// 锁超时或失败，尝试直接向可能已有的端口转发
		if forwarded := forwardToPort(portPath, tool, action, file); forwarded {
			return nil, true, nil
		}
		return nil, false, err
	}
	defer unlock()

	// 1. 检查已有端口文件并尝试连接转发
	if forwardToPort(portPath, tool, action, file) {
		return nil, true, nil
	}

	// 2. 无活跃实例，当前进程成为主实例，启动本地监听
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, false, fmt.Errorf("启动 IPC 监听失败: %w", err)
	}

	port := listener.Addr().(*net.TCPAddr).Port
	infoRaw, _ := json.Marshal(PortInfo{Port: port, PID: os.Getpid()})
	_ = os.WriteFile(portPath, infoRaw, 0600)

	inst := &Instance{
		listener: listener,
		portFile: portPath,
		lockFile: lockPath,
	}

	// 启动后台连接监听协程
	go inst.acceptLoop(onReceive)

	return inst, false, nil
}

func forwardToPort(portPath, tool, action, file string) bool {
	data, err := os.ReadFile(portPath)
	if err != nil {
		return false
	}

	var info PortInfo
	if err := json.Unmarshal(data, &info); err != nil || info.Port <= 0 {
		_ = os.Remove(portPath)
		return false
	}

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", info.Port), 300*time.Millisecond)
	if err != nil {
		// 端口无法连通，说明原有进程已退出或崩溃，清理过期文件
		_ = os.Remove(portPath)
		return false
	}
	defer conn.Close()

	payload := ForwardPayload{
		Tool:   tool,
		Action: action,
		File:   file,
	}
	encoder := json.NewEncoder(conn)
	if err := encoder.Encode(payload); err != nil {
		return false
	}

	// 读取 ACK 确认
	var ack map[string]any
	_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	decoder := json.NewDecoder(conn)
	_ = decoder.Decode(&ack)

	return true
}

func (inst *Instance) acceptLoop(onReceive func(ForwardPayload)) {
	for {
		conn, err := inst.listener.Accept()
		if err != nil {
			inst.mu.Lock()
			isClosed := inst.closed
			inst.mu.Unlock()
			if isClosed {
				return
			}
			continue
		}

		go func(c net.Conn) {
			defer c.Close()
			_ = c.SetReadDeadline(time.Now().Add(1 * time.Second))
			var payload ForwardPayload
			if err := json.NewDecoder(c).Decode(&payload); err == nil {
				if onReceive != nil {
					onReceive(payload)
				}
				_ = json.NewEncoder(c).Encode(map[string]any{"ok": true})
			}
		}(conn)
	}
}

// Close 退出并清理资源
func (inst *Instance) Close() error {
	inst.mu.Lock()
	defer inst.mu.Unlock()
	if inst.closed {
		return nil
	}
	inst.closed = true
	_ = os.Remove(inst.portFile)
	return inst.listener.Close()
}
