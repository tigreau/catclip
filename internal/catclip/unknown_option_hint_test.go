package catclip

import (
	"strings"
	"testing"

	"github.com/tigreau/catclip/internal/cli"
)

// The documented options come from the --help tables. If the help layout
// changes so that they cannot be read any more, this fails instead of the
// suggestions silently disappearing.
func TestHelpOptionsReadsTheHelpTables(t *testing.T) {
	byLong := map[string]helpOption{}
	byShort := map[string]helpOption{}
	for _, o := range helpOptions() {
		if o.long != "" {
			byLong[o.long] = o
		}
		if o.short != "" {
			byShort[o.short] = o
		}
	}
	for _, long := range []string{"--contains", "--not-contains", "--only", "--headless", "--print", "--only-tree", "--no-ignore", "--with-binaries", "--unpack", "--then"} {
		if o, ok := byLong[long]; !ok || o.desc == "" {
			t.Errorf("%s missing from the help tables (or has no description)", long)
		}
	}
	if o := byShort["-ni"]; o.long != "--no-ignore" {
		t.Errorf("-ni = %+v", o)
	}
	for name := range byLong {
		if strings.HasPrefix(name, "--internal-") {
			t.Errorf("internal option %s must never be suggested", name)
		}
	}
}

// Without fzf, only the typo distance is used; with it, fzf's order wins.
func TestSimilarOptionsMatchesBeginningsAbbreviationsAndTypos(t *testing.T) {
	options := helpOptions()
	noFzf := func(string, []string) ([]int, bool) { return nil, false }
	names := func(list []helpOption, short bool) []string {
		var out []string
		for _, o := range list {
			if short {
				out = append(out, o.short)
			} else {
				out = append(out, o.long)
			}
		}
		return out
	}
	for typed, want := range map[string]string{
		"--contians":      "--contains",
		"--hedless":       "--headless",
		"--wat":           "",
		"-o":              "",
		"--internal-tree": "",
	} {
		got, short := similarOptions(typed, options, noFzf)
		if strings.Join(names(got, short), ",") != want {
			t.Errorf("%s: got %v, want %q", typed, names(got, short), want)
		}
	}
	got, short := similarOptions("-nx", options, noFzf)
	if !short || !strings.Contains(strings.Join(names(got, true), ","), "-ni") || !strings.Contains(strings.Join(names(got, true), ","), "-nt") {
		t.Errorf("-nx: every equally close short option: %v", names(got, true))
	}
	if got, _ := similarOptions("--cts", options, fuzzyFilter); len(got) < 2 || got[0].long != "--contains" {
		t.Errorf("--cts with fzf: %v", names(got, false))
	}
	// Single letters are searched like fzf does; every match is listed.
	if got, _ := similarOptions("--c", options, fuzzyFilter); len(got) == 0 || !strings.Contains(strings.Join(names(got, false), ","), "--contains") {
		t.Errorf("--c with fzf: %v", names(got, false))
	}
	if got, short := similarOptions("-o", options, fuzzyFilter); !short || len(got) != 1 || got[0].short != "-ot" {
		t.Errorf("-o with fzf: %v", names(got, true))
	}
}

// A flag nothing is spelled like (guessed by meaning, such as --grep) lists
// every flag as --help shows it, then points to --help and --help-all (user,
// 2026-11-28). A similar flag gets only the matches.
func TestUnknownOptionWithNoSimilarFlagListsEveryFlag(t *testing.T) {
	got := unknownOptionMessage(cli.UnknownOptionError("--wat"))
	for _, want := range []string{
		"Error: Unknown flag '--wat'.\n  No flag is spelled like it. Here are all of them:\n\nOptions:\n",
		"\nTools:\n", "\nFile inclusion", "\nFilters and modifiers:\n",
		"--contains REGEX", "--snippet REGEX [N]", "-ni, --no-ignore",
		"\nExamples: catclip --help\nFull reference manual: catclip --help-all",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"Quick Start", "Run 'catclip --help' for every flag.", "Similar flags"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("unexpected %q in:\n%s", unwanted, got)
		}
	}
	if got := unknownOptionMessage(cli.UnknownOptionError("--contians")); strings.Contains(got, "Here are all of them") {
		t.Errorf("a similar flag must get only the match:\n%s", got)
	}
}

// The parser's message stays plain; only the exit path adds suggestions.
func TestUnknownOptionMessageKeepsTheParserMessage(t *testing.T) {
	got := unknownOptionMessage(cli.UnknownOptionError("--cts"))
	for _, want := range []string{"Error: Unknown flag '--cts'\n", "  Similar flags:\n", "--contains REGEX", "Keep files whose contents match", "  Run 'catclip --help' for every flag."} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if got := unknownOptionMessage(cli.UnknownOptionError("-nt2")); !strings.Contains(got, "(--no-tree)") && !strings.Contains(got, "Similar short flags:") {
		t.Errorf("a short suggestion names its long form:\n%s", got)
	}
}
