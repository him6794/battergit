//go:build !windows
// +build !windows

package checker

import "os/exec"

// hideWindow 在非 Windows 平台不需要做任何事
func hideWindow(cmd *exec.Cmd) {
	// 非 Windows 平台不需要隱藏視窗
}
