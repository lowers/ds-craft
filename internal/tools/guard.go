package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// GuardLevel represents the protection level of a path.
type GuardLevel int

const (
	// LevelNormal — inside project, no restrictions.
	LevelNormal GuardLevel = iota
	// LevelWarning — outside project, show warning but allow.
	LevelWarning
	// LevelProtected — DS-Craft source/binary, requires confirmation.
	LevelProtected
	// LevelForbidden — sensitive system paths, always blocked.
	LevelForbidden
)

func (l GuardLevel) String() string {
	switch l {
	case LevelNormal:
		return "normal"
	case LevelWarning:
		return "warning"
	case LevelProtected:
		return "protected"
	case LevelForbidden:
		return "forbidden"
	default:
		return "unknown"
	}
}

// Guard checks file paths against protection rules.
type Guard struct {
	projectRoot    string
	selfExecutable string
	forbiddenPaths []string
	protectedPaths []string
}

// NewGuard creates a Guard with default protection rules.
func NewGuard(projectRoot string) *Guard {
	selfExec, _ := os.Executable()
	if selfExec != "" {
		selfExec, _ = filepath.Abs(selfExec)
	}

	g := &Guard{
		projectRoot:    projectRoot,
		selfExecutable: selfExec,
		forbiddenPaths: defaultForbiddenPaths(),
		protectedPaths: defaultProtectedPaths(projectRoot, selfExec),
	}
	return g
}

// Check evaluates a path and returns its protection level plus a reason.
func (g *Guard) Check(path string) (GuardLevel, string) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return LevelWarning, "cannot resolve path: " + path
	}

	// Normalize for comparison
	abs = filepath.Clean(abs)

	// 1. Check forbidden paths
	for _, fp := range g.forbiddenPaths {
		if isUnderPath(abs, fp) {
			return LevelForbidden, "access to sensitive path is blocked: " + fp
		}
	}

	// 2. Check protected paths (DS-Craft source + binary)
	for _, pp := range g.protectedPaths {
		if isUnderPath(abs, pp) {
			return LevelProtected, "this path is part of DS-Craft itself — modification requires confirmation"
		}
	}

	// 3. Check if inside project
	if isUnderPath(abs, g.projectRoot) {
		return LevelNormal, ""
	}

	// 4. Outside project = warning
	return LevelWarning, "path is outside the project directory"
}

// defaultForbiddenPaths returns OS-specific sensitive paths that must never be touched.
func defaultForbiddenPaths() []string {
	home, _ := os.UserHomeDir()
	var paths []string

	if home != "" {
		paths = append(paths,
			filepath.Join(home, ".ssh"),
			filepath.Join(home, ".aws"),
			filepath.Join(home, ".gnupg"),
			filepath.Join(home, ".gpg"),
		)
	}

	if runtime.GOOS == "windows" {
		// Windows system directories
		systemRoot := os.Getenv("SystemRoot")
		if systemRoot == "" {
			systemRoot = `C:\Windows`
		}
		paths = append(paths, systemRoot)
		paths = append(paths, `C:\Program Files`)
		paths = append(paths, `C:\Program Files (x86)`)
	} else {
		paths = append(paths,
			"/etc",
			"/boot",
			"/sys",
			"/proc",
			"/dev",
		)
	}

	return paths
}

// defaultProtectedPaths returns paths that belong to DS-Craft itself.
func defaultProtectedPaths(projectRoot, selfExec string) []string {
	var paths []string

	// DS-Craft source code directories
	if projectRoot != "" {
		paths = append(paths,
			filepath.Join(projectRoot, "internal"),
			filepath.Join(projectRoot, "cmd"),
			filepath.Join(projectRoot, "configs"),
		)
		// go.mod, go.sum at project root
		paths = append(paths,
			filepath.Join(projectRoot, "go.mod"),
			filepath.Join(projectRoot, "go.sum"),
		)
	}

	// The ds-craft binary itself
	if selfExec != "" {
		paths = append(paths, selfExec)
	}

	return paths
}

// isUnderPath checks if child is equal to or under parent.
func isUnderPath(child, parent string) bool {
	if child == parent {
		return true
	}
	// Ensure parent ends with separator for prefix match
	prefix := parent
	if !strings.HasSuffix(prefix, string(filepath.Separator)) {
		prefix += string(filepath.Separator)
	}
	return strings.HasPrefix(child, prefix)
}
