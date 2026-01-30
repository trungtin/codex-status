package session

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestFindSessionFiles(t *testing.T) {
	baseDir := t.TempDir()

	paths := []string{
		filepath.Join(baseDir, "2025", "01", "02", "rollout-aaa.jsonl"),
		filepath.Join(baseDir, "2025", "01", "03", "rollout-bbb.jsonl"),
	}
	for _, p := range paths {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte("{}\n"), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}

	other := filepath.Join(baseDir, "2025", "01", "03", "note.txt")
	if err := os.WriteFile(other, []byte("ignore"), 0o644); err != nil {
		t.Fatalf("write other: %v", err)
	}

	now := time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)
	got, err := FindSessionFiles(baseDir, now, 7)
	if err != nil {
		t.Fatalf("FindSessionFiles: %v", err)
	}
	sort.Strings(got)
	if len(got) != len(paths) {
		t.Fatalf("expected %d files, got %d", len(paths), len(got))
	}
	for i, p := range paths {
		if got[i] != p {
			t.Fatalf("expected %q, got %q", p, got[i])
		}
	}
}

func TestFindSessionFilesLast7Days(t *testing.T) {
	baseDir := t.TempDir()

	files := []string{
		filepath.Join(baseDir, "2026", "01", "30", "rollout-aaa.jsonl"),
		filepath.Join(baseDir, "2026", "01", "24", "rollout-bbb.jsonl"),
		filepath.Join(baseDir, "2026", "01", "23", "rollout-ccc.jsonl"),
		filepath.Join(baseDir, "2025", "12", "31", "rollout-ddd.jsonl"),
	}
	for _, p := range files {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte("{}\n"), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}

	now := time.Date(2026, 1, 30, 9, 0, 0, 0, time.UTC)
	got, err := FindSessionFiles(baseDir, now, 7)
	if err != nil {
		t.Fatalf("FindSessionFiles: %v", err)
	}
	sort.Strings(got)

	expected := []string{
		filepath.Join(baseDir, "2026", "01", "24", "rollout-bbb.jsonl"),
		filepath.Join(baseDir, "2026", "01", "30", "rollout-aaa.jsonl"),
	}
	if len(got) != len(expected) {
		t.Fatalf("expected %d files, got %d", len(expected), len(got))
	}
	for i, p := range expected {
		if got[i] != p {
			t.Fatalf("expected %q, got %q", p, got[i])
		}
	}
}

func TestTitleFromPath(t *testing.T) {
	baseDir := filepath.Join("/tmp", "sessions")
	path := filepath.Join(baseDir, "2025", "01", "02", "rollout-aaa.jsonl")

	got := TitleFromPath(baseDir, path)
	if got != "2025/01/02/rollout-aaa" {
		t.Fatalf("unexpected title: %q", got)
	}
}

func TestParseSessionFile(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 10, 0, 0, time.UTC)
	content := strings.Join([]string{
		`{"timestamp":"2026-01-30T12:00:00Z","type":"session_meta","payload":{"cwd":"/repo"}}`,
		`{"timestamp":"2026-01-30T12:05:00Z","type":"response_item","payload":{"type":"message","role":"assistant"}}`,
	}, "\n") + "\n"

	path := filepath.Join(t.TempDir(), "rollout-aaa.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	cwd, ts, inProgress, err := ParseSessionFile(path, now)
	if err != nil {
		t.Fatalf("ParseSessionFile: %v", err)
	}
	if cwd != "/repo" {
		t.Fatalf("expected cwd /repo, got %q", cwd)
	}
	if inProgress {
		t.Fatalf("expected inProgress=false")
	}
	expectedTS := time.Date(2026, 1, 30, 12, 5, 0, 0, time.UTC)
	if !ts.Equal(expectedTS) {
		t.Fatalf("expected timestamp %s, got %s", expectedTS, ts)
	}
}

func TestParseSessionFileInProgress(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 05, 05, 0, time.UTC)
	content := strings.Join([]string{
		`{"timestamp":"2026-01-30T12:00:00Z","type":"session_meta","payload":{"cwd":"/repo"}}`,
		`{"timestamp":"2026-01-30T12:05:00Z","type":"response_item","payload":{"type":"message","role":"user"}}`,
	}, "\n") + "\n\n"

	path := filepath.Join(t.TempDir(), "rollout-bbb.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, _, inProgress, err := ParseSessionFile(path, now)
	if err != nil {
		t.Fatalf("ParseSessionFile: %v", err)
	}
	if !inProgress {
		t.Fatalf("expected inProgress=true")
	}
}

func TestParseSessionFileTokenCount(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 10, 0, 0, time.UTC)
	content := strings.Join([]string{
		`{"timestamp":"2026-01-30T12:00:00Z","type":"session_meta","payload":{"cwd":"/repo"}}`,
		`{"timestamp":"2026-01-30T12:05:00Z","type":"event_msg","payload":{"type":"token_count"}}`,
	}, "\n") + "\n"

	path := filepath.Join(t.TempDir(), "rollout-ccc.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, _, inProgress, err := ParseSessionFile(path, now)
	if err != nil {
		t.Fatalf("ParseSessionFile: %v", err)
	}
	if inProgress {
		t.Fatalf("expected inProgress=false")
	}
}

func TestParseSessionFileTurnAbortedNoSpinner(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 10, 0, 0, time.UTC)
	content := strings.Join([]string{
		`{"timestamp":"2026-01-30T12:00:00Z","type":"session_meta","payload":{"cwd":"/repo"}}`,
		`{"timestamp":"2026-01-30T12:09:00Z","type":"event_msg","payload":{"type":"turn_aborted"}}`,
	}, "\n") + "\n"

	path := filepath.Join(t.TempDir(), "rollout-ddd.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, _, inProgress, err := ParseSessionFile(path, now)
	if err != nil {
		t.Fatalf("ParseSessionFile: %v", err)
	}
	if inProgress {
		t.Fatalf("expected inProgress=false")
	}
}

func TestParseSessionFileStaleUserNoSpinner(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 10, 0, 0, time.UTC)
	content := strings.Join([]string{
		`{"timestamp":"2026-01-30T12:00:00Z","type":"session_meta","payload":{"cwd":"/repo"}}`,
		`{"timestamp":"2026-01-30T12:09:45Z","type":"response_item","payload":{"type":"message","role":"user"}}`,
	}, "\n") + "\n"

	path := filepath.Join(t.TempDir(), "rollout-eee.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, _, inProgress, err := ParseSessionFile(path, now)
	if err != nil {
		t.Fatalf("ParseSessionFile: %v", err)
	}
	if inProgress {
		t.Fatalf("expected inProgress=false")
	}
}

func TestParseSessionFileAssistantBeforeUserNoSpinner(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 10, 0, 0, time.UTC)
	content := strings.Join([]string{
		`{"timestamp":"2026-01-30T12:00:00Z","type":"session_meta","payload":{"cwd":"/repo"}}`,
		`{"timestamp":"2026-01-30T12:05:00Z","type":"response_item","payload":{"type":"message","role":"user"}}`,
		`{"timestamp":"2026-01-30T12:06:00Z","type":"response_item","payload":{"type":"message","role":"assistant"}}`,
		`{"timestamp":"2026-01-30T12:07:00Z","type":"event_msg","payload":{"type":"stream_update"}}`,
	}, "\n") + "\n"

	path := filepath.Join(t.TempDir(), "rollout-fff.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, _, inProgress, err := ParseSessionFile(path, now)
	if err != nil {
		t.Fatalf("ParseSessionFile: %v", err)
	}
	if inProgress {
		t.Fatalf("expected inProgress=false")
	}
}

func TestParseSessionFileRecentUserShowsSpinner(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 10, 0, 0, time.UTC)
	content := strings.Join([]string{
		`{"timestamp":"2026-01-30T12:00:00Z","type":"session_meta","payload":{"cwd":"/repo"}}`,
		`{"timestamp":"2026-01-30T12:09:55Z","type":"response_item","payload":{"type":"message","role":"user"}}`,
	}, "\n") + "\n"

	path := filepath.Join(t.TempDir(), "rollout-ggg.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, _, inProgress, err := ParseSessionFile(path, now)
	if err != nil {
		t.Fatalf("ParseSessionFile: %v", err)
	}
	if !inProgress {
		t.Fatalf("expected inProgress=true")
	}
}
