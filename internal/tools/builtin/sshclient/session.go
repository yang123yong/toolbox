// Package sshclient: SSH 连接生命周期、身份认证与会话维护
package sshclient

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
)

// buildSSHClientConfig 构建 SSH 客户端配置
func (t *Tool) buildSSHClientConfig(p *RequestPayload) (*ssh.ClientConfig, error) {
	p.Host = strings.TrimSpace(p.Host)
	if p.Host == "" {
		return nil, errors.New("主机地址不能为空")
	}
	if p.Port == 0 {
		p.Port = 22
	} else if p.Port < 1 || p.Port > 65535 {
		return nil, fmt.Errorf("无效端口号 %d（有效范围 1-65535）", p.Port)
	}
	p.Username = strings.TrimSpace(p.Username)
	if p.Username == "" {
		p.Username = "root"
	}

	var authMethods []ssh.AuthMethod

	if p.AuthType == "key" {
		if p.PrivateKey == "" {
			return nil, errors.New("私钥内容不能为空")
		}

		var signer ssh.Signer
		var err error

		keyBytes := []byte(p.PrivateKey)
		// 检查是否为本地文件路径
		if _, statErr := os.Stat(p.PrivateKey); statErr == nil {
			if fileData, readErr := os.ReadFile(p.PrivateKey); readErr == nil {
				keyBytes = fileData
			}
		}

		if p.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(p.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(keyBytes)
		}

		if err != nil {
			return nil, fmt.Errorf("私钥解析失败: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	} else {
		// 默认密码认证
		authMethods = append(authMethods, ssh.Password(p.Password))
	}

	config := &ssh.ClientConfig{
		User:            p.Username,
		Auth:            authMethods,
		HostKeyCallback: t.verifyHostKey,
		Timeout:         10 * time.Second,
	}

	return config, nil
}

// testConnection 测试主机连接是否成功
func (t *Tool) testConnection(p *RequestPayload) (map[string]any, error) {
	config, err := t.buildSSHClientConfig(p)
	if err != nil {
		return nil, err
	}

	addr := net.JoinHostPort(p.Host, fmt.Sprintf("%d", p.Port))
	conn, err := net.DialTimeout("tcp", addr, config.Timeout)
	if err != nil {
		return nil, fmt.Errorf("TCP 网络连通失败: %w", err)
	}
	defer conn.Close()

	sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, config)
	if err != nil {
		return nil, fmt.Errorf("SSH 身份鉴权失败: %w", err)
	}
	defer sshConn.Close()
	_ = chans
	_ = reqs

	return map[string]any{
		"success": true,
		"message": fmt.Sprintf("成功连接至 %s@%s:%d", p.Username, p.Host, p.Port),
	}, nil
}

// connectSession 建立 SSH 交互会话并启动伪终端
func (t *Tool) connectSession(ctx context.Context, p *RequestPayload) (map[string]any, error) {
	config, err := t.buildSSHClientConfig(p)
	if err != nil {
		return nil, err
	}

	addr := net.JoinHostPort(p.Host, fmt.Sprintf("%d", p.Port))
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("连接远程主机失败: %w", err)
	}

	session, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("创建 SSH 会话失败: %w", err)
	}

	cols := p.Cols
	if cols <= 0 {
		cols = 100
	}
	rows := p.Rows
	if rows <= 0 {
		rows = 30
	}

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	if err := session.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("申请 PTY 伪终端失败: %w", err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("创建标准输入管道失败: %w", err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("创建标准输出管道失败: %w", err)
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("创建错误输出管道失败: %w", err)
	}

	if err := session.Shell(); err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("启动远程 Shell 失败: %w", err)
	}

	sessionID := uuid.New().String()

	sshSess := &SSHSession{
		ID:          sessionID,
		Host:        p.Host,
		Port:        p.Port,
		Username:    p.Username,
		Client:      client,
		Session:     session,
		Stdin:       stdin,
		ConnectedAt: time.Now(),
	}

	t.mu.Lock()
	t.sessions[sessionID] = sshSess
	t.mu.Unlock()

	// 启动数据流监听协程，Stdout 与 Stderr 汇聚推送到前端
	go t.pipeOutput(sessionID, stdout)
	go t.pipeOutput(sessionID, stderr)

	// 会话结束监听协程
	go func() {
		_ = session.Wait()
		_, _ = t.closeSession(sessionID)
		t.mu.RLock()
		currentCtx := t.ctx
		t.mu.RUnlock()
		if currentCtx != nil {
			wailsRuntime.EventsEmit(currentCtx, "ssh:close:"+sessionID, "会话已关闭")
		}
	}()

	return map[string]any{
		"sessionId": sessionID,
		"host":      p.Host,
		"port":      p.Port,
		"username":  p.Username,
	}, nil
}

// closeSession 主动关闭指定会话
func (t *Tool) closeSession(sessionID string) (map[string]any, error) {
	t.mu.Lock()
	sess, ok := t.sessions[sessionID]
	delete(t.sessions, sessionID)
	t.mu.Unlock()

	if !ok || sess == nil {
		return map[string]any{"success": true}, nil
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.isClosed {
		return map[string]any{"success": true}, nil
	}
	sess.isClosed = true

	if sess.SFTPClient != nil {
		_ = sess.SFTPClient.Close()
		sess.SFTPClient = nil
	}
	if sess.Stdin != nil {
		_ = sess.Stdin.Close()
	}
	if sess.Session != nil {
		_ = sess.Session.Close()
	}
	if sess.Client != nil {
		_ = sess.Client.Close()
	}

	return map[string]any{"success": true}, nil
}
