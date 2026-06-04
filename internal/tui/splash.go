package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/zhangli/ds-craft/internal/version"
)

// SplashStartMsg is sent when the splash screen should transition to the main TUI.
type SplashStartMsg struct{}

// splashModel is the splash screen Bubble Tea model.
type splashModel struct {
	width   int
	height  int
	start   time.Time
	mode    string
	model   string
}

// NewSplashModel creates a new splash screen model.
func NewSplashModel(mode, model string) splashModel {
	return splashModel{
		start: time.Now(),
		mode:  mode,
		model: model,
	}
}

func (m splashModel) Init() tea.Cmd {
	return tea.Tick(time.Millisecond*50, func(t time.Time) tea.Msg {
		return SplashStartMsg{}
	})
}

func (m splashModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Any key skips the splash.
		return m, tea.Quit

	case SplashStartMsg:
		// Auto-skip after 1.5 seconds.
		elapsed := time.Since(m.start)
		if elapsed >= 1500*time.Millisecond {
			return m, tea.Quit
		}
		return m, tea.Tick(1500*time.Millisecond-elapsed, func(t time.Time) tea.Msg {
			return SplashStartMsg{}
		})
	}
	return m, nil
}

func (m splashModel) View() string {
	whale := splashArt()

	brand := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#569CD6")).
		Bold(true).
		Render("DS-Craft")

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888")).
		Render("DeepSeek Agent Coding Tool")

	info := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666")).
		Render(fmt.Sprintf("%s | Mode: %s | Model: %s", version.Short(), m.mode, m.model))

	hint := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#555555")).
		Italic(true).
		Render("Press any key to continue...")

	sep := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#333333")).
		Render("─────────────────────────────────────")

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		whale,
		"",
		brand,
		subtitle,
		sep,
		info,
		"",
		hint,
	)

	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

// splashArt returns the ASCII whale art.
func splashArt() string {
	art := `         ★  ·  ✦
        🐋
   ╭───────────────╮
   │               │
   │   DS-Craft    │
   │   DeepSeek    │
   │   Agent       │
   │               │
   ╰───────────────╯
    ═══════════════
     ~~~~~~~~~~~~~~~~`

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#569CD6")).
		Render(art)
}
