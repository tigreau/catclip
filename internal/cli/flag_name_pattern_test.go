package cli

import (
	"strings"
	"testing"
)

// The error names the escaped form and how to use the flag; the escaped form
// parses as a plain pattern (v0.7.17, user 2026-11-27).
func TestFlagNamePatternErrorAndEscapedForm(t *testing.T) {
	msg := FlagNamePatternError("--snippet", "--headless").Error()
	for _, want := range []string{
		"Error: --snippet's pattern '--headless' is also a catclip flag.",
		`To search for that text:  --snippet '\-\-headless'`,
		"To use the flag, give a pattern first:  --snippet PATTERN --headless",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("missing %q in:\n%s", want, msg)
		}
	}
	if got := EscapeFlagNamePattern("-ni"); got != `\-ni` {
		t.Errorf("escape -ni = %q", got)
	}
	cfg, err := ParseArgs([]string{".", "--contains", EscapeFlagNamePattern("--headless")})
	if err != nil || len(cfg.Warnings) != 0 || cfg.Command.Scopes()[0].ContainsPattern() != `\-\-headless` {
		t.Errorf("escaped form: %v %v %q", err, cfg.Warnings, cfg.Command.Scopes()[0].ContainsPattern())
	}
}

func TestIsCatclipFlagName(t *testing.T) {
	for _, v := range []string{"--headless", "--help", "--paths", "-ni", "-p", "--unpack", "--then"} {
		if !IsCatclipFlagName(v) {
			t.Errorf("%q should count", v)
		}
	}
	for _, v := range []string{"--", "-", "-x", "--headless-mode", "TODO", `\-\-headless`, "--internal-tree-preview"} {
		if IsCatclipFlagName(v) {
			t.Errorf("%q should not count", v)
		}
	}
}
