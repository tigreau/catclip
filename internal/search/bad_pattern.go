package search

import (
	"fmt"
	"strings"
)

// BadPatternError is an invalid --contains / --not-contains / --snippet
// pattern, named in plain words with the escape examples (v0.7.17, user
// 2026-11-24). ripgrep still decides what is valid. errors.Is(err,
// ErrRipgrepBadPattern) stays true, so pickers that swallow half-typed
// patterns are unchanged; exit code 2 marks it as a typing mistake.
type BadPatternError struct{ Pattern string }

func badPatternError(pattern string) error { return BadPatternError{Pattern: pattern} }

func (e BadPatternError) Error() string {
	return fmt.Sprintf("Error: '%s' is not a valid regular expression.\n%s", e.Pattern, strings.Join(RegexEscapeExamples(), "\n"))
}

func (e BadPatternError) Is(target error) bool { return target == ErrRipgrepBadPattern }

func (e BadPatternError) CatclipExitCode() int { return 2 }

// RegexEscapeExamples is how to find a special character as text, one real
// example per kind of symbol (user, 2026-11-28; each checked with catclip).
// Only opening brackets need a backslash: the closing ones then match
// themselves. Used by the bad-pattern error and the content warnings
// (discovery's regexTips), so catclip teaches it one way. Lines are indented
// for a message body and carry no colors.
func RegexEscapeExamples() []string {
	return []string{
		`  Put \ before a special character to find it as text:`,
		`    'print\('       for print(         (also [ and {)`,
		`    'config\.json'  for config.json    (. alone means any character)`,
		`    'i\+\+'         for i++            (also * and ?)`,
		`    'a \|\| b'      for a || b         (| alone means or)`,
		`    'C:\\Users'     for C:\Users       (\ itself)`,
	}
}
