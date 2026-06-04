package prompt

import (
	"strings"
	"testing"

	"github.com/zhangli/ds-craft/internal/config"
)

func TestBuildSystemContent(t *testing.T) {
	b := NewBuilder()
	cfg := config.DefaultConfig()

	// Test with a real project root (the ds-craft directory).
	root := "../../"
	content := b.BuildSystemContent(cfg, root)

	if content == "" {
		t.Fatal("expected non-empty system content")
	}

	// Should contain role definition.
	if !strings.Contains(content, "DS-Craft") {
		t.Fatal("expected 'DS-Craft' in system content")
	}

	// Should contain project info.
	if !strings.Contains(content, "go") {
		t.Fatal("expected 'go' language detected")
	}

	// Should contain file tree.
	if !strings.Contains(content, "go.mod") {
		t.Fatal("expected 'go.mod' in file tree")
	}
}

func TestBuildSystemContentEmptyRoot(t *testing.T) {
	b := NewBuilder()
	cfg := config.DefaultConfig()

	content := b.BuildSystemContent(cfg, "")

	if content == "" {
		t.Fatal("expected non-empty system content")
	}
	// Should still work with empty root.
	if !strings.Contains(content, "DS-Craft") {
		t.Fatal("expected 'DS-Craft' in system content")
	}
}

func TestDetectLanguage(t *testing.T) {
	// Test with ds-craft project root.
	lang := DetectLanguage("../../")
	if lang != "go" {
		t.Fatalf("expected 'go', got %q", lang)
	}

	// Test with empty root.
	lang = DetectLanguage("")
	if lang != "unknown" {
		t.Fatalf("expected 'unknown', got %q", lang)
	}
}
