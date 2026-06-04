package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/zhangli/ds-craft/internal/api"
)

const maxOutputSize = 10 * 1024 // 10KB

// dangerousCommands are simple substring matches (case-insensitive).
var dangerousCommands = []string{
	"rm -rf /",
	"rm -rf /*",
	"mkfs",
	":(){ :|:& };:", // fork bomb
}

// dangerousPatterns are regex-based matches for more precise detection.
var dangerousPatterns = []*regexp.Regexp{
	// Disk/system destructive
	regexp.MustCompile(`dd\s+if=`),
	regexp.MustCompile(`>\s*/dev/sd[a-z]`),

	// Git destructive operations
	regexp.MustCompile(`git\s+push\s+.*(-f|--force)`),
	regexp.MustCompile(`git\s+reset\s+--hard`),
	regexp.MustCompile(`git\s+clean\s+-fd`),

	// Privilege escalation
	regexp.MustCompile(`\bsudo\b`),
	regexp.MustCompile(`\bsu\s+-`),
	regexp.MustCompile(`\bchmod\s+777\b`),
	regexp.MustCompile(`\bchown\s+root\b`),

	// Remote code execution
	regexp.MustCompile(`curl\s.*\|\s*(sh|bash)`),
	regexp.MustCompile(`wget\s.*\|\s*(sh|bash)`),
	regexp.MustCompile(`curl\s.*\|\s*(sh|bash)`),

	// Environment variable exfiltration
	regexp.MustCompile(`echo\s+\$\w*(SECRET|KEY|TOKEN|PASSWORD|CREDENTIAL)`),
	regexp.MustCompile(`env\s*\|\s*grep\s.*(KEY|SECRET|TOKEN|PASSWORD)`),
	regexp.MustCompile(`printenv\s.*\|\s*grep\s.*(KEY|SECRET|TOKEN|PASSWORD)`),

	// Reverse shell / bind shell
	regexp.MustCompile(`/dev/tcp/`),
	regexp.MustCompile(`nc\s+-[el]`),
	regexp.MustCompile(`ncat\s`),
	regexp.MustCompile(`socat\s`),
}

// ShellExecTool executes shell commands.
type ShellExecTool struct{}

func (t *ShellExecTool) Name() string { return "shell_exec" }
func (t *ShellExecTool) ReadOnly() bool { return false }

func (t *ShellExecTool) Definition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        "shell_exec",
			Description: "Execute a shell command and return its output.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "Shell command to execute",
					},
					"timeout_sec": map[string]any{
						"type":        "integer",
						"description": "Timeout in seconds (default: 30)",
					},
				},
				"required": []string{"command"},
			},
		},
	}
}

func (t *ShellExecTool) Execute(args map[string]any) (string, error) {
	command, _ := args["command"].(string)
	if command == "" {
		return "", fmt.Errorf("shell_exec: command is required")
	}

	if blocked, reason := isDangerous(command); blocked {
		return "", fmt.Errorf("shell_exec: blocked — %s", reason)
	}

	timeout := 30 * time.Second
	if v, ok := args["timeout_sec"]; ok {
		if secs := toInt(v); secs > 0 {
			timeout = time.Duration(secs) * time.Second
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	var sb strings.Builder
	if stdout.Len() > 0 {
		sb.WriteString(truncateOutput(stdout.String()))
	}
	if stderr.Len() > 0 {
		if sb.Len() > 0 {
			sb.WriteString("\n--- stderr ---\n")
		}
		sb.WriteString(truncateOutput(stderr.String()))
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return sb.String(), fmt.Errorf("shell_exec: exit code %d", exitErr.ExitCode())
		}
		return sb.String(), fmt.Errorf("shell_exec: %w", err)
	}

	if sb.Len() == 0 {
		return "(no output)", nil
	}
	return sb.String(), nil
}

// isDangerous checks if a command matches any dangerous pattern.
func isDangerous(cmd string) (bool, string) {
	trimmed := strings.TrimSpace(cmd)
	lower := strings.ToLower(trimmed)

	// 1. Substring matches
	for _, pattern := range dangerousCommands {
		if strings.Contains(lower, strings.ToLower(pattern)) {
			return true, fmt.Sprintf("dangerous command pattern: %q", pattern)
		}
	}

	// 2. Regex matches (more precise)
	for _, re := range dangerousPatterns {
		if re.MatchString(lower) {
			return true, fmt.Sprintf("dangerous command pattern: %s", re.String())
		}
	}

	return false, ""
}

// truncateOutput cuts output to maxOutputSize, keeping the tail.
func truncateOutput(s string) string {
	if len(s) <= maxOutputSize {
		return s
	}
	half := maxOutputSize / 2
	return s[:half] + "\n... [truncated] ...\n" + s[len(s)-half:]
}
