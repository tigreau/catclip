package cli

import (
	"strings"
	"testing"

	"github.com/tigreau/catclip/internal/command"
)

// Read-only tool actions run under --headless without targets, like --help
// and --version; a bare run, and tools that prompt or write, stay refused
// (v0.7.17, user 2026-11-27).
func TestHeadlessToolActionsNeedNoTargets(t *testing.T) {
	for _, args := range [][]string{{"--all-ignore-rules", "--headless"}, {"--headless", "--check-update"}, {"--hiss", "--headless"}, {"--hiss-reset", "--headless"}, {"--hiss-reset", "--headless", "--yes"}} {
		if _, err := ParseArgs(args); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
	cfg, err := ParseArgs([]string{"--all-ignore-rules", "--headless"})
	if err == nil && cfg.Action != command.ActionListIgnoreRules {
		t.Errorf("action = %q", cfg.Action)
	}
	for _, args := range [][]string{{"--changed-diff", "--headless"}, {"--headless"}} {
		_, err := ParseArgs(args)
		if err == nil || !strings.Contains(err.Error(), "--headless requires explicit targets") {
			t.Errorf("%v: want the explicit-targets error, got %v", args, err)
		}
	}
}

// --theme returns before the rest of argv is read; --headless must still
// refuse it, in either order (the theme browser is a picker).
func TestHeadlessRefusesTheThemePicker(t *testing.T) {
	for _, args := range [][]string{{"--theme", "--headless"}, {"--headless", "--theme"}} {
		_, err := ParseArgs(args)
		if err == nil || !strings.Contains(err.Error(), "--theme opens the theme picker, which --headless doesn't allow.") {
			t.Errorf("%v: got %v", args, err)
		}
	}
	if cfg, err := ParseArgs([]string{"--theme"}); err != nil || cfg.Action != command.ActionTheme {
		t.Errorf("--theme alone: %v %q", err, cfg.Action)
	}
}
