package sshclient

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
	"toolbox/internal/userstore"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// verifyKnownHostLocked 在调用方已持有 known_hosts 锁时确保文件存在并校验主机密钥
func verifyKnownHostLocked(path, hostname string, remote net.Addr, key ssh.PublicKey) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	verify, err := knownhosts.New(path)
	if err != nil {
		return fmt.Errorf("读取主机信任记录失败: %w", err)
	}
	return verify(hostname, remote, key)
}

func (t *Tool) verifyHostKey(hostname string, remote net.Addr, key ssh.PublicKey) error {
	dir, err := userstore.Dir()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "ssh_known_hosts")

	// 校验阶段只在短临界区内持锁：首次连接等待用户确认指纹最长可达 120 秒，
	// 期间若一直占锁会阻塞其他 SSH 连接的 known_hosts 读取与校验。
	unlock, err := userstore.Lock(path + ".lock")
	if err != nil {
		return err
	}
	err = verifyKnownHostLocked(path, hostname, remote, key)
	unlock()
	if err == nil {
		return nil
	}
	var keyErr *knownhosts.KeyError
	if !errors.As(err, &keyErr) {
		return err
	}
	if len(keyErr.Want) > 0 {
		return fmt.Errorf("SSH 主机密钥已变化，连接已阻止。请核实服务器身份后更新 %s；当前指纹: %s", path, ssh.FingerprintSHA256(key))
	}
	t.mu.RLock()
	ctx := t.ctx
	t.mu.RUnlock()
	if ctx == nil {
		return errors.New("首次连接需要在桌面应用中确认 SSH 主机指纹")
	}

	reqID := fmt.Sprintf("chk_%d", time.Now().UnixNano())
	respCh := make(chan bool, 1)

	t.pendingConfirmMu.Lock()
	t.pendingConfirms[reqID] = respCh
	t.pendingConfirmMu.Unlock()

	defer func() {
		t.pendingConfirmMu.Lock()
		delete(t.pendingConfirms, reqID)
		t.pendingConfirmMu.Unlock()
	}()

	fingerprint := ssh.FingerprintSHA256(key)
	wailsRuntime.EventsEmit(ctx, "ssh:confirm_host_key", map[string]any{
		"requestId":   reqID,
		"hostname":    hostname,
		"remote":      remote.String(),
		"fingerprint": fingerprint,
		"keyType":     key.Type(),
	})

	select {
	case approved := <-respCh:
		if !approved {
			return errors.New("已取消信任该 SSH 主机，连接未建立")
		}
	case <-time.After(120 * time.Second):
		return errors.New("等待主机公钥指纹信任确认超时（120秒）")
	case <-ctx.Done():
		return errors.New("连接已取消")
	}

	// 写入阶段重新加锁并重读文件：确认期间其他连接可能已追加新的主机记录
	unlock, err = userstore.Lock(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	old, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(old) > 0 && old[len(old)-1] != '\n' {
		old = append(old, '\n')
	}
	line := knownhosts.Line([]string{knownhosts.Normalize(hostname)}, key) + "\n"
	return userstore.WriteFile(path, append(old, []byte(line)...), 0600)
}
