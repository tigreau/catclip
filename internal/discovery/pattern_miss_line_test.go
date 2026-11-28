package discovery

import (
	"strings"
	"testing"

	"github.com/tigreau/catclip/internal/platform"
)

// A target pattern that matched nothing says what it looked for, in plain
// words (user, 2026-11-29): ends in / starts with / contains, or "matches"
// plus how the pattern symbols work for other shapes.
func TestPatternMissLineDescribesThePattern(t *testing.T) {
	for _, tt := range []struct {
		pattern, want string
		shaped        bool
	}{
		{"*.zzz", "No file name in any folder ends in '.zzz'.", true},
		{"test*", "No file name in any folder starts with 'test'.", true},
		{"*zzcart*", "No file name in any folder contains 'zzcart'.", true},
		{"***zzcart***", "No file name in any folder contains 'zzcart'.", true},
		{"[page]", "No file name in any folder matches '[page]'.", false},
		{"a?c*.ts", "No file name in any folder matches 'a?c*.ts'.", false},
		{"*layout/Footer*", "No file path contains 'layout/Footer'.", true},
	} {
		got, shaped := patternMissLine(tt.pattern)
		if got != tt.want || shaped != tt.shaped {
			t.Errorf("patternMissLine(%q) = %q, %v; want %q, %v", tt.pattern, got, shaped, tt.want, tt.shaped)
		}
	}
}

func TestTargetPatternMessagesUsePlainWords(t *testing.T) {
	plain := platform.Palette{}
	messages := map[string]string{
		"[page]":          globWithoutLiteralPrefixWarning("[page]", false, 0, plain),
		"[page] headless": globWithoutLiteralPrefixWarning("[page]", true, 0, plain),
		"app/*/":          visibleGlobZeroMatchWarning("app/*/", "app", "*/", 0, true, plain),
		"app/product/*":   visibleGlobZeroMatchWarning("app/product/*", "app/product", "*", 0, false, plain),
		"out/*":           ignoredGlobZeroMatchWarning("out/*", "out", "*", ".hiss", 0, false, plain),
		"out/*.zzz":       ignoredGlobZeroMatchWarning("out/*.zzz", "out", "*.zzz", ".hiss", 0, false, plain),
		"**":              unsupportedTargetDoublestarMessage("**"),
	}
	wants := map[string][]string{
		"[page]":          {"No file name in any folder matches '[page]'.\n  In a pattern, * stands for any text", "A pattern picks files, not folders.\n\n  To see every file as a tree", "catclip . -ot"},
		"[page] headless": {"To list every file:\n    catclip . --paths"},
		"app/*/":          {"A pattern picks files, and a file path never ends in '/'.\n\n  To copy everything in 'app':\n    catclip app"},
		"app/product/*":   {"only looks at files directly in 'app/product', and there are none.\n  In a target, * doesn't reach into subfolders.\n\n  To copy everything in 'app/product'"},
		"out/*":           {"Warning: 'out' is ignored by .hiss", "only looks at files directly in 'out'.\n", "To include it anyway, name the folder:\n    catclip out"},
		"out/*.zzz":       {"To include it anyway, name the folder and filter it:\n    catclip out --only"},
		"**":              {"Error: A target can't contain '**' (got '**').", "To copy every file:\n    catclip ."},
	}
	for name, message := range messages {
		for _, want := range wants[name] {
			if !strings.Contains(message, want) {
				t.Errorf("%s: missing %q in:\n%s", name, want, message)
			}
		}
		for _, old := range []string{"Target globs", "cwd-relative", "fuzzy", "does not cross folders", "Positional target patterns", "and there are none.\n  In a target"} {
			if old == "and there are none.\n  In a target" && name != "out/*" {
				continue
			}
			if strings.Contains(message, old) {
				t.Errorf("%s: old wording %q in:\n%s", name, old, message)
			}
		}
	}
}
