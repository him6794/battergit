//go:build windows
// +build windows

package checker

import (
	"os/exec"
	"syscall"
)

// hideWindow 設定命令隱藏視窗（Windows 專用）
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}
