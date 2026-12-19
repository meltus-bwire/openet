//go:build darwin || linux

package shared

import (
	"os"
	"os/exec"
	"runtime"
	"syscall"
)

// ProjectLock opens a lock file and takes an exclusive, non-blocking lock on it.
// @param path the lock file
// @returns the open file that holds the lock, and an error when the file cannot be opened
// or is locked by another process.
func ProjectLock(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, privateFileMode)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

// PrepareProcess puts a command in its own process group and makes cancellation kill the
// whole group.
// @param command a command that has not started
func PrepareProcess(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
}

// OpenBrowser opens a URL in the default browser.
// @param url the address to open
// @returns an error when the opener command fails.
func OpenBrowser(url string) error {
	name := linuxBrowserOpener
	if runtime.GOOS == macSystem {
		name = macBrowserOpener
	}
	return exec.Command(name, url).Run()
}

// PrepareProvider prepares a provider or adapter command to be killed with its children.
// @param command a command that has not started
// @returns nil.
func PrepareProvider(command *exec.Cmd) error { PrepareProcess(command); return nil }
