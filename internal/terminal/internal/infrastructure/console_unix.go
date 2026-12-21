//go:build !windows

package infrastructure

import (
	"os"
	"os/exec"
	"sync"

	"github.com/creack/pty"
)

type unixConsole struct {
	file    *os.File
	command *exec.Cmd
	once    sync.Once
}

func (console *unixConsole) Read(buffer []byte) (int, error) { return console.file.Read(buffer) }

func (console *unixConsole) Write(data []byte) (int, error) { return console.file.Write(data) }

func (console *unixConsole) Resize(columns, rows int) error {
	return pty.Setsize(console.file, &pty.Winsize{Rows: uint16(rows), Cols: uint16(columns)})
}

func (console *unixConsole) Close() error {
	var failure error
	console.once.Do(func() {
		_ = console.command.Process.Kill()
		failure = console.file.Close()
		go func() { _ = console.command.Wait() }()
	})
	return failure
}

// Start runs a program attached to a new pseudo terminal.
// @param program the executable
// @param arguments its arguments
// @param folder the working directory
// @param environment the environment as KEY=value entries
// @param columns the terminal width in characters
// @param rows the terminal height in characters
// @returns the terminal's console, or an error when the program cannot start.
func Start(program string, arguments []string, folder string, environment []string, columns, rows int) (Console, error) {
	command := exec.Command(program, arguments...)
	command.Dir = folder
	command.Env = environment
	file, err := pty.StartWithSize(command, &pty.Winsize{Rows: uint16(rows), Cols: uint16(columns)})
	if err != nil {
		return nil, err
	}
	return &unixConsole{file: file, command: command}, nil
}
