package cli

import (
	"strings"
	"testing"
)

// A flag placed after an output form that ends the scope gets the fix named
// (by its long name): move it before, as the --snippet message does (v0.7.17,
// agent role-play).
func TestTerminalBoundaryErrorNamesTheMisplacedFlag(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{".", "--paths", "-ni"}, "Put --no-ignore before --paths, or start a new scope with --then."},
		{[]string{".", "--paths", "--only", "*.go"}, "Put --only before --paths, or start a new scope with --then."},
	} {
		_, err := ParseArgs(tt.args)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%v: want %q, got %v", tt.args, tt.want, err)
		}
	}
}
