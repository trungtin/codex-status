package ui

import (
	"strings"

	"codex-status/internal/group"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	groups        []group.Group
	spinner       spinner.Model
	hasInProgress bool
	viewport      viewport.Model
	viewportReady bool
}

func NewModel(groups []group.Group) Model {
	s := spinner.New()
	s.Spinner = spinner.Line

	hasProgress := false
	for _, g := range groups {
		for _, conv := range g.Sessions {
			if conv.InProgress {
				hasProgress = true
				break
			}
		}
		if hasProgress {
			break
		}
		for _, wt := range g.Worktrees {
			for _, conv := range wt.Sessions {
				if conv.InProgress {
					hasProgress = true
					break
				}
			}
			if hasProgress {
				break
			}
		}
	}

	return Model{
		groups:        groups,
		spinner:       s,
		hasInProgress: hasProgress,
	}
}

func (m Model) Init() tea.Cmd {
	if m.hasInProgress {
		return m.spinner.Tick
	}
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		height := msg.Height - 1
		if height < 0 {
			height = 0
		}
		if !m.viewportReady {
			m.viewport = viewport.New(msg.Width, height)
			m.viewportReady = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = height
		}
		m.viewport.SetContent(m.buildContent())
	}

	if m.hasInProgress {
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
		if m.viewportReady {
			m.viewport.SetContent(m.buildContent())
		}
	}

	if m.viewportReady {
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if !m.viewportReady {
		return "Loading sessions..."
	}
	return m.viewport.View() + "\nq to quit"
}

func (m Model) buildContent() string {
	var builder strings.Builder
	spinnerView := ""
	if m.hasInProgress {
		spinnerView = m.spinner.View()
	}

	for _, g := range m.groups {
		builder.WriteString("- ")
		builder.WriteString(g.Root)
		builder.WriteString(":\n")
		for _, conv := range g.Sessions {
			builder.WriteString("  - ")
			if conv.InProgress {
				builder.WriteString(spinnerView)
				builder.WriteString(" ")
			}
			builder.WriteString(conv.Title)
			builder.WriteString("\n")
		}
		for _, wt := range g.Worktrees {
			builder.WriteString("  - ")
			builder.WriteString(wt.Path)
			builder.WriteString(":\n")
			for _, conv := range wt.Sessions {
				builder.WriteString("    - ")
				if conv.InProgress {
					builder.WriteString(spinnerView)
					builder.WriteString(" ")
				}
				builder.WriteString(conv.Title)
				builder.WriteString("\n")
			}
		}
	}

	return strings.TrimSuffix(builder.String(), "\n")
}
