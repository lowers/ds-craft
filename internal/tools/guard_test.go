package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGuardForbiddenPaths(t *testing.T) {
	home, _ := os.UserHomeDir()
	// Use OS-specific project root
	projectRoot := filepath.Join(os.TempDir(), "test-project")
	guard := NewGuard(projectRoot)

	tests := []struct {
		path  string
		level GuardLevel
	}{
		{filepath.Join(home, ".ssh", "id_rsa"), LevelForbidden},
		{filepath.Join(home, ".aws", "credentials"), LevelForbidden},
		{filepath.Join(home, ".gnupg"), LevelForbidden},
	}

	if runtime.GOOS == "windows" {
		// Use actual system root for Windows tests
		systemRoot := os.Getenv("SystemRoot")
		if systemRoot == "" {
			systemRoot = `C:\Windows`
		}
		tests = append(tests, []struct {
			path  string
			level GuardLevel
		}{
			{filepath.Join(systemRoot, "System32", "cmd.exe"), LevelForbidden},
			{`C:\Program Files\test.exe`, LevelForbidden},
		}...)
	} else {
		tests = append(tests, []struct {
			path  string
			level GuardLevel
		}{
			{"/etc/passwd", LevelForbidden},
			{"/etc/hosts", LevelForbidden},
		}...)
	}

	for _, tt := range tests {
		level, reason := guard.Check(tt.path)
		if level != tt.level {
			t.Errorf("Check(%q) = %v, want %v (reason: %s)", tt.path, level, tt.level, reason)
		}
		if level == LevelForbidden && reason == "" {
			t.Errorf("Check(%q) should have a reason for forbidden paths", tt.path)
		}
	}
}

func TestGuardProtectedPaths(t *testing.T) {
	// Use OS-specific project root
	projectRoot := filepath.Join(os.TempDir(), "test-project")
	guard := NewGuard(projectRoot)

	tests := []struct {
		path  string
		level GuardLevel
	}{
		{filepath.Join(projectRoot, "internal", "tools", "guard.go"), LevelProtected},
		{filepath.Join(projectRoot, "cmd", "ds-craft", "main.go"), LevelProtected},
		{filepath.Join(projectRoot, "go.mod"), LevelProtected},
		{filepath.Join(projectRoot, "go.sum"), LevelProtected},
		{filepath.Join(projectRoot, "configs", "default.yaml"), LevelProtected},
	}

	for _, tt := range tests {
		level, reason := guard.Check(tt.path)
		if level != tt.level {
			t.Errorf("Check(%q) = %v, want %v (reason: %s)", tt.path, level, tt.level, reason)
		}
		if level == LevelProtected && reason == "" {
			t.Errorf("Check(%q) should have a reason for protected paths", tt.path)
		}
	}
}

func TestGuardNormalPaths(t *testing.T) {
	// Use OS-specific project root
	projectRoot := filepath.Join(os.TempDir(), "test-project")
	guard := NewGuard(projectRoot)

	tests := []string{
		filepath.Join(projectRoot, "main.go"),
		filepath.Join(projectRoot, "src", "app.js"),
		filepath.Join(projectRoot, "README.md"),
	}

	for _, path := range tests {
		level, _ := guard.Check(path)
		if level != LevelNormal {
			t.Errorf("Check(%q) = %v, want LevelNormal", path, level)
		}
	}
}

func TestGuardWarningPaths(t *testing.T) {
	// Use OS-specific project root
	projectRoot := filepath.Join(os.TempDir(), "test-project")
	guard := NewGuard(projectRoot)

	var tests []string
	if runtime.GOOS == "windows" {
		tests = []string{
			filepath.Join(os.TempDir(), "other", "test.go"),
			filepath.Join("C:\\", "Users", "other", "main.go"),
		}
	} else {
		tests = []string{
			"/tmp/test.go",
			"/home/user/other-project/main.go",
			"/opt/tools/bin/app",
		}
	}

	for _, path := range tests {
		level, _ := guard.Check(path)
		if level != LevelWarning {
			t.Errorf("Check(%q) = %v, want LevelWarning", path, level)
		}
	}
}
