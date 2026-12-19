package shared

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// ProjectLock opens a lock file with no sharing, so only one process can hold it.
// @param path the lock file
// @returns the open file that holds the lock, and an error when the file is held by
// another process or cannot be created.
func ProjectLock(path string) (*os.File, error) {
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(ptr, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}
func native(name string) string {
	return filepath.Join(os.Getenv(variableSystemRoot), folderSystem32, name)
}

// PrepareProcess hides the command's window and makes cancellation kill its whole process
// tree.
// @param command a command that has not started
func PrepareProcess(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	command.Cancel = func() error {
		kill := exec.Command(native(killTreeProgram), "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid))
		kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if kill.Run() != nil {
			return command.Process.Kill()
		}
		return nil
	}
}

// OpenBrowser opens a URL in the default browser.
// @param url the address to open
// @returns an error when the opener command fails.
func OpenBrowser(url string) error {
	return exec.Command(native(browserLauncherProgram), "url.dll,FileProtocolHandler", url).Run()
}

// PrepareProvider prepares a provider or adapter command, routing .cmd and .bat shims
// through cmd.exe with each argument kept intact.
// @param command a command that has not started
// @returns an error when the shim path is not absolute or an argument contains a shell
// metacharacter.
func PrepareProvider(command *exec.Cmd) error {
	PrepareProcess(command)
	if !strings.EqualFold(filepath.Ext(command.Path), ".cmd") && !strings.EqualFold(filepath.Ext(command.Path), ".bat") {
		return nil
	}
	if !filepath.IsAbs(command.Path) || strings.ContainsAny(command.Path, "%\"\r\n") {
		return errors.New("use an absolute provider PATH without substitutions")
	}
	var quoted []string
	for _, argument := range command.Args[1:] {
		if strings.ContainsAny(argument, "%\"\r\n&|<>^!()") {
			return errors.New("invalid provider argument")
		}
		if argument == "" || strings.ContainsAny(argument, " \t") {
			if strings.HasSuffix(argument, `\`) {
				return errors.New("invalid provider argument")
			}
			argument = `"` + argument + `"`
		}
		quoted = append(quoted, argument)
	}
	command.SysProcAttr.CmdLine = `cmd.exe /d /v:off /s /c ""` + command.Path + `" ` + strings.Join(quoted, " ") + `"`
	command.Path = native(commandInterpreter)
	return nil
}
