package infrastructure

import (
	"context"
	"os"
	"strings"
	"sync"
	"syscall"

	"github.com/UserExistsError/conpty"
)

type windowsConsole struct {
	pseudo *conpty.ConPty
	once   sync.Once
}

func (console *windowsConsole) Read(buffer []byte) (int, error) { return console.pseudo.Read(buffer) }

func (console *windowsConsole) Write(data []byte) (int, error) { return console.pseudo.Write(data) }

func (console *windowsConsole) Resize(columns, rows int) error {
	return console.pseudo.Resize(columns, rows)
}

func (console *windowsConsole) Close() error {
	var failure error
	console.once.Do(func() {
		if process, err := os.FindProcess(console.pseudo.Pid()); err == nil {
			_ = process.Kill()
		}
		failure = console.pseudo.Close()
	})
	return failure
}

// Start runs a program attached to a new pseudo console.
// @param program the executable
// @param arguments its arguments
// @param folder the working directory
// @param environment the environment as KEY=value entries
// @param columns the terminal width in characters
// @param rows the terminal height in characters
// @returns the terminal's console, or an error when the program cannot start.
func Start(program string, arguments []string, folder string, environment []string, columns, rows int) (Console, error) {
	parts := []string{syscall.EscapeArg(program)}
	for _, argument := range arguments {
		parts = append(parts, syscall.EscapeArg(argument))
	}
	pseudo, err := conpty.Start(strings.Join(parts, " "), conpty.ConPtyDimensions(columns, rows), conpty.ConPtyWorkDir(folder), conpty.ConPtyEnv(environment))
	if err != nil {
		return nil, err
	}
	console := &windowsConsole{pseudo: pseudo}
	go func() {
		_, _ = pseudo.Wait(context.Background())
		_ = console.Close()
	}()
	return console, nil
}
