package gitinfo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestResolveNonRepo(t *testing.T) {
	resolver := NewResolver()

	path := t.TempDir()
	_, inRepo, err := resolver.Resolve(path)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if inRepo {
		t.Fatalf("expected inRepo=false")
	}
}

func TestResolveRepo(t *testing.T) {
	if !gitAvailable() {
		t.Skip("git not available")
	}

	repo := t.TempDir()
	runGitCommand(t, repo, "init")
	runGitCommand(t, repo, "config", "user.email", "test@example.com")
	runGitCommand(t, repo, "config", "user.name", "Test")
	writeFile(t, filepath.Join(repo, "README.md"), "hello")
	runGitCommand(t, repo, "add", ".")
	runGitCommand(t, repo, "commit", "-m", "init")

	resolver := NewResolver()
	res, inRepo, err := resolver.Resolve(repo)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !inRepo {
		t.Fatalf("expected inRepo=true")
	}
	expectedRoot := evalSymlinks(t, repo)
	if evalSymlinks(t, res.Root) != expectedRoot {
		t.Fatalf("expected root %q, got %q", expectedRoot, res.Root)
	}
	if evalSymlinks(t, res.Worktree) != expectedRoot {
		t.Fatalf("expected worktree %q, got %q", expectedRoot, res.Worktree)
	}
}

func TestResolveWorktree(t *testing.T) {
	if !gitAvailable() {
		t.Skip("git not available")
	}

	repo := t.TempDir()
	runGitCommand(t, repo, "init")
	runGitCommand(t, repo, "config", "user.email", "test@example.com")
	runGitCommand(t, repo, "config", "user.name", "Test")
	writeFile(t, filepath.Join(repo, "README.md"), "hello")
	runGitCommand(t, repo, "add", ".")
	runGitCommand(t, repo, "commit", "-m", "init")

	worktree := filepath.Join(t.TempDir(), "wt")
	runGitCommand(t, repo, "worktree", "add", worktree)

	resolver := NewResolver()
	res, inRepo, err := resolver.Resolve(worktree)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !inRepo {
		t.Fatalf("expected inRepo=true")
	}
	expectedRoot := evalSymlinks(t, repo)
	expectedWorktree := evalSymlinks(t, worktree)
	if evalSymlinks(t, res.Root) != expectedRoot {
		t.Fatalf("expected root %q, got %q", expectedRoot, res.Root)
	}
	if evalSymlinks(t, res.Worktree) != expectedWorktree {
		t.Fatalf("expected worktree %q, got %q", expectedWorktree, res.Worktree)
	}
}

func gitAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func runGitCommand(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_TERMINAL_PROMPT=0",
	)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v (output: %s)", args, err, string(output))
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func evalSymlinks(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("EvalSymlinks %s: %v", path, err)
	}
	return resolved
}
