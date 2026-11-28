package catclip

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/tigreau/catclip/internal/cli"
	"github.com/tigreau/catclip/internal/discovery"
	"github.com/tigreau/catclip/internal/picker"
	"github.com/tigreau/catclip/internal/platform"
)

// Similar flags for an unknown one (v0.7.17, user 2026-11-24). "Flag" is the
// general word: "option" is one --help section (the global flags), as in
// "catclip [target ...] [option ...] [filter ...]".
//
//	Error: Unknown flag '--cts'
//	  Similar flags:
//	    --contains REGEX       Keep files whose contents match
//	    --not-contains REGEX   Remove files whose contents match
//
// It runs only on the way out, when catclip stops because of an unknown
// option, so normal runs never start fzf or render help for it. It is loosely
// coupled on purpose: the parser only names the option (cli.UsageError
// .UnknownOption), and the options and their descriptions are read from the
// rendered `catclip --help` text, not from parser or help code. If the help
// layout changes, the worst case is fewer suggestions, never a broken run.
//
// Matching reuses fzf (picker.FilterByNth, as the fuzzy target search does):
// beginnings (--conta) and letters in order (--cts). Swapped letters
// (--contians) are something fzf cannot match, so a typo distance follows
// when fzf finds nothing or is missing. Short options (-xy) are matched
// against short names, long ones (--xyz) against long names.

// helpOptionSections are the --help tables that hold one option per row.
var helpOptionSections = []string{"Options:", "Tools:", "File inclusion", "Filters and modifiers:"}

type helpOption struct {
	short, long string // "-ni", "--no-ignore"; either may be empty
	usage, desc string // the row's two columns, as --help shows them
	section     string // its --help heading, e.g. "Tools:"
	sectionRank int    // the heading's position in --help
}

var helpRowPattern = regexp.MustCompile(`^  (-\S.*?)\s{2,}(\S.*)$`)
var optionNamePattern = regexp.MustCompile(`--?[A-Za-z][A-Za-z-]*`)

// helpOptions reads every documented option from the plain --help text.
func helpOptions() []helpOption {
	// The version and .hiss path only appear in prose, never in option rows.
	text := cli.ShortHelpText("", "~/.config/catclip/.hiss", platform.Palette{})
	var options []helpOption
	inSection := false
	heading, rank := "", 0
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if line != "" && !strings.HasPrefix(line, " ") {
			inSection = false
			for _, section := range helpOptionSections {
				if strings.HasPrefix(line, section) {
					inSection = true
					heading = strings.TrimSpace(line)
					rank++
				}
			}
			continue
		}
		m := helpRowPattern.FindStringSubmatch(line)
		if !inSection || m == nil {
			continue
		}
		option := helpOption{usage: strings.TrimSpace(m[1]), desc: strings.TrimSpace(m[2]), section: heading, sectionRank: rank}
		for _, name := range optionNamePattern.FindAllString(m[1], -1) {
			if strings.HasPrefix(name, "--") && option.long == "" {
				option.long = name
			} else if !strings.HasPrefix(name, "--") && option.short == "" {
				option.short = name
			}
		}
		if option.short != "" || option.long != "" {
			options = append(options, option)
		}
	}
	return options
}

// helpFlagTables returns the --help tables that hold one flag per row, with
// their headings, exactly as --help prints them (plain text), separated by
// blank lines. Empty if the help layout cannot be read.
func helpFlagTables() string {
	text := cli.ShortHelpText("", "~/.config/catclip/.hiss", platform.Palette{})
	var b strings.Builder
	inSection := false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if line != "" && !strings.HasPrefix(line, " ") {
			inSection = false
			for _, section := range helpOptionSections {
				if strings.HasPrefix(line, section) {
					inSection = true
					if b.Len() > 0 {
						b.WriteString("\n")
					}
					b.WriteString(line + "\n")
				}
			}
			continue
		}
		if inSection && helpRowPattern.MatchString(line) {
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}

// unknownOptionMessage adds similar options to an "Unknown flag" error, or
// returns the message unchanged. Suggestions from more than one --help
// section are grouped under its headings, in --help order. Every similar
// flag is listed, with no limit (user, 2026-11-27; until then at most five,
// then "… and N more").
func unknownOptionMessage(err error) string {
	var usage cli.UsageError
	if !errors.As(err, &usage) || usage.UnknownOption == "" {
		return err.Error()
	}
	similar, short := similarOptions(usage.UnknownOption, helpOptions(), fuzzyFilter)
	first, rest, _ := strings.Cut(usage.Message, "\n")
	if len(similar) == 0 {
		// Nothing is spelled like it (--grep, --function): a flag guessed by
		// meaning. List every flag with its --help description, so the
		// reader finds --contains or --snippet without opening the manual
		// (user, 2026-11-28, after an agent role-play without --help).
		tables := helpFlagTables()
		if tables == "" {
			return usage.Message
		}
		return first + ".\n  No flag is spelled like it. Here are all of them:\n\n" + tables +
			"\nExamples: catclip --help\nFull reference manual: catclip --help-all"
	}
	var b strings.Builder
	b.WriteString(first + "\n")
	if len(similar) == 1 {
		name := similar[0].long
		if short {
			// A short name alone does not say what it is: -nt (--no-tree).
			name = similar[0].short
			if similar[0].long != "" {
				name += " (" + similar[0].long + ")"
			}
		}
		fmt.Fprintf(&b, "  Did you mean %s?\n", name)
		b.WriteString(rest)
		return b.String()
	}
	label := "Similar flags:"
	if short {
		label = "Similar short flags:"
	}
	b.WriteString("  " + label + "\n")
	width := 0
	for _, o := range similar {
		width = max(width, len(o.usage))
	}
	// Stable sort by --help section keeps fzf's ranking inside each one.
	grouped := append([]helpOption(nil), similar...)
	sort.SliceStable(grouped, func(i, j int) bool { return grouped[i].sectionRank < grouped[j].sectionRank })
	sections := grouped[0].section != grouped[len(grouped)-1].section
	for i, o := range grouped {
		if sections && (i == 0 || o.section != grouped[i-1].section) {
			fmt.Fprintf(&b, "\n  %s\n", o.section)
		}
		fmt.Fprintf(&b, "    %-*s  %s\n", width, o.usage, o.desc)
	}
	if sections {
		b.WriteString("\n")
	}
	b.WriteString(rest)
	return b.String()
}

// fuzzyFilter ranks names with the bundled fzf; ok is false without it.
func fuzzyFilter(query string, names []string) (ranked []int, ok bool) {
	bin, found := discovery.FzfBinary()
	if !found {
		return nil, false
	}
	lines := make([]string, len(names))
	for i, name := range names {
		lines[i] = name + "\t" + strconv.Itoa(i)
	}
	keys, err := picker.FilterByNth(bin, query, lines, "1")
	if err != nil {
		return nil, false
	}
	for _, key := range keys {
		if i, err := strconv.Atoi(key); err == nil && i >= 0 && i < len(names) {
			ranked = append(ranked, i)
		}
	}
	return ranked, true
}

// similarOptions picks the documented options closest to typed: fzf's ranking
// first, the typo distance when fzf finds nothing. short reports whether
// short names were compared. Every match is returned.
func similarOptions(typed string, options []helpOption, filter func(string, []string) ([]int, bool)) (similar []helpOption, short bool) {
	short = !strings.HasPrefix(typed, "--")
	// Like fzf, single letters are searched too (--c, -a): fzf ranks what
	// contains them.
	query := strings.ToLower(strings.TrimLeft(typed, "-"))
	if query == "" || strings.HasPrefix(query, "internal-") {
		return nil, short
	}
	var group []helpOption
	var names []string
	for _, o := range options {
		name := o.long
		if short {
			name = o.short
		}
		if name == "" || strings.EqualFold(name, typed) {
			continue
		}
		group = append(group, o)
		names = append(names, strings.TrimLeft(name, "-"))
	}
	var matched []int
	if ranked, ok := filter(query, names); ok {
		matched = ranked
	}
	if len(matched) == 0 {
		matched = typoMatches(query, names, short)
	}
	for _, i := range matched {
		similar = append(similar, group[i])
	}
	return similar, short
}

// typoMatches finds names one or two typos away, for what fzf cannot match:
// swapped letters (contians) and wrong letters (-nx). Not for very short
// words, where every option of that length is "one letter off": noise, not
// a match. Short options are 1-3 letters, so their typos start at 2 letters
// (-nx: -nt, -ni); long ones at 4. Every equally close name is kept, in
// --help order.
func typoMatches(query string, names []string, short bool) []int {
	minTypo := 4
	if short {
		minTypo = 2
	}
	if len(query) < minTypo {
		return nil
	}
	limit := 1
	if len(query) >= 7 {
		limit = 2
	}
	bestDistance := limit + 1
	for _, name := range names {
		bestDistance = min(bestDistance, typoDistance(query, name))
	}
	if bestDistance > limit {
		return nil
	}
	var matched []int
	for i, name := range names {
		if typoDistance(query, name) == bestDistance {
			matched = append(matched, i)
		}
	}
	return matched
}

// typoDistance counts single-letter insertions, deletions, substitutions and
// swaps of neighbouring letters (optimal string alignment distance).
func typoDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev2 := make([]int, len(rb)+1)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				cur[j] = min(cur[j], prev2[j-2]+1)
			}
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(rb)]
}
