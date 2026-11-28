package discovery

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tigreau/catclip/internal/command"
	"github.com/tigreau/catclip/internal/platform"
	"github.com/tigreau/catclip/internal/search"
)

// globZeroMatchWarning classifies why a glob-shaped target produced zero
// matches and emits guidance in catclip's actual matcher grammar. Positional
// globs use path.Match over files, so a glob ending in `/` can never match.
// Positional `**` is rejected before this formatter runs. Recursive recovery
// uses an exact directory target, optionally followed by a cwd-relative
// --only filter.
func globZeroMatchWarning(r *Resolver, pattern string, scopeIndex int, colors platform.Palette) string {
	return globZeroMatchFormatter(r, pattern, colors)(scopeIndex)
}

func globZeroMatchFormatter(r *Resolver, pattern string, colors platform.Palette) func(int) string {
	// The target-local classification already proved that matching binaries
	// were excluded. Do not probe prefixes or ignore membership to explain it.
	if !r.WithBinaries && r.lastClassificationExcludedBinary {
		return func(scopeIndex int) string {
			return fmt.Sprintf("%sWarning:%s Only binary files match %s%s.\n\n%s",
				colors.Warn, colors.Reset, SingleQuoted(pattern), diagnosticScopeSuffix(scopeIndex),
				binaryTargetInclusionHint(pattern, r.NoIgnore, colors))
		}
	}
	prefix := longestLiteralPathPrefix(pattern)
	if prefix == "" || prefix == "." {
		return func(scopeIndex int) string {
			return globWithoutLiteralPrefixWarning(pattern, r.Cfg.Headless, scopeIndex, colors)
		}
	}
	suffix := strings.TrimPrefix(pattern, prefix+"/")
	if suffix == pattern {
		// prefix did not consume any portion of pattern; treat as missing
		return func(scopeIndex int) string { return targetNotFoundWarning(pattern, scopeIndex, colors, r.notFoundContext()) }
	}
	isDir, err := r.targetPathIsDirectory(prefix)
	if err != nil || !isDir {
		return func(scopeIndex int) string {
			return unresolvedGlobPrefixWarning(pattern, prefix, r.nearestExistingFolder(prefix), r.Cfg.Headless, scopeIndex, colors)
		}
	}

	directoryShaped := strings.HasSuffix(strings.ReplaceAll(pattern, "\\", "/"), "/")
	block, _ := r.dirBlockedBy(prefix)
	if block != nil && block.Source != "" {
		return func(scopeIndex int) string {
			return ignoredGlobZeroMatchWarning(pattern, prefix, suffix, block.Source, scopeIndex, directoryShaped, colors)
		}
	}
	return func(scopeIndex int) string {
		return visibleGlobZeroMatchWarning(pattern, prefix, suffix, scopeIndex, directoryShaped, colors)
	}
}

// binaryTargetInclusionHint only formats the target and known scope policy.
// It must never discover files or classify content for a suggested command.
func binaryTargetInclusionHint(target string, noIgnore bool, colors platform.Palette) string {
	args := ShellQuoteArg(target)
	if noIgnore {
		args += " --no-ignore"
	}
	// Same shape as the other empty-target messages (v0.7.17): headline,
	// blank line, "To include them:" with the command.
	// Short and long form one above the other, like -ot / --only-tree.
	return fmt.Sprintf("  %sTo include them (both do the same):%s\n    %scatclip %s -wb%s\n    %scatclip %s --with-binaries%s\n\n  %sOr name a binary file by its complete path.%s",
		colors.Dim, colors.Reset, colors.OK, args, colors.Reset, colors.OK, args, colors.Reset, colors.Dim, colors.Reset)
}

// The target-pattern messages below are in plain words (user, 2026-11-29).
// They were written for the code ("Target globs match complete filenames and
// cwd-relative file paths; they do not fall back to fuzzy navigation", "target
// '*' does not cross folders"); each case now says what the pattern looked
// for, why nothing matched, and a blank line before what to run.

const (
	patternPicksFiles = "A pattern picks files, not folders."
	patternSymbols    = "In a pattern, * stands for any text, ? for one character and [abc] for one of the letters inside."
	targetStarStays   = "In a target, * doesn't reach into subfolders."
)

// patternMissLine says what a pattern without a folder part looked for:
// "ends in", "starts with", "contains", or "matches" for other shapes (then
// the symbols line explains them). A pattern with a / is compared with the
// path, so it says "file path".
func patternMissLine(pattern string) (line string, shaped bool) {
	p := collapseRepeatedStars(strings.ReplaceAll(pattern, "\\", "/"))
	what := "file name in any folder"
	if strings.Contains(p, "/") {
		what = "file path"
	}
	inner := strings.Trim(p, "*")
	plain := inner != "" && !strings.ContainsAny(inner, "*?[]")
	switch {
	case plain && strings.HasPrefix(p, "*") && strings.HasSuffix(p, "*"):
		return fmt.Sprintf("No %s contains %s.", what, SingleQuoted(inner)), true
	case plain && strings.HasPrefix(p, "*"):
		return fmt.Sprintf("No %s ends in %s.", what, SingleQuoted(inner)), true
	case plain && strings.HasSuffix(p, "*"):
		return fmt.Sprintf("No %s starts with %s.", what, SingleQuoted(inner)), true
	}
	return fmt.Sprintf("No %s matches %s.", what, SingleQuoted(pattern)), false
}

func globWithoutLiteralPrefixWarning(pattern string, headless bool, scopeIndex int, colors platform.Palette) string {
	line, shaped := patternMissLine(pattern)
	explain := "  " + colors.Dim + line + "\n"
	if !shaped {
		explain += "  " + patternSymbols + "\n"
	}
	explain += "  " + patternPicksFiles + colors.Reset
	next := everyFileHint(".", headless, colors)
	if core, ok := outerStarFuzzyCore(pattern); ok {
		next = fmt.Sprintf("  %sTo search file and folder names loosely:%s\n    %scatclip %s%s",
			colors.Dim, colors.Reset, colors.OK, ShellQuoteArg(core), colors.Reset)
	}
	return fmt.Sprintf("%sWarning:%s No files matched %s%s.\n\n%s\n\n%s",
		colors.Warn, colors.Reset, SingleQuoted(pattern), diagnosticScopeSuffix(scopeIndex),
		explain, next)
}

// folderPatternExplanation explains a pattern inside an existing folder that
// matched nothing: ending in /, only stars, or a name pattern.
// ignored: the folder is ignored, so catclip can't say what is in it.
func folderPatternExplanation(pattern, prefix, suffix string, directoryShaped, ignored bool, colors platform.Palette) string {
	switch {
	case directoryShaped:
		return fmt.Sprintf("  %sA pattern picks files, and a file path never ends in '/'.%s", colors.Dim, colors.Reset)
	case globSuffixIsOnlyStars(suffix) && !ignored:
		return fmt.Sprintf("  %s%s only looks at files directly in %s, and there are none.\n  %s%s",
			colors.Dim, SingleQuoted(pattern), SingleQuoted(prefix), targetStarStays, colors.Reset)
	}
	return fmt.Sprintf("  %s%s only looks at files directly in %s.\n  %s%s",
		colors.Dim, SingleQuoted(pattern), SingleQuoted(prefix), targetStarStays, colors.Reset)
}

// unresolvedGlobPrefixWarning: a target pattern whose folder part does not
// exist (`app/products/[id]/page.tsx`). It says so in plain words and shows
// every file in the nearest existing folder: a tree in a terminal, a path
// list under --headless (user, 2026-11-29). Was "No cwd-relative directory
// ...; target globs do not fuzzy-match directory segments" with
// `catclip app/products` and `--depth 1`: two role-play agents in a row read
// "doesn't exist" next to `catclip app/products` (a loose search that finds
// app/product) as a contradiction, and the file list alone led them to the
// right file.
func unresolvedGlobPrefixWarning(pattern, prefix, nearest string, headless bool, scopeIndex int, colors platform.Palette) string {
	return fmt.Sprintf("%sWarning:%s No files matched %s%s.\n\n  %sThe folder %s doesn't exist.%s\n\n%s",
		colors.Warn, colors.Reset, SingleQuoted(pattern), diagnosticScopeSuffix(scopeIndex),
		colors.Dim, SingleQuoted(prefix), colors.Reset,
		everyFileHint(nearest, headless, colors))
}

// everyFileHint shows every file in folder: a tree without copying in a
// terminal, a plain path list for agents (--headless; rule 13.1).
func everyFileHint(folder string, headless bool, colors platform.Palette) string {
	where := " in " + SingleQuoted(folder)
	if folder == "." {
		where = ""
	}
	arg := ShellQuoteArg(folder)
	if headless {
		return fmt.Sprintf("  %sTo list every file%s:%s\n    %scatclip %s --paths%s",
			colors.Dim, where, colors.Reset, colors.OK, arg, colors.Reset)
	}
	return fmt.Sprintf("  %sTo see every file%s as a tree, without copying (both do the same):%s\n    %scatclip %s -ot%s\n    %scatclip %s --only-tree%s",
		colors.Dim, where, colors.Reset, colors.OK, arg, colors.Reset, colors.OK, arg, colors.Reset)
}

// nearestExistingFolder is the closest folder above rel that exists, or ".".
// One disk check per level, only on this error path.
func (r *Resolver) nearestExistingFolder(rel string) string {
	for dir := path.Dir(normalizeRelPath(rel)); dir != "." && dir != "/" && dir != ""; dir = path.Dir(dir) {
		if isDir, err := r.targetPathIsDirectory(dir); err == nil && isDir {
			return dir
		}
	}
	return "."
}

func visibleGlobZeroMatchWarning(pattern, prefix, suffix string, scopeIndex int, directoryShaped bool, colors platform.Palette) string {
	next := fmt.Sprintf("  %sTo copy everything in %s:%s\n    %scatclip %s%s",
		colors.Dim, SingleQuoted(prefix), colors.Reset, colors.OK, ShellQuoteArg(prefix), colors.Reset)
	if !directoryShaped && !globSuffixIsOnlyStars(suffix) {
		next = fmt.Sprintf("  %sTo search %s and its subfolders:%s\n    %scatclip %s --only %s%s",
			colors.Dim, SingleQuoted(prefix), colors.Reset,
			colors.OK, ShellQuoteArg(prefix), ShellQuoteArg(recursiveGlobFilterPattern(pattern, suffix)), colors.Reset)
	}
	return fmt.Sprintf("%sWarning:%s No files matched %s%s.\n\n%s\n\n%s",
		colors.Warn, colors.Reset, SingleQuoted(pattern), diagnosticScopeSuffix(scopeIndex),
		folderPatternExplanation(pattern, prefix, suffix, directoryShaped, false, colors), next)
}

func ignoredGlobZeroMatchWarning(pattern, prefix, suffix, source string, scopeIndex int, directoryShaped bool, colors platform.Palette) string {
	next := fmt.Sprintf("  %sTo include it anyway, name the folder:%s\n    %scatclip %s%s",
		colors.Dim, colors.Reset, colors.OK, ShellQuoteArg(prefix), colors.Reset)
	if !directoryShaped && !globSuffixIsOnlyStars(suffix) {
		next = fmt.Sprintf("  %sTo include it anyway, name the folder and filter it:%s\n    %scatclip %s --only %s%s",
			colors.Dim, colors.Reset,
			colors.OK, ShellQuoteArg(prefix), ShellQuoteArg(recursiveGlobFilterPattern(pattern, suffix)), colors.Reset)
	}
	return fmt.Sprintf("%sWarning:%s %s is ignored by %s%s%s.\n\n%s\n\n%s",
		colors.Warn, colors.Reset, SingleQuoted(prefix), source, colors.Reset, diagnosticScopeSuffix(scopeIndex),
		folderPatternExplanation(pattern, prefix, suffix, directoryShaped, true, colors), next)
}

func globSuffixIsOnlyStars(suffix string) bool {
	normalized := strings.TrimSuffix(strings.ReplaceAll(suffix, "\\", "/"), "/")
	return normalized != "" && strings.Trim(normalized, "*") == ""
}

// unsupportedTargetDoublestarMessage is discovery's copy of the startup check's
// text (cli.TargetDoubleStarMessage; discovery may not import cli), for
// targets that reach discovery directly. Keep the two in step.
func unsupportedTargetDoublestarMessage(pattern string) string {
	folder := longestLiteralPathPrefix(strings.ReplaceAll(pattern, "\\", "/"))
	if folder == "" {
		folder = "."
	}
	base := collapseRepeatedStars(path.Base(strings.ReplaceAll(pattern, "\\", "/")))
	head := fmt.Sprintf("Error: A target can't contain '**' (got %s).\n\n", SingleQuoted(pattern))
	in := " in " + SingleQuoted(folder)
	if folder == "." {
		in = ""
	}
	if strings.Trim(base, "*") == "" || base == "." || base == "/" {
		return head + fmt.Sprintf("  To copy every file%s:\n    catclip %s", in, ShellQuoteArg(folder))
	}
	return head + fmt.Sprintf("  To search every folder%s, name the folder and filter it:\n    catclip %s --only %s",
		in, ShellQuoteArg(folder), ShellQuoteArg(base))
}

// outerStarFuzzyCore is diagnostic-only. It recognizes the old wrapper-star
// spelling when removing its outer stars yields a valid relative plain target.
// Execution never calls this helper to rewrite or resolve a target.
func outerStarFuzzyCore(pattern string) (string, bool) {
	if len(pattern) < 3 || pattern[0] != '*' || pattern[len(pattern)-1] != '*' {
		return "", false
	}
	core := strings.Trim(pattern, "*")
	if core == "" || hasGlobChars(core) || strings.Contains(core, "]") {
		return "", false
	}
	normalized := strings.ReplaceAll(core, "\\", "/")
	if strings.HasPrefix(normalized, "/") || strings.HasPrefix(normalized, "~/") || ContainsParentTraversal(normalized) {
		return "", false
	}
	firstSegment := strings.SplitN(normalized, "/", 2)[0]
	if strings.Contains(firstSegment, ":") {
		return "", false
	}
	return core, true
}

func collapseRepeatedStars(pattern string) string {
	for strings.Contains(pattern, "**") {
		pattern = strings.ReplaceAll(pattern, "**", "*")
	}
	return pattern
}

func trailingSlashGlobStageWarning(kind command.StageKind, value string, scopeIndex int, colors platform.Palette) string {
	flag := "--" + string(kind)
	return fmt.Sprintf("%sWarning:%s %s pattern %s cannot match file paths%s.\n\n  %sGlob patterns ending in '/' look for a file path ending in '/', but file paths do not have that ending.%s\n  %sTo select a directory subtree, use a literal directory name such as %s %s.%s",
		colors.Warn, colors.Reset, flag, SingleQuoted(value), diagnosticScopeSuffix(scopeIndex),
		colors.Dim, colors.Reset,
		colors.Dim, flag, SingleQuoted("output/"), colors.Reset)
}

func recursiveGlobFilterPattern(pattern, suffix string) string {
	if !strings.Contains(suffix, "/") {
		return suffix
	}
	return pattern
}

// notFoundContext is what the run already has on, so the message only
// suggests what would still help.
type notFoundContext struct {
	WithBinaries, NoIgnore, Headless bool
}

func (r *Resolver) notFoundContext() notFoundContext {
	return notFoundContext{WithBinaries: r.WithBinaries, NoIgnore: r.NoIgnore, Headless: r.Cfg.Headless}
}

func targetNotFoundWarning(target string, scopeIndex int, colors platform.Palette, run notFoundContext) string {
	// A path that is not on disk at all (often guessed, e.g. by a chat agent
	// asking for code) is not an ignore problem: say what exists instead.
	if strings.Contains(target, "/") && !pathExists(target) {
		return missingPathWarning(target, scopeIndex, colors)
	}
	if strings.Contains(target, "/") {
		return fmt.Sprintf("%sWarning:%s Target %s not found%s.\n\n  %sIgnored files are skipped: name the complete path, or add %s.%s\n  %sTry the same target with ignore rules disabled (both do the same):%s\n    %scatclip %s -ni%s\n    %scatclip %s --no-ignore%s",
			colors.Warn, colors.Reset, SingleQuoted(target), diagnosticScopeSuffix(scopeIndex),
			colors.Dim, optionNames("-ni", "--no-ignore", colors), colors.Reset,
			colors.Dim, colors.Reset, colors.OK, ShellQuoteArg(target), colors.Reset, colors.OK, ShellQuoteArg(target), colors.Reset)
	}
	// A bare name: catclip looked for that exact name, then for similar
	// names (fuzzy search). Say so plainly, give the command that shows the
	// real paths, and say once how ignored and binary files are reached
	// (v0.7.17, user 2026-11-24; the caller adds no separate binary hint).
	what := "file or folder"
	if prefersDirectFileLookup(target) {
		what = "file"
	}
	message := fmt.Sprintf("%sWarning:%s No %s named %s%s, and no similar name (fuzzy search).\n\n%s",
		colors.Warn, colors.Reset, what, SingleQuoted(target), diagnosticScopeSuffix(scopeIndex),
		findPathHint(run.Headless, colors))
	if hint := skippedFilesHint(run, colors); hint != "" {
		message += "\n\n" + hint
	}
	return message
}

// findPathHint says how to find the right name. A person browses the picker
// or the tree, since `catclip . --paths` would only copy the list to the
// clipboard. An agent (--headless) gets the plain list on stdout: the fewest
// tokens, no tree to parse (user, 2026-11-24). Suggestions don't repeat
// --headless: an agent adds it to its commands anyway (user, 2026-11-29).
func findPathHint(headless bool, colors platform.Palette) string {
	if headless {
		return fmt.Sprintf("  %sTo list every file path:%s\n    %scatclip . --paths%s",
			colors.Dim, colors.Reset, colors.OK, colors.Reset)
	}
	return fmt.Sprintf("  %sTo pick from every file and folder:%s\n    %scatclip%s\n\n"+
		"  %sTo see them as a tree without copying (both do the same):%s\n    %scatclip . -ot%s\n    %scatclip . --only-tree%s",
		colors.Dim, colors.Reset, colors.OK, colors.Reset,
		colors.Dim, colors.Reset, colors.OK, colors.Reset, colors.OK, colors.Reset)
}

// skippedFilesHint says which files a search skips and how to include them,
// one line each (user, 2026-11-24). A line is left out when its option is
// already on (-ni, -wb); with both on there is no hint at all.
func skippedFilesHint(run notFoundContext, colors platform.Palette) string {
	// The option names get the command color, like the commands above.
	option := func(short, long string) string {
		return colors.Reset + colors.OK + short + colors.Reset + colors.Dim + " (" + colors.Reset + colors.OK + long + colors.Reset + colors.Dim + ")"
	}
	var lines []string
	if !run.NoIgnore {
		lines = append(lines, fmt.Sprintf("  %sIgnored files are skipped: name the complete path, or add %s.%s", colors.Dim, option("-ni", "--no-ignore"), colors.Reset))
	}
	if !run.WithBinaries {
		lines = append(lines, fmt.Sprintf("  %sBinary files are skipped: name the complete path, or add %s.%s", colors.Dim, option("-wb", "--with-binaries"), colors.Reset))
	}
	return strings.Join(lines, "\n")
}

// targetNotFoundHasSkippedHint reports whether targetNotFoundWarning already
// says how to include ignored and binary files.
func targetNotFoundHasSkippedHint(target string) bool {
	return !strings.Contains(target, "/")
}

// IgnoreRemovalHint formats the "To remove permanently" line for an ignored
// target. It branches on the source: --hiss only edits ~/.config/catclip/.hiss,
// so for any other source (.gitignore, .git/info/exclude, global excludes)
// pointing at --hiss is wrong advice — the user can't delete a .gitignore rule
// via --hiss. For those, send them to --all-ignore-rules, which lists every
// rule with its file:line so they can find and edit the right place.
func IgnoreRemovalHint(source string, colors platform.Palette) string {
	if source == ".hiss" {
		return fmt.Sprintf("\n  %sTo remove permanently:%s   %scatclip --hiss%s %s(delete the rule)%s",
			colors.Dim, colors.Reset, colors.OK, colors.Reset, colors.Dim, colors.Reset)
	}
	return fmt.Sprintf("\n  %sTo remove permanently:%s   find the rule with %scatclip --all-ignore-rules%s, then edit that file",
		colors.Dim, colors.Reset, colors.OK, colors.Reset)
}

// scopeTargetsForHint renders the user's positional target list as a
// shell-safe command tail. Falls back to the single relTarget when
// scopeTargets is empty (defensive; the resolver always has at least
// one). Preserves the user's original argv order so hints don't
// silently reshuffle their input.
func formatSkippedMatchesWarning(matches []SkippedMatch) []string {
	if len(matches) == 0 {
		return nil
	}
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].RelPath < matches[j].RelPath
	})

	label := "matches"
	if len(matches) == 1 {
		label = "match"
	}
	lines := []string{fmt.Sprintf("Warning: %d %s skipped by ignore rules:", len(matches), label)}
	for _, match := range matches {
		lines = append(lines, fmt.Sprintf("  %s  [%s]", match.RelPath, match.BlockSource))
	}
	return []string{strings.Join(lines, "\n")}
}

func SingleQuoted(value string) string {
	return "'" + value + "'"
}

func WriteNoFilesMatchedMessage(scopes []command.ExecutionScope, workingDir string, stderr io.Writer, colors platform.Palette, hadSelectionCancel bool) error {
	if hadSelectionCancel {
		return nil
	}

	anyChanged := false
	hasStaged := false
	hasUnstaged := false
	hasUntracked := false
	for _, s := range scopes {
		anyChanged = anyChanged || s.HasGitSelection()
		hasStaged = hasStaged || s.Staged
		hasUnstaged = hasUnstaged || s.Unstaged
		hasUntracked = hasUntracked || s.Untracked
	}

	if anyChanged {
		flags := "--changed"
		if hasStaged || hasUnstaged || hasUntracked {
			var parts []string
			if hasStaged {
				parts = append(parts, "--staged")
			}
			if hasUnstaged {
				parts = append(parts, "--unstaged")
			}
			if hasUntracked {
				parts = append(parts, "--untracked")
			}
			flags = strings.Join(parts, "/")
		}

		if _, err := fmt.Fprintf(stderr, "%sNo files matched the requested targets and filters.%s\n", colors.Warn, colors.Reset); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(stderr, "  %sGit selection requested: %s.%s\n  %sTargets and other filters also limit the result.%s\n  %sCheck changes with: git status --short%s\n",
			colors.Dim, flags, colors.Reset, colors.Dim, colors.Reset, colors.Dim, colors.Reset); err != nil {
			return err
		}
		return writeEmptyResultIgnoreHints(stderr, colors)
	}

	// The targets brought nothing (a filter that emptied a scope names
	// itself, see emptied_by_stage.go). Name the cause when catclip can tell
	// cheaply, else the general text (v0.7.17, user 2026-11-27). No blank
	// line of its own: the caller separates it from earlier messages.
	if len(scopes) == 1 && workingDir != "" {
		if message, ok := emptyTargetsMessage(workingDir, scopes[0], colors); ok {
			_, err := fmt.Fprintln(stderr, message)
			return err
		}
	}
	_, err := fmt.Fprintln(stderr, generalNoFilesMessage(scopes, colors))
	return err
}

func writeEmptyResultIgnoreHints(stderr io.Writer, colors platform.Palette) error {
	if _, err := fmt.Fprintf(stderr, "\n  %sTry: catclip --all-ignore-rules             # list every active ignore rule (.hiss + .gitignore)%s\n", colors.Dim, colors.Reset); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(stderr, "  %s     catclip <ignored-path>                 # name an ignored path directly%s\n", colors.Dim, colors.Reset); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stderr, "  %s     catclip --hiss                         # edit catclip's own ignore rules%s\n", colors.Dim, colors.Reset)
	return err
}

func diagnosticScopeSuffix(index int) string {
	if index < 0 {
		return ""
	}
	return fmt.Sprintf(" (scope %d)", index+1)
}

// Build both presentations from already captured facts, never by replaying a
// resolver. Paths and regexes may themselves contain literal "(scope N)" text.
func scopedDiagnostic(scope int, format func(int) string) Diagnostic {
	return Diagnostic{ScopeIndex: scope, Message: format(scope), GroupedMessage: format(-1)}
}

func pathExists(target string) bool {
	_, err := os.Lstat(filepath.FromSlash(strings.TrimSuffix(target, "/")))
	return err == nil
}

// missingPathFolderLimit keeps the listing of a folder's files short.
const missingPathFolderLimit = 8

// missingPathWarning explains a path that does not exist: it lists the
// files of its folder when that folder exists, and otherwise suggests a bare
// file name or a folder, which catclip finds anywhere in the project.
func missingPathWarning(target string, scopeIndex int, colors platform.Palette) string {
	clean := strings.TrimSuffix(target, "/")
	dir, base := path.Split(clean)
	dir = strings.TrimSuffix(dir, "/")
	var b strings.Builder
	fmt.Fprintf(&b, "%sWarning:%s Target %s not found%s.\n", colors.Warn, colors.Reset, SingleQuoted(target), diagnosticScopeSuffix(scopeIndex))
	if dir != "" && pathExists(dir) {
		if entries, err := os.ReadDir(filepath.FromSlash(dir)); err == nil {
			var names, ignored []string
			isIgnored := folderIgnoredEntries(dir)
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), ".") {
					continue
				}
				name := e.Name()
				if e.IsDir() {
					name += "/"
				}
				if isIgnored(e.Name(), e.IsDir()) {
					ignored = append(ignored, name+" (ignored)")
					continue
				}
				names = append(names, name)
			}
			// Ignored entries go last, tagged (v0.7.17): naming one still
			// copies it, so they belong in the list.
			names = append(names, ignored...)
			if len(names) > 0 {
				shown := names
				more := ""
				if len(shown) > missingPathFolderLimit {
					shown = shown[:missingPathFolderLimit]
					more = fmt.Sprintf(", and %d more", len(names)-missingPathFolderLimit)
				}
				fmt.Fprintf(&b, "\n  %s%s/ has: %s%s%s\n", colors.Dim, dir, strings.Join(shown, ", "), more, colors.Reset)
				fmt.Fprintf(&b, "  %sCopy the whole folder with:%s %scatclip %s%s", colors.Dim, colors.Reset, colors.OK, ShellQuoteArg(dir), colors.Reset)
				return b.String()
			}
		}
	}
	fmt.Fprintf(&b, "\n  %sA file name alone or a folder is found anywhere in the project:%s %scatclip %s%s", colors.Dim, colors.Reset, colors.OK, ShellQuoteArg(base), colors.Reset)
	return b.String()
}

// folderIgnoredEntries reports which direct entries of dir the ignore rules
// skip, from one rg listing of dir (this error path only; a timeout guards a
// huge folder). A folder with no listed files is ignored only if it holds
// files at all (a first-file check), so an empty folder is not tagged. When
// rg fails, nothing is tagged.
func folderIgnoredEntries(dir string) func(name string, isDir bool) bool {
	none := func(string, bool) bool { return false }
	hiss, err := ReadableHissPath()
	if err != nil {
		return none
	}
	files, err := search.RunRipgrepFiles(".", search.RipgrepFileOptions{Paths: []string{dir}, HissPath: hiss, Timeout: 5 * time.Second})
	if err != nil {
		return none
	}
	prefix := strings.TrimSuffix(filepath.ToSlash(dir), "/") + "/"
	listed := make(map[string]struct{}, len(files))
	for _, f := range files {
		rel := strings.TrimPrefix(strings.TrimPrefix(filepath.ToSlash(f), "./"), prefix)
		first, _, _ := strings.Cut(rel, "/")
		listed[first] = struct{}{}
	}
	return func(name string, isDir bool) bool {
		if _, ok := listed[name]; ok {
			return false
		}
		if !isDir {
			return true
		}
		any, err := search.AnyFile(".", search.RipgrepFileOptions{Paths: []string{prefix + name}, NoIgnore: true, Timeout: 2 * time.Second})
		return err == nil && any
	}
}
