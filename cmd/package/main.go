package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func add(archive *zip.Writer, filename, name string, executable bool) {
	data, err := os.ReadFile(filename)
	check(err)
	header := &zip.FileHeader{Name: filepath.ToSlash(name), Method: zip.Deflate}
	if executable {
		header.SetMode(sharedExecutableMode)
	} else {
		header.SetMode(sharedFileMode)
	}
	writer, err := archive.CreateHeader(header)
	check(err)
	_, err = writer.Write(data)
	check(err)
}
func main() {
	out := flag.String(optionOut, defaultOutputFolder, "destination for the builds")
	version := flag.String(optionVersion, "", "release version to build into the binaries, without the v prefix")
	next := flag.Bool(optionNext, false, "print the version the commits since the last tag call for, then exit")
	initial := flag.String(optionInitial, defaultInitialVersion, "with -next, the version to count from when no release tag exists")
	flag.Parse()
	if *next {
		pending, err := pendingRelease(*initial)
		check(err)
		fmt.Println(pending)
		return
	}
	linker := "-s -w"
	if *version != "" {
		if !semanticVersion.MatchString(*version) {
			check(fmt.Errorf("%q is not a version like 1.2.3", *version))
		}
		linker += " -X github.com/meltus-bwire/openet.release=" + strings.TrimPrefix(*version, prefixV)
	}
	check(os.MkdirAll(*out, sharedExecutableMode))
	dest, failure := filepath.Abs(*out)
	check(failure)
	tmp, failure := os.MkdirTemp(dest, buildFolderPattern)
	check(failure)
	defer os.RemoveAll(tmp)
	var sums bytes.Buffer
	pack := func(id string, files func(*zip.Writer)) {
		name := archivePrefix + id + ".zip"
		var buf bytes.Buffer
		archive := zip.NewWriter(&buf)
		files(archive)
		check(archive.Close())
		check(os.WriteFile(filepath.Join(dest, name), buf.Bytes(), sharedFileMode))
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(buf.Bytes()), name)
		fmt.Println(name, buf.Len())
	}
	for _, target := range []string{argumentLinuxAmd64, argumentLinuxArm64, argumentDarwinAmd64, argumentDarwinArm64, argumentWindowsAmd64, argumentWindowsArm64} {
		platform, arch, _ := strings.Cut(target, "-")
		binary := binaryOpenet
		if platform == platformWindows {
			binary += ".exe"
		}
		file := filepath.Join(tmp, binary)
		command := exec.Command(toolGo, argumentBuild, flagBuildvcsFalse, flagTrimpath, linkerFlagPrefix+linker, flagO, file, "./cmd/openet")
		command.Env = append(os.Environ(), targetSystemVariable+platform, targetArchitectureVariable+arch, argumentCGOENABLED0)
		command.Stderr = os.Stderr
		check(command.Run())
		pack(target, func(otherArchive *zip.Writer) {
			add(otherArchive, file, binary, true)
			for _, name := range []string{argumentREADMEMd, argumentLICENSE, argumentWebGeistLICENSETxt} {
				add(otherArchive, name, filepath.Base(name), false)
			}
		})
	}
	pack(sourceArchive, func(nextArchive *zip.Writer) {
		for _, pattern := range []string{"*.go", "*.md", argumentGoMod, argumentLICENSE} {
			matches, problem := filepath.Glob(pattern)
			check(problem)
			for _, file := range matches {
				add(nextArchive, file, filepath.Join(folderOpenet, file), false)
			}
		}
		for _, tree := range []string{argumentCmd, argumentInternal, argumentWeb, argumentRunner, argumentArt, argumentQa, argumentDocs, ".github"} {
			check(filepath.WalkDir(tree, func(file string, entry fs.DirEntry, fault error) error {
				if fault != nil || entry.IsDir() {
					return fault
				}
				add(nextArchive, file, filepath.Join(folderOpenet, file), false)
				return nil
			}))
		}
	})
	check(os.WriteFile(filepath.Join(dest, fileSHA256SUMSTxt), sums.Bytes(), sharedFileMode))
}
