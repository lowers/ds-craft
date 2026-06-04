package mode

import (
	"testing"

	"github.com/zhangli/ds-craft/internal/tools"
)

func TestModeRegistry(t *testing.T) {
	r := NewRegistry()
	r.Register(NewAskMode("flash"))
	r.Register(NewPlanMode("pro", tools.NewRegistry()))
	r.Register(NewCraftMode("pro", tools.NewRegistry(), &tools.AutoConfirmer{}))
	r.Register(NewYOLOMode("pro", tools.NewRegistry()))

	names := r.Names()
	if len(names) != 4 {
		t.Fatalf("expected 4 modes, got %d", len(names))
	}

	for _, name := range []string{"ask", "plan", "craft", "yolo"} {
		m, ok := r.Get(name)
		if !ok {
			t.Fatalf("mode %q not found", name)
		}
		if m.Name() != name {
			t.Fatalf("expected name %q, got %q", name, m.Name())
		}
	}

	// Unknown mode.
	_, ok := r.Get("unknown")
	if ok {
		t.Fatal("should not find unknown mode")
	}
}
