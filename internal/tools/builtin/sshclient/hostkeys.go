package sshclient

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"toolbox/internal/userstore"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func (t *Tool) verifyHostKey(hostname string, remote net.Addr, key ssh.PublicKey) error {
	dir, err := userstore.Dir()
	if err != nil { return err }
	if err = os.MkdirAll(dir, 0700); err != nil { return err }
	path := filepath.Join(dir, "ssh_known_hosts")
	unlock, err := userstore.Lock(path+".lock")
	if err != nil { return err }
	defer unlock()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil { return err }
	if err = file.Close(); err != nil { return err }
	verify, err := knownhosts.New(path)
	if err != nil { return fmt.Errorf("读取主机信任记录失败: %w", err) }
	err = verify(hostname, remote, key)
	if err == nil { return nil }
	var keyErr *knownhosts.KeyError
	if !errors.As(err, &keyErr) { return err }
	if len(keyErr.Want) > 0 {
		return fmt.Errorf("SSH 主机密钥已变化，连接已阻止。请核实服务器身份后更新 %s；当前指纹: %s", path, ssh.FingerprintSHA256(key))
	}
	t.mu.RLock()
	ctx := t.ctx
	t.mu.RUnlock()
	if ctx == nil { return errors.New("首次连接需要在桌面应用中确认 SSH 主机指纹") }
	choice, err := wailsRuntime.MessageDialog(ctx, wailsRuntime.MessageDialogOptions{
		Type: wailsRuntime.QuestionDialog, Title: "确认 SSH 主机身份",
		Message: fmt.Sprintf("首次连接 %s\n\n主机指纹：\n%s\n\n请与服务器管理员核对。确认后将保存信任记录。", hostname, ssh.FingerprintSHA256(key)),
		Buttons: []string{"信任并连接", "取消"}, DefaultButton: "取消", CancelButton: "取消",
	})
	if err != nil { return err }
	if choice != "信任并连接" { return errors.New("已取消信任该 SSH 主机，连接未建立") }
	old, err := os.ReadFile(path)
	if err != nil { return err }
	if len(old) > 0 && old[len(old)-1] != '\n' { old = append(old, '\n') }
	line := knownhosts.Line([]string{knownhosts.Normalize(hostname)}, key) + "\n"
	return userstore.WriteFile(path, append(old, []byte(line)...), 0600)
}
