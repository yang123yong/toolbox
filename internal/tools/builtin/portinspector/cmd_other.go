//go:build !windows

package portinspector

import "os/exec"

func setHideWindow(cmd *exec.Cmd) {}
