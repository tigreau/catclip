package catclip

import (
	"strings"
	"testing"
)

// A typed content pattern that is a flag name is refused; escaped forms,
// other patterns and internal (fzf preview) commands are not (v0.7.17).
func TestFlagShapedPatternError(t *testing.T) {
	for _, args := range [][]string{
		{".", "--contains", "--headless", "--paths"},
		{".", "--not-contains", "-ni"},
		{".", "--recent", "5", "--snippet", "--headless"},
		{".", "--snippet", "--headless", "--lines", "abc"}, // before the later parse error
	} {
		err := flagShapedPatternError(args)
		if err == nil || !strings.Contains(err.Error(), "is also a catclip flag.") {
			t.Errorf("%v: want the error, got %v", args, err)
		}
	}
	for _, args := range [][]string{
		{".", "--contains", `\-\-headless`},
		{".", "--contains", "TODO", "--headless"},
		{".", "--contains", "--", "--paths"},
		{".", "--snippet", "--headless-mode"},
		{"--internal-content-match-list", "--contains", "--headless"},
	} {
		if err := flagShapedPatternError(args); err != nil {
			t.Errorf("%v: no error expected, got %v", args, err)
		}
	}
}
