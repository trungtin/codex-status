package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"codex-status/internal/gitinfo"
	"codex-status/internal/group"
	"codex-status/internal/session"
	"codex-status/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	baseDir := defaultSessionsDir()
	flag.StringVar(&baseDir, "base", baseDir, "base directory for sessions")
	flag.Parse()

	baseDir = expandTilde(baseDir)

	now := time.Now()
	files, err := session.FindSessionFiles(baseDir, now, 7)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to scan sessions: %v\n", err)
		os.Exit(1)
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stdout, "No sessions found.")
		return
	}

	convs := make([]session.Conversation, 0, len(files))
	for _, file := range files {
		cwd, lastTimestamp, inProgress, err := session.ParseSessionFile(file, now)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to parse %s: %v\n", file, err)
			continue
		}
		convs = append(convs, session.Conversation{
			Title:         session.TitleFromPath(baseDir, file),
			FilePath:      file,
			Cwd:           cwd,
			LastTimestamp: lastTimestamp,
			InProgress:    inProgress,
		})
	}

	groups, err := group.GroupConversations(convs, gitinfo.NewResolver())
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to group sessions: %v\n", err)
		os.Exit(1)
	}

	model := ui.NewModel(groups)
	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to run UI: %v\n", err)
		os.Exit(1)
	}
}

func defaultSessionsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, ".codex", "sessions")
}

func expandTilde(path string) string {
	if path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return home
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, strings.TrimPrefix(path, "~/"))
	}
	return path
}
