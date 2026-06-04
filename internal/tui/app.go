package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Stream messages sent from API goroutine to Bubble Tea event loop.
type StreamChunkMsg struct{ Content string }
type StreamReasoningMsg struct{ Content string }
type StreamDoneMsg struct{}
type StreamErrorMsg struct{ Err error }

// Tool call messages.
type ToolCallStartMsg struct {
	Name string
	Args string
}
type ToolCallResultMsg struct {
	Name   string
	Result string
}
type ToolConfirmRequestMsg struct {
	Name    string
	Args    string
	Respond chan bool // agent goroutine blocks on this
}

// ModeSwitchMsg is sent to TUI when mode changes at runtime.
type ModeSwitchMsg struct{ Mode string }

// ModelSwitchMsg is sent to TUI when model changes at runtime.
type ModelSwitchMsg struct{ Model string }

// Model is the top-level TUI model.
type Model struct {
	viewport viewport.Model
	input    textarea.Model
	messages []string
	stream   strings.Builder
	reason   strings.Builder // reasoning content buffer

	width  int
	height int

	// Callback when user sends a message. Should use p.Send() for responses.
	OnSend func(message string)
	// Callback when user switches mode via /mode command.
	OnModeSwitch func(newMode string)
	// Callback when user switches model via /model command.
	OnModelSwitch func(newModel string)
	// Callback when user changes a setting (key, value).
	OnSettingChange func(key, value string)
	// Callback when user commits sandbox changes.
	OnSandboxCommit func()
	// Callback when user discards sandbox changes.
	OnSandboxDiscard func()
	// Whether we are currently streaming a response.
	streaming bool
	// Current mode: ask | plan | craft | yolo | sandbox
	mode string
	// Available modes for cycling.
	modes []string
	// Current model name (e.g. deepseek-v4-flash)
	model string
	// Language: zh | en
	lang string

	// Tool confirmation state.
	confirmPending *ToolConfirmRequestMsg
}

var (
	zhLabels = map[string]string{
		"placeholder": "输入消息... (Ctrl+D 发送, Esc 退出)",
		"status":      "模式: %s | 模型: %s | 消息: %d | Ctrl+D 发送 | Esc 退出",
		"you":         "[你]",
		"assistant":   "[助手]",
		"system":      "[系统]",
		"thinking":    "[思考中]",
		"confirm":     "执行工具 [Tool: %s]? (y/n)",
	}
	enLabels = map[string]string{
		"placeholder": "Type a message... (Ctrl+D to send, Esc to quit)",
		"status":      "Mode: %s | Model: %s | Messages: %d | Ctrl+D send | Esc quit",
		"you":         "[You]",
		"assistant":   "[Assistant]",
		"system":      "[System]",
		"thinking":    "[Thinking]",
		"confirm":     "Execute [Tool: %s]? (y/n)",
	}
)

func (m *Model) label(key string) string {
	if m.lang == "zh" {
		if v, ok := zhLabels[key]; ok {
			return v
		}
	}
	return enLabels[key]
}

// NewModel creates a new TUI model.
func NewModel() Model {
	ta := textarea.New()
	ta.Placeholder = enLabels["placeholder"]
	ta.SetHeight(3)
	ta.ShowLineNumbers = false
	ta.CharLimit = 0
	ta.Focus()

	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().Padding(0, 1)

	return Model{
		viewport:  vp,
		input:     ta,
		messages:  []string{},
		mode:      "craft",
		modes:     []string{"ask", "plan", "craft", "yolo", "sandbox"},
		model:     "deepseek-v4-pro",
		lang:      "en",
		streaming: false,
	}
}

// AppendResponse adds a streaming chunk to the current response.
func (m *Model) AppendResponse(chunk string) {
	m.stream.WriteString(chunk)
	m.updateViewport()
}

// AppendReasoning adds a reasoning chunk to the reasoning buffer.
func (m *Model) AppendReasoning(chunk string) {
	m.reason.WriteString(chunk)
	m.updateViewport()
}

// FinishResponse finalizes the current streaming response.
func (m *Model) FinishResponse() {
	if m.reason.Len() > 0 {
		label := StyleThinkingLabel.Render(m.label("thinking"))
		m.messages = append(m.messages, label+"\n"+StyleThinkingContent.Render(m.reason.String()))
		m.reason.Reset()
	}
	if m.stream.Len() > 0 {
		label := StyleAssistantLabel.Render(m.label("assistant"))
		m.messages = append(m.messages, label+"\n"+m.stream.String())
		m.stream.Reset()
	}
	m.streaming = false
	m.updateViewport()
}

// AddUserMessage adds a user message to the display.
func (m *Model) AddUserMessage(msg string) {
	label := StyleUserLabel.Render(m.label("you"))
	m.messages = append(m.messages, label+"\n"+msg)
	m.updateViewport()
}

// AddSystemMessage adds a system/error message.
func (m *Model) AddSystemMessage(msg string) {
	label := StyleSystemLabel.Render(m.label("system"))
	m.messages = append(m.messages, label+" "+msg)
	m.updateViewport()
}

// AddToolCallMessage adds a tool call display.
func (m *Model) AddToolCallMessage(name, args string) {
	display := args
	if len(display) > 200 {
		display = display[:200] + "..."
	}
	label := StyleToolLabel.Render(fmt.Sprintf("[Tool: %s]", name))
	m.messages = append(m.messages, label+" "+display)
	m.updateViewport()
}

// AddToolResultMessage adds a tool result display.
func (m *Model) AddToolResultMessage(name, result string) {
	display := result
	if len(display) > 500 {
		display = display[:500] + "..."
	}
	label := StyleResultLabel.Render(fmt.Sprintf("[Result: %s]", name))
	m.messages = append(m.messages, label+"\n"+display)
	m.updateViewport()
}

// AddErrorMessage adds an error display.
func (m *Model) AddErrorMessage(msg string) {
	label := StyleErrorLabel.Render(m.label("system"))
	m.messages = append(m.messages, label+" "+StyleErrorContent.Render(msg))
	m.updateViewport()
}

// SetMode updates the current mode display.
func (m *Model) SetMode(mode string) {
	m.mode = mode
}

// SetModel updates the current model display.
func (m *Model) SetModel(model string) {
	m.model = model
}

// SetLanguage sets the UI language.
func (m *Model) SetLanguage(lang string) {
	if lang == "zh" {
		m.lang = "zh"
	}
	m.input.Placeholder = m.label("placeholder")
}

// IsStreaming returns whether a response is currently being streamed.
func (m *Model) IsStreaming() bool {
	return m.streaming
}

// SetStreaming sets the streaming flag.
func (m *Model) SetStreaming(v bool) {
	m.streaming = v
}

func (m *Model) updateViewport() {
	var sb strings.Builder
	for _, msg := range m.messages {
		sb.WriteString(msg)
		sb.WriteString("\n\n")
	}
	// Show in-progress reasoning
	if m.reason.Len() > 0 {
		sb.WriteString(StyleThinkingLabel.Render(m.label("thinking")) + "\n")
		sb.WriteString(StyleThinkingContent.Render(m.reason.String()))
		sb.WriteString("\n\n")
	}
	// Show in-progress stream
	if m.stream.Len() > 0 {
		sb.WriteString(StyleAssistantLabel.Render(m.label("assistant")) + "\n")
		sb.WriteString(m.stream.String())
	}
	// Show confirmation prompt
	if m.confirmPending != nil {
		sb.WriteString(StyleConfirmLabel.Render(fmt.Sprintf(m.label("confirm"), m.confirmPending.Name)))
		sb.WriteString("\n")
	}
	m.viewport.SetContent(sb.String())
	m.viewport.GotoBottom()
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	return textarea.Blink
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewport.Width = msg.Width
		m.viewport.Height = msg.Height - 6
		m.input.SetWidth(msg.Width - 4)
		return m, nil

	case tea.KeyMsg:
		// Handle confirmation keys first.
		if m.confirmPending != nil {
			switch msg.String() {
			case "y", "Y":
				m.confirmPending.Respond <- true
				label := StyleToolLabel.Render(fmt.Sprintf("[Tool: %s]", m.confirmPending.Name))
				m.messages = append(m.messages, label+" "+StyleResultLabel.Render("✓ approved"))
				m.confirmPending = nil
				m.updateViewport()
				return m, nil
			case "n", "N":
				m.confirmPending.Respond <- false
				label := StyleToolLabel.Render(fmt.Sprintf("[Tool: %s]", m.confirmPending.Name))
				m.messages = append(m.messages, label+" "+StyleErrorLabel.Render("✗ rejected"))
				m.confirmPending = nil
				m.updateViewport()
				return m, nil
			default:
				return m, nil // ignore other keys during confirmation
			}
		}

		switch msg.String() {
		case "esc":
			return m, tea.Quit
		case "ctrl+c":
			// Cancel current streaming, don't exit.
			if m.streaming {
				m.streaming = false
				m.AddSystemMessage("Cancelled.")
			}
			return m, nil
		case "ctrl+l":
			// Clear screen.
			m.messages = nil
			m.stream.Reset()
			m.reason.Reset()
			m.updateViewport()
			return m, nil
		case "shift+tab":
			// Cycle mode: ask → plan → craft → yolo → ask
			m.cycleMode()
			return m, nil
		case "ctrl+d":
			text := strings.TrimSpace(m.input.Value())
			if text != "" && !m.streaming {
				// Intercept / commands.
				if strings.HasPrefix(text, "/") {
					if m.handleSlashCommand(text) {
						m.input.Reset()
						return m, nil
					}
				}
				if m.OnSend != nil {
					m.OnSend(text)
				}
				m.AddUserMessage(text)
				m.input.Reset()
				m.streaming = true
			}
			return m, nil
		}

	// Stream events from API goroutine (sent via p.Send)
	case StreamChunkMsg:
		m.stream.WriteString(msg.Content)
		m.updateViewport()
		return m, nil

	case StreamReasoningMsg:
		m.reason.WriteString(msg.Content)
		m.updateViewport()
		return m, nil

	case StreamDoneMsg:
		m.FinishResponse()
		return m, nil

	case StreamErrorMsg:
		m.AddSystemMessage(fmt.Sprintf("Error: %v", msg.Err))
		m.streaming = false
		return m, nil

	// Tool call events
	case ToolCallStartMsg:
		m.AddToolCallMessage(msg.Name, msg.Args)
		return m, nil

	case ToolCallResultMsg:
		m.AddToolResultMessage(msg.Name, msg.Result)
		return m, nil

	case ToolConfirmRequestMsg:
		m.confirmPending = &msg
		m.updateViewport()
		return m, nil

	// Mode switch
	case ModeSwitchMsg:
		m.SetMode(msg.Mode)
		m.AddSystemMessage(fmt.Sprintf("Switched to mode: %s", msg.Mode))
		return m, nil

	// Model switch
	case ModelSwitchMsg:
		m.SetModel(msg.Model)
		m.AddSystemMessage(fmt.Sprintf("Switched to model: %s", msg.Model))
		return m, nil
	}

	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// cycleMode switches to the next mode in the modes list.
func (m *Model) cycleMode() {
	for i, name := range m.modes {
		if name == m.mode {
			next := m.modes[(i+1)%len(m.modes)]
			if m.OnModeSwitch != nil {
				m.OnModeSwitch(next)
			}
			return
		}
	}
	// Fallback: switch to first mode.
	if len(m.modes) > 0 && m.OnModeSwitch != nil {
		m.OnModeSwitch(m.modes[0])
	}
}

// handleSlashCommand processes / commands. Returns true if handled.
func (m *Model) handleSlashCommand(text string) bool {
	parts := strings.SplitN(text, " ", 2)
	cmd := strings.ToLower(parts[0])
	arg := ""
	if len(parts) > 1 {
		arg = strings.TrimSpace(parts[1])
	}

	switch cmd {
	case "/mode":
		if arg != "" && m.OnModeSwitch != nil {
			m.OnModeSwitch(arg)
		}
		return true

	case "/model":
		if arg != "" && m.OnModelSwitch != nil {
			m.OnModelSwitch(arg)
		}
		return true

	case "/lang":
		if arg == "zh" || arg == "en" {
			if m.OnSettingChange != nil {
				m.OnSettingChange("ai_lang", arg)
			}
			m.AddSystemMessage(fmt.Sprintf("AI language set to: %s", arg))
		} else {
			m.AddSystemMessage("Usage: /lang <zh|en>")
		}
		return true

	case "/display":
		if arg == "zh" || arg == "en" {
			if m.OnSettingChange != nil {
				m.OnSettingChange("display_lang", arg)
			}
			m.SetLanguage(arg)
			m.AddSystemMessage(fmt.Sprintf("Display language set to: %s", arg))
		} else {
			m.AddSystemMessage("Usage: /display <zh|en>")
		}
		return true

	case "/format":
		if arg == "md" || arg == "markdown" || arg == "html" {
			format := arg
			if format == "md" {
				format = "markdown"
			}
			if m.OnSettingChange != nil {
				m.OnSettingChange("output_format", format)
			}
			m.AddSystemMessage(fmt.Sprintf("Output format set to: %s", format))
		} else {
			m.AddSystemMessage("Usage: /format <md|html>")
		}
		return true

	case "/theme":
		if arg == "auto" || arg == "light" || arg == "dark" {
			if m.OnSettingChange != nil {
				m.OnSettingChange("theme", arg)
			}
			m.AddSystemMessage(fmt.Sprintf("Theme set to: %s", arg))
		} else {
			m.AddSystemMessage("Usage: /theme <auto|light|dark>")
		}
		return true

	case "/sandbox":
		switch arg {
		case "commit":
			if m.OnSandboxCommit != nil {
				m.OnSandboxCommit()
			}
			m.AddSystemMessage("Sandbox changes committed.")
		case "discard":
			if m.OnSandboxDiscard != nil {
				m.OnSandboxDiscard()
			}
			m.AddSystemMessage("Sandbox changes discarded.")
		default:
			m.AddSystemMessage("Usage: /sandbox <commit|discard>")
		}
		return true

	case "/help":
		help := `Available commands:
  /mode <name>     Switch mode (ask|plan|craft|yolo|sandbox)
  /model <name>    Switch model
  /lang <zh|en>    Set AI reply language
  /display <zh|en> Set display language
  /format <md|html> Set output format
  /theme <auto|light|dark> Set theme
  /sandbox <commit|discard> Apply or discard sandbox changes
  /help            Show this help

Keyboard shortcuts:
  Shift+Tab        Cycle mode
  Ctrl+L           Clear screen
  Ctrl+C           Cancel current operation
  Ctrl+D           Send message
  Esc              Quit`
		m.AddSystemMessage(help)
		return true
	}

	return false
}

// View implements tea.Model.
func (m *Model) View() string {
	statusBar := fmt.Sprintf(m.label("status"), m.mode, m.model, len(m.messages))

	return lipgloss.JoinVertical(
		lipgloss.Left,
		m.viewport.View(),
		StyleStatusBar.Render(statusBar),
		m.input.View(),
	)
}
