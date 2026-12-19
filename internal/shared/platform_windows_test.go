package shared

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runThroughShim(test *testing.T, arguments ...string) (string, error) {
	test.Helper()
	shim := filepath.Join(test.TempDir(), "provider.cmd")
	script := "@echo off\r\necho [%~1][%~2][%~3][%~4]\r\n"
	if err := os.WriteFile(shim, []byte(script), 0700); err != nil {
		test.Fatal(err)
	}
	command := exec.CommandContext(context.Background(), shim, arguments...)
	if err := PrepareProvider(command); err != nil {
		return "", err
	}
	output, err := command.Output()
	return strings.TrimSpace(string(output)), err
}

func TestCommandShimKeepsEmptyArguments(test *testing.T) {
	got, err := runThroughShim(test, "--tools", "", "--model", "sonnet")
	if err != nil || got != "[--tools][][--model][sonnet]" {
		test.Fatalf("got %q, %v", got, err)
	}
}

func TestCommandShimKeepsArgumentsWithSpacesWhole(test *testing.T) {
	got, err := runThroughShim(test, "--label", "two words", "--model", "sonnet")
	if err != nil || got != "[--label][two words][--model][sonnet]" {
		test.Fatalf("got %q, %v", got, err)
	}
}

func TestCommandShimRejectsShellMetacharacters(test *testing.T) {
	for _, argument := range []string{"a&b", "50%", `say "hi"`, "a|b", `ends with\ `[:10] + `\`} {
		if _, err := runThroughShim(test, argument); err == nil {
			test.Fatalf("accepted %q", argument)
		}
	}
}
