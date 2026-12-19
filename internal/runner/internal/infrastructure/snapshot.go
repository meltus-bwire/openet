package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/meltus-bwire/openet/internal/shared"
)

// Snapshot writes the committed files of a repository into base/source using a private
// index.
// @param ctx bounds the run
// @param dir the repository or worktree
// @param base an existing empty directory
// @returns an error when the directory cannot be created or Git fails.
func Snapshot(ctx context.Context, dir, base string) error {
	source := filepath.Join(base, folderSource)
	if err := os.Mkdir(source, privateDirectoryMode); err != nil {
		return err
	}
	for _, args := range [][]string{{argumentReadTree, argumentHEAD}, {argumentCheckoutIndex, flagAll, prefixFlag + filepath.ToSlash(source) + "/"}} {
		command := exec.CommandContext(ctx, toolGit, args...)
		command.Dir = dir
		command.Env = append(os.Environ(), indexFileVariable+filepath.Join(base, folderIndex))
		shared.PrepareProcess(command)
		if err := command.Run(); err != nil {
			return fmt.Errorf("prepare sandbox snapshot: %w", err)
		}
	}
	return nil
}

// ImportSnapshot replaces a task worktree with the files in base/source after checking
// them.
// @param ctx bounds the run
// @param dir the task worktree
// @param base holds the source directory to import
// @returns an error when dir is not a task worktree, an entry is unsafe, the worktree
// changed meanwhile or a file operation fails.
func ImportSnapshot(ctx context.Context, dir, base string) error {
	source := filepath.Join(base, folderSource)
	next, old := filepath.Join(base, folderNext), filepath.Join(base, folderPrevious)
	dot, err := os.Lstat(filepath.Join(dir, ".git"))
	if err != nil || !dot.Mode().IsRegular() {
		return errors.New("expected a task worktree")
	}
	err = filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := strings.ToLower(strings.TrimRight(entry.Name(), ". "))
		if name == ".git" || name == "git~1" || strings.Contains(entry.Name(), ":") {
			return fmt.Errorf("unsafe sandbox entry %q", entry.Name())
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(next, rel)
		if entry.IsDir() {
			return os.Mkdir(target, privateDirectoryMode)
		}
		if entry.Type()&os.ModeSymlink != 0 {
			link, failure := os.Readlink(path)
			if failure != nil || filepath.IsAbs(link) || !filepath.IsLocal(filepath.Join(filepath.Dir(rel), link)) {
				return fmt.Errorf("unsafe sandbox symlink %s", rel)
			}
			return os.Symlink(link, target)
		}
		info, problem := entry.Info()
		if problem != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported sandbox file %s", rel)
		}
		file, problem := os.Open(path)
		if problem != nil {
			return problem
		}
		defer file.Close()
		mode := os.FileMode(privateFileMode)
		if info.Mode().Perm()&executableBits != 0 {
			mode = privateExecutableMode
		}
		out, problem := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if problem != nil {
			return problem
		}
		_, problem = out.ReadFrom(file)
		return errors.Join(problem, out.Close())
	})
	if err != nil {
		return err
	}
	if status, fault := shared.Git(dir, argumentStatus, flagPorcelain, flagIgnored); fault != nil || status != "" {
		return errors.New("the host task worktree changed while isolated work ran. Inspect both copies")
	}
	gitfile, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(next, ".git"), gitfile, privateFileMode); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err = os.Rename(dir, old); err != nil {
		return err
	}
	if err = os.Rename(next, dir); err != nil {
		return errors.Join(err, os.Rename(old, dir))
	}
	return os.RemoveAll(old)
}
