package app

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/routes.golden")

func TestRoutesMatchTheGoldenFile(test *testing.T) {
	want := strings.Join((&server{}).routes().Table(), "\n") + "\n"
	path := filepath.Join("testdata", "routes.golden")
	if *update {
		if err := os.WriteFile(path, []byte(want), 0644); err != nil {
			test.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil || strings.ReplaceAll(string(got), "\r\n", "\n") != want {
		test.Fatalf("routes changed: review the change, then run go test ./internal/app -update\n%s", want)
	}
}
