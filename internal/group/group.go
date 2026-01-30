package group

import (
	"path/filepath"
	"sort"
	"time"

	"codex-status/internal/gitinfo"
	"codex-status/internal/session"
)

type Group struct {
	Root      string
	Sessions  []session.Conversation
	Worktrees []WorktreeGroup
	Latest    time.Time
}

type WorktreeGroup struct {
	Path     string
	Sessions []session.Conversation
	Latest   time.Time
}

type Resolver interface {
	Resolve(cwd string) (gitinfo.Result, bool, error)
}

func GroupConversations(convs []session.Conversation, resolver Resolver) ([]Group, error) {
	groups := map[string]*Group{}
	worktrees := map[string]map[string]*WorktreeGroup{}

	for _, conv := range convs {
		root := conv.Cwd
		worktree := ""
		if conv.Cwd != "" {
			if res, inRepo, err := resolver.Resolve(conv.Cwd); err != nil {
				return nil, err
			} else if inRepo {
				root = res.Root
				worktree = res.Worktree
			}
		}
		if root == "" {
			root = "(unknown)"
		}
		root = filepath.Clean(root)
		if worktree != "" {
			worktree = filepath.Clean(worktree)
		}

		group := groups[root]
		if group == nil {
			group = &Group{Root: root}
			groups[root] = group
			worktrees[root] = map[string]*WorktreeGroup{}
		}

		if worktree == "" || worktree == root {
			group.Sessions = append(group.Sessions, conv)
			if conv.LastTimestamp.After(group.Latest) {
				group.Latest = conv.LastTimestamp
			}
			continue
		}

		wtGroups := worktrees[root]
		wt := wtGroups[worktree]
		if wt == nil {
			wt = &WorktreeGroup{Path: worktree}
			wtGroups[worktree] = wt
		}
		wt.Sessions = append(wt.Sessions, conv)
		if conv.LastTimestamp.After(wt.Latest) {
			wt.Latest = conv.LastTimestamp
		}
		if conv.LastTimestamp.After(group.Latest) {
			group.Latest = conv.LastTimestamp
		}
	}

	result := make([]Group, 0, len(groups))
	for _, group := range groups {
		for _, wt := range worktrees[group.Root] {
			group.Worktrees = append(group.Worktrees, *wt)
		}
		result = append(result, *group)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Latest.Equal(result[j].Latest) {
			return result[i].Root < result[j].Root
		}
		return result[i].Latest.After(result[j].Latest)
	})
	for i := range result {
		sort.Slice(result[i].Sessions, func(a, b int) bool {
			if result[i].Sessions[a].LastTimestamp.Equal(result[i].Sessions[b].LastTimestamp) {
				return result[i].Sessions[a].Title < result[i].Sessions[b].Title
			}
			return result[i].Sessions[a].LastTimestamp.After(result[i].Sessions[b].LastTimestamp)
		})
		sort.Slice(result[i].Worktrees, func(a, b int) bool {
			if result[i].Worktrees[a].Latest.Equal(result[i].Worktrees[b].Latest) {
				return result[i].Worktrees[a].Path < result[i].Worktrees[b].Path
			}
			return result[i].Worktrees[a].Latest.After(result[i].Worktrees[b].Latest)
		})
		for j := range result[i].Worktrees {
			sort.Slice(result[i].Worktrees[j].Sessions, func(a, b int) bool {
				if result[i].Worktrees[j].Sessions[a].LastTimestamp.Equal(result[i].Worktrees[j].Sessions[b].LastTimestamp) {
					return result[i].Worktrees[j].Sessions[a].Title < result[i].Worktrees[j].Sessions[b].Title
				}
				return result[i].Worktrees[j].Sessions[a].LastTimestamp.After(result[i].Worktrees[j].Sessions[b].LastTimestamp)
			})
		}
	}

	return result, nil
}
