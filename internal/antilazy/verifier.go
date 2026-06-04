package antilazy

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"
)

// VerifyResult holds the outcome of a verification attempt.
type VerifyResult struct {
	Success bool
	Output  string
	Error   string
}

// Verifier checks if generated code actually compiles and passes tests.
type Verifier struct {
	projectRoot string
	timeout     time.Duration
}

// NewVerifier creates a verifier for the given project.
func NewVerifier(projectRoot string) *Verifier {
	return &Verifier{
		projectRoot: projectRoot,
		timeout:     60 * time.Second,
	}
}

// VerifyBuild attempts to compile the project.
func (v *Verifier) VerifyBuild(lang string) VerifyResult {
	switch lang {
	case "go":
		return v.runCommand("go", "build", "./...")
	case "python":
		// Python: try syntax check with py_compile
		return v.runCommand("python3", "-m", "py_compile", ".")
	default:
		return VerifyResult{Success: true, Output: "skipped (unsupported language)"}
	}
}

// VerifyTests runs the project's test suite.
func (v *Verifier) VerifyTests(lang string) VerifyResult {
	switch lang {
	case "go":
		return v.runCommand("go", "test", "-short", "-count=1", "./...")
	case "python":
		return v.runCommand("python3", "-m", "pytest", "--tb=short", "-q")
	default:
		return VerifyResult{Success: true, Output: "skipped (unsupported language)"}
	}
}

// VerifyFile checks if a specific file compiles (language-dependent).
func (v *Verifier) VerifyFile(path string) VerifyResult {
	ext := filepath.Ext(path)
	switch ext {
	case ".go":
		// For Go, we need to build the whole package
		dir := filepath.Dir(path)
		return v.runCommand("go", "build", dir)
	case ".py":
		return v.runCommand("python3", "-m", "py_compile", path)
	default:
		return VerifyResult{Success: true, Output: "skipped (unsupported file type)"}
	}
}

func (v *Verifier) runCommand(name string, args ...string) VerifyResult {
	ctx, cancel := context.WithTimeout(context.Background(), v.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = v.projectRoot

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := VerifyResult{
		Output: stdout.String(),
		Error:  stderr.String(),
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.Output += fmt.Sprintf("\nexit code: %d", exitErr.ExitCode())
		} else {
			result.Output += fmt.Sprintf("\nerror: %v", err)
		}
		result.Success = false
	} else {
		result.Success = true
	}

	return result
}
