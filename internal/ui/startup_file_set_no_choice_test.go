package ui

import (
	"strings"
	"testing"

	"github.com/tigreau/catclip/internal/discovery"
)

// A typed --only/--exclude word opens the picker only when there is a choice
// (user, 2026-11-24; RULES.md rule 26's principle): 0 fuzzy matches keep the
// word as typed for the normal run to explain, 1 match is used directly.
// Uses the real bundled fzf in filter mode, so it needs no terminal.
func TestTypedFileSetWordOpensNoPickerWithoutAChoice(t *testing.T) {
	if _, ok := discovery.FzfBinary(); !ok {
		t.Skip("bundled fzf not available")
	}
	project := setupTestProject(t, map[string]string{
		"cart.py":    "x\n",
		"catalog.py": "x\n",
		"notes.md":   "x\n",
	})
	_ = parseInProject(t, project, []string{"."})

	for _, tt := range []struct {
		flag, query, want string
		usedFzf           bool
	}{
		// usedFzf must stay false when no picker opened: it makes the step one
		// Esc returns to and ends the session with the output screen, so a
		// step that chose nothing would loop forever (user, 2026-11-27).
		{"--only", "zzzq", ".\n--only\nzzzq", false},   // 0 matches: as typed
		{"--only", "crt", ".\n--only\ncart.py", false}, // 1 match: used directly
		// Not "nts": it also matches the test's config/catclip/.hiss, and 2
		// matches open the real picker, which would wait for input.
		{"--exclude", "nte", ".\n--exclude\nnotes.md", false},
	} {
		prompt := strings.TrimPrefix(tt.flag, "--") + "> "
		args, usedFzf, err := resolveStartupScopeFileSetArgsWithQuery([]string{"."}, tt.flag, prompt, tt.query)
		if err != nil {
			t.Fatalf("%s %s: %v", tt.flag, tt.query, err)
		}
		if got := strings.Join(args, "\n"); got != tt.want || usedFzf != tt.usedFzf {
			t.Errorf("%s %s: got %q (usedFzf %v), want %q (usedFzf %v)", tt.flag, tt.query, got, usedFzf, tt.want, tt.usedFzf)
		}
	}
}
