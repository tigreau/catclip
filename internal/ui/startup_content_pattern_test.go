package ui

import (
	"testing"

	"github.com/tigreau/catclip/internal/cli"
)

// A picker writes a flag-named query escaped, so the Resolved command
// replays; other queries stay as typed (v0.7.17).
func TestStartupContentPatternArg(t *testing.T) {
	for query, want := range map[string]string{
		"--headless": `\-\-headless`,
		"-ni":        `\-ni`,
		"TODO":       "TODO",
		"--":         "--",
		"-x":         "-x",
	} {
		if got := startupContentPatternArg(query); got != want {
			t.Errorf("%q -> %q, want %q", query, got, want)
		}
	}
	if _, err := cli.ParseArgs([]string{".", "--contains", startupContentPatternArg("--headless")}); err != nil {
		t.Errorf("the escaped form must parse: %v", err)
	}
}
