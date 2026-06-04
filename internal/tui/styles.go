package tui

import "github.com/charmbracelet/lipgloss"

// Color palette — centralized for easy theme switching.
var (
	ColorUser      = lipgloss.Color("#4EC9B0") // 青绿 — user messages
	ColorAssistant = lipgloss.Color("#569CD6") // 蓝色 — assistant (DeepSeek brand)
	ColorSystem    = lipgloss.Color("#888888") // 灰色 — system messages
	ColorThinking  = lipgloss.Color("#808080") // 灰色 — reasoning/thinking
	ColorTool      = lipgloss.Color("#DCDCAA") // 黄色 — tool calls
	ColorResult    = lipgloss.Color("#6A9955") // 绿色 — tool results
	ColorError     = lipgloss.Color("#F44747") // 红色 — errors
	ColorConfirm   = lipgloss.Color("#CE9178") // 橙色 — confirmation prompts
	ColorStatusBg  = lipgloss.Color("#264F78") // 深蓝 — status bar background
	ColorStatusFg  = lipgloss.Color("#FFFFFF") // 白色 — status bar text
)

// Pre-defined styles for message labels and elements.
var (
	// Message title styles — prefixed before message content.
	StyleUserLabel = lipgloss.NewStyle().
			Foreground(ColorUser).Bold(true)

	StyleAssistantLabel = lipgloss.NewStyle().
				Foreground(ColorAssistant).Bold(true)

	StyleSystemLabel = lipgloss.NewStyle().
				Foreground(ColorSystem).Bold(true)

	StyleThinkingLabel = lipgloss.NewStyle().
				Foreground(ColorThinking).Italic(true)

	StyleToolLabel = lipgloss.NewStyle().
			Foreground(ColorTool).Bold(true)

	StyleResultLabel = lipgloss.NewStyle().
				Foreground(ColorResult)

	StyleErrorLabel = lipgloss.NewStyle().
			Foreground(ColorError).Bold(true)

	StyleConfirmLabel = lipgloss.NewStyle().
				Foreground(ColorConfirm).Bold(true)

	// Status bar — full-width with background color.
	StyleStatusBar = lipgloss.NewStyle().
			Foreground(ColorStatusFg).
			Background(ColorStatusBg).
			Padding(0, 1)

	// Content styles — applied to message body text.
	StyleThinkingContent = lipgloss.NewStyle().
				Foreground(ColorThinking).Italic(true)

	StyleErrorContent = lipgloss.NewStyle().
				Foreground(ColorError)
)
