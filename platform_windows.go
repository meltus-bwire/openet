//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func projectLock(path string) (*os.File, error) {
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(ptr, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}
func native(name string) string { return filepath.Join(os.Getenv("SystemRoot"), "System32", name) }
func prepareProcess(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	c.Cancel = func() error {
		kill := exec.Command(native("taskkill.exe"), "/T", "/F", "/PID", strconv.Itoa(c.Process.Pid))
		kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if kill.Run() != nil {
			return c.Process.Kill()
		}
		return nil
	}
}
func openBrowser(url string) error {
	return exec.Command(native("rundll32.exe"), "url.dll,FileProtocolHandler", url).Run()
}

// Honor npm-provided .cmd shims on Windows. Only fixed adapter switches and
// validated model names are allowed here. Prompts always use stdin.
func prepareProvider(c *exec.Cmd) error {
	prepareProcess(c)
	if !strings.EqualFold(filepath.Ext(c.Path), ".cmd") && !strings.EqualFold(filepath.Ext(c.Path), ".bat") {
		return nil
	}
	if !filepath.IsAbs(c.Path) || strings.ContainsAny(c.Path, "%\"\r\n") {
		return errors.New("use an absolute provider PATH without substitutions")
	}
	argv := strings.Join(c.Args[1:], " ")
	if strings.ContainsAny(argv, "%\"\r\n&|<>^!()") {
		return errors.New("invalid provider argument")
	}
	c.SysProcAttr.CmdLine = `cmd.exe /d /v:off /s /c ""` + c.Path + `" ` + argv + `"`
	c.Path = native("cmd.exe")
	return nil
}
