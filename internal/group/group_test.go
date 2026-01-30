package group

import (
	"testing"
	"time"

	"codex-status/internal/gitinfo"
	"codex-status/internal/session"
)

type fakeResolver struct {
	items map[string]struct {
		result gitinfo.Result
		inRepo bool
	}
}

func (f fakeResolver) Resolve(cwd string) (gitinfo.Result, bool, error) {
	item, ok := f.items[cwd]
	if !ok {
		return gitinfo.Result{}, false, nil
	}
	return item.result, item.inRepo, nil
}

func TestGroupConversations(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 0, 0, 0, time.UTC)
	convs := []session.Conversation{
		{Title: "c1", Cwd: "/repo", FilePath: "/repo/a", LastTimestamp: now.Add(-2 * time.Hour)},
		{Title: "c2", Cwd: "/repo-wt", FilePath: "/repo-wt/b", LastTimestamp: now.Add(-1 * time.Hour)},
		{Title: "c3", Cwd: "/other", FilePath: "/other/c", LastTimestamp: now.Add(-3 * time.Hour)},
	}

	resolver := fakeResolver{items: map[string]struct {
		result gitinfo.Result
		inRepo bool
	}{
		"/repo":    {result: gitinfo.Result{Root: "/repo", Worktree: "/repo"}, inRepo: true},
		"/repo-wt": {result: gitinfo.Result{Root: "/repo", Worktree: "/repo-wt"}, inRepo: true},
	}}

	groups, err := GroupConversations(convs, resolver)
	if err != nil {
		t.Fatalf("GroupConversations: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(groups))
	}

	var repoGroup *Group
	var otherGroup *Group
	for i := range groups {
		if groups[i].Root == "/repo" {
			repoGroup = &groups[i]
		}
		if groups[i].Root == "/other" {
			otherGroup = &groups[i]
		}
	}

	if repoGroup == nil || otherGroup == nil {
		t.Fatalf("missing expected groups")
	}

	if len(repoGroup.Sessions) != 1 || repoGroup.Sessions[0].Title != "c1" {
		t.Fatalf("expected c1 in root sessions")
	}
	if len(repoGroup.Worktrees) != 1 || repoGroup.Worktrees[0].Path != "/repo-wt" {
		t.Fatalf("expected worktree group /repo-wt")
	}
	if len(repoGroup.Worktrees[0].Sessions) != 1 || repoGroup.Worktrees[0].Sessions[0].Title != "c2" {
		t.Fatalf("expected c2 in worktree sessions")
	}

	if len(otherGroup.Sessions) != 1 || otherGroup.Sessions[0].Title != "c3" {
		t.Fatalf("expected c3 in other sessions")
	}
}

func TestGroupSortingByTimestamp(t *testing.T) {
	now := time.Date(2026, 1, 30, 12, 0, 0, 0, time.UTC)
	convs := []session.Conversation{
		{Title: "older", Cwd: "/repo", FilePath: "/repo/a", LastTimestamp: now.Add(-4 * time.Hour)},
		{Title: "newer", Cwd: "/repo", FilePath: "/repo/b", LastTimestamp: now.Add(-1 * time.Hour)},
		{Title: "other", Cwd: "/other", FilePath: "/other/c", LastTimestamp: now.Add(-2 * time.Hour)},
	}

	resolver := fakeResolver{items: map[string]struct {
		result gitinfo.Result
		inRepo bool
	}{
		"/repo":  {result: gitinfo.Result{Root: "/repo", Worktree: "/repo"}, inRepo: true},
		"/other": {result: gitinfo.Result{Root: "/other", Worktree: "/other"}, inRepo: true},
	}}

	groups, err := GroupConversations(convs, resolver)
	if err != nil {
		t.Fatalf("GroupConversations: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(groups))
	}
	if groups[0].Root != "/repo" {
		t.Fatalf("expected /repo first, got %q", groups[0].Root)
	}
	if groups[0].Sessions[0].Title != "newer" {
		t.Fatalf("expected newest session first, got %q", groups[0].Sessions[0].Title)
	}
}
