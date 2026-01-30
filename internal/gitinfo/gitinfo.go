package gitinfo

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Result struct {
	Root     string
	Worktree string
}

type Resolver interface {
	Resolve(cwd string) (Result, bool, error)
}

type GitResolver struct{}

func NewResolver() GitResolver {
	return GitResolver{}
}

func (GitResolver) Resolve(cwd string) (Result, bool, error) {
	commonDir, err := gitOutput(cwd, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		commonDir, err = gitOutput(cwd, "rev-parse", "--git-common-dir")
		if err != nil {
			return Result{}, false, nil
		}
	}

	worktree, err := gitOutput(cwd, "rev-parse", "--path-format=absolute", "--show-toplevel")
	if err != nil {
		worktree, err = gitOutput(cwd, "rev-parse", "--show-toplevel")
		if err != nil {
			return Result{}, false, nil
		}
	}

	commonDir = strings.TrimSpace(commonDir)
	worktree = strings.TrimSpace(worktree)

	if !filepath.IsAbs(commonDir) {
		commonDir = filepath.Join(cwd, commonDir)
	}
	if !filepath.IsAbs(worktree) {
		worktree = filepath.Join(cwd, worktree)
	}

	root := filepath.Dir(commonDir)
	return Result{Root: filepath.Clean(root), Worktree: filepath.Clean(worktree)}, true, nil
}

func gitOutput(cwd string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", cwd}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	return stdout.String(), nil
}
