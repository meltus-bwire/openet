package app

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMarkdownRendererStaysSafeAndCorrect(test *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		test.Skip("node is not installed, so the dashboard's Markdown renderer cannot be exercised here")
	}
	cases := filepath.Join("testdata", "markdown.test.cjs")
	renderer := filepath.Join("..", "..", "web", "markdown.js")
	output, err := exec.Command(node, cases, renderer).CombinedOutput()
	if err != nil {
		test.Fatalf("%v\n%s", err, output)
	}
}
