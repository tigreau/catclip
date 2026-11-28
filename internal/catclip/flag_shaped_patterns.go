package catclip

import (
	"strings"

	"github.com/tigreau/catclip/internal/cli"
)

// flagShapedPatternError refuses a typed command whose --contains,
// --not-contains or --snippet pattern is exactly one of catclip's flag names
// (v0.7.17, user 2026-11-27; plan:
// docs/versions/v0.7.17/reports/RESOLVED_PLAN_flag_shaped_values.md).
//
// `catclip . --snippet --headless` with the pattern forgotten took
// `--headless` as the pattern, so the run was not headless and copied to the
// clipboard (agent role-play). rg and git grep refuse a bare flag-like pattern
// too, and take it after -e; catclip's content filters already work like -e,
// so the escaped form `'\-\-headless'` is the way to search for the text.
//
// It checks the typed command only, once, before any picker or other error
// (like the full-path step in main.go): not inside ParseArgs, which every
// picker session and fzf preview command also uses, and not for internal
// commands, so a preview for the typed query `--headless` keeps working.
// Pickers write the escaped form themselves (startupContentPatternArg).
func flagShapedPatternError(args []string) error {
	for _, arg := range args {
		if strings.HasPrefix(arg, "--internal-") {
			return nil
		}
	}
	for i := 0; i+1 < len(args); i++ {
		switch args[i] {
		case "--contains", "--not-contains", "--snippet":
			if cli.IsCatclipFlagName(args[i+1]) {
				return cli.FlagNamePatternError(args[i], args[i+1])
			}
			i++ // the value is a pattern, whatever it looks like
		}
	}
	return nil
}
