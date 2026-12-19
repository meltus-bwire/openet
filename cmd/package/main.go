// Run with go run ./cmd/package from the module root. No external packaging tools.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func add(z *zip.Writer, filename, name string, executable bool) {
	b, e := os.ReadFile(filename)
	check(e)
	h := &zip.FileHeader{Name: filepath.ToSlash(name), Method: zip.Deflate}
	if executable {
		h.SetMode(0755)
	} else {
		h.SetMode(0644)
	}
	w, e := z.CreateHeader(h)
	check(e)
	_, e = w.Write(b)
	check(e)
}
func main() {
	out := flag.String("out", "dist", "destination for the builds")
	flag.Parse()
	check(os.MkdirAll(*out, 0755))
	dest, e := filepath.Abs(*out)
	check(e)
	tmp, e := os.MkdirTemp(dest, "build-")
	check(e)
	defer os.RemoveAll(tmp)
	var sums bytes.Buffer
	pack := func(id string, files func(*zip.Writer)) {
		name := "bitcrew-" + id + ".zip"
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		files(z)
		check(z.Close())
		check(os.WriteFile(filepath.Join(dest, name), buf.Bytes(), 0644))
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(buf.Bytes()), name)
		fmt.Println(name, buf.Len())
	}
	for _, target := range []string{"linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64", "windows-amd64", "windows-arm64"} {
		platform, arch, _ := strings.Cut(target, "-")
		binary := "bitcrew"
		if platform == "windows" {
			binary += ".exe"
		}
		file := filepath.Join(tmp, binary)
		c := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags=-s -w", "-o", file, ".")
		c.Env = append(os.Environ(), "GOOS="+platform, "GOARCH="+arch, "CGO_ENABLED=0")
		c.Stderr = os.Stderr
		check(c.Run())
		pack(target, func(z *zip.Writer) {
			add(z, file, binary, true)
			for _, name := range []string{"README.md", "ARCHITECTURE.md", "web/Geist-LICENSE.txt"} {
				add(z, name, filepath.Base(name), false)
			}
		})
	}
	pack("source", func(z *zip.Writer) {
		for _, pattern := range []string{"*.go", "*.md", "go.mod", "web/*", "runner/*", "art/*.py", "art/*.md", "cmd/package/*.go", "qa/*.py", ".github/workflows/*.yml"} {
			matches, e := filepath.Glob(pattern)
			check(e)
			for _, file := range matches {
				add(z, file, filepath.Join("bitcrew", file), false)
			}
		}
	})
	check(os.WriteFile(filepath.Join(dest, "SHA256SUMS.txt"), sums.Bytes(), 0644))
}
