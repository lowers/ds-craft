package agent

import "testing"

func TestRouter(t *testing.T) {
	r := NewRouter("deepseek-v4-pro", "deepseek-v4-flash")

	// Short question should use Flash.
	if m := r.Route("what is Go?"); m != "deepseek-v4-flash" {
		t.Fatalf("expected flash for short question, got %q", m)
	}

	// Long message should use Pro.
	longMsg := "please refactor the user module to use the repository pattern with dependency injection and add unit tests"
	if m := r.Route(longMsg); m != "deepseek-v4-pro" {
		t.Fatalf("expected pro for long message, got %q", m)
	}

	// Short non-question should use Pro.
	if m := r.Route("fix the bug"); m != "deepseek-v4-pro" {
		t.Fatalf("expected pro for short non-question, got %q", m)
	}
}
