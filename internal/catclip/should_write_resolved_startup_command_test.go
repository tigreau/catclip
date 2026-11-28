package catclip

import (
	"testing"

	"github.com/tigreau/catclip/internal/cli"
	"github.com/tigreau/catclip/internal/ui"
)

// TestShouldWriteResolvedStartupCommandHonorsPickerSelectedHeadless
// stays at root because shouldWriteResolvedStartupCommand is a root
// function (it wires ui.StartupPickerResult into the root quiet-flow
// decision). The classifier moved it into internal/ui by mistake; this
// is the corrected location.
func TestShouldWriteResolvedStartupCommandHonorsPickerSelectedHeadless(t *testing.T) {
	cfg, err := cli.ParseArgs([]string{".", "--headless"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if !cfg.Quiet {
		t.Fatal("test setup expected --headless to imply quiet")
	}

	if !shouldWriteResolvedStartupCommand(ui.StartupPickerResult{UsedFzf: true, ForceResolvedCommand: true}) {
		t.Fatal("expected picker-selected --headless to still print the resolved command")
	}
	// A picker was used: the Resolved command is printed even with -q
	// (v0.7.17, user 2026-11-27: "-q is quiet, resolved command is not quiet").
	if !shouldWriteResolvedStartupCommand(ui.StartupPickerResult{UsedFzf: true}) {
		t.Fatal("expected a picker choice to print the resolved command even when quiet")
	}
	if shouldWriteResolvedStartupCommand(ui.StartupPickerResult{ForceResolvedCommand: true}) {
		t.Fatal("expected no resolved command when fzf was not used")
	}
}
