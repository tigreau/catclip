package cli

import (
	"strings"
	"testing"
)

// Every extra word is kept, and both readings are offered: the phrase and any
// of the words (v0.7.17, user 2026-11-27; the hint used to drop words after
// the second).
func TestRegexExtraValueHintKeepsEveryWord(t *testing.T) {
	_, err := ParseArgs([]string{".", "--contains", "TODO", "FIXME", "XXX"})
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{`got extra values "FIXME" "XXX".`, "To match the phrase:     --contains 'TODO FIXME XXX'", "To match any of them:    --contains 'TODO|FIXME|XXX'"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
	// Words stop at the next flag.
	_, err = ParseArgs([]string{".", "--snippet", "func", "Parse", "--paths"})
	if err == nil || !strings.Contains(err.Error(), "--snippet 'func|Parse'") || strings.Contains(err.Error(), "--paths'") {
		t.Errorf("--snippet: %v", err)
	}
	_, err = ParseArgs([]string{"README.md", "--lines", "1-20"})
	if err == nil || !strings.Contains(err.Error(), "Example: --lines 1 20") {
		t.Errorf("--lines: %v", err)
	}
}
