package discovery

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tigreau/catclip/internal/command"
	"github.com/tigreau/catclip/internal/platform"
	"github.com/tigreau/catclip/internal/search"
)

// emptyTargetsMessage names why a scope's targets brought no files, when
// catclip can tell cheaply (v0.7.17, user 2026-11-27): everything is ignored,
// or there are no files. (Binary-only targets are named by target
// resolution, which has classification evidence; rule 31.) Each check stops at
// the first file rg lists (search.AnyFile), so it costs milliseconds even in
// a folder with 100,000 ignored files; nothing is counted. It runs only on
// this error path. ok is false when catclip cannot tell (a pattern target,
// an rg error); the caller then writes the general text.
func emptyTargetsMessage(workingDir string, s command.ExecutionScope, colors platform.Palette) (string, bool) {
	targets := s.Targets
	if len(targets) == 0 {
		targets = []string{"."}
	}
	// Missing targets have their own "not found" message; only the targets
	// that exist are described here.
	existing := targets[:0:0]
	for _, t := range targets {
		if hasGlobChars(t) {
			return "", false
		}
		if _, err := os.Stat(filepath.Join(workingDir, filepath.FromSlash(normalizeRelPath(t)))); err == nil {
			existing = append(existing, t)
		}
	}
	if len(existing) == 0 {
		return "", false
	}
	targets = existing
	hiss, err := ReadableHissPath()
	if err != nil {
		return "", false
	}
	visible, err := search.AnyFile(workingDir, search.RipgrepFileOptions{Paths: targets, HissPath: hiss, NoIgnore: s.NoIgnore})
	if err != nil {
		return "", false
	}
	shown, args := targetsShown(targets), targetsArgs(targets)
	if visible {
		// rg lists files, yet none survived: binaries are the likely cause,
		// but rule 31 allows "only binary files" only with classification
		// evidence (unreadable files and rg configuration omissions look the
		// same here). The evidence-backed binary message comes from target
		// resolution; this case gets the general text.
		return "", false
	}
	if !s.NoIgnore {
		any, err := search.AnyFile(workingDir, search.RipgrepFileOptions{Paths: targets, NoIgnore: true})
		if err != nil {
			return "", false
		}
		if any {
			return fmt.Sprintf("%sWarning:%s Everything in %s is ignored.\n\n"+
				"  %sTo include it (both do the same):%s\n    %scatclip %s -ni%s\n    %scatclip %s --no-ignore%s\n\n"+
				"  %sTo see every ignore rule (.gitignore and .hiss):%s\n    %scatclip --all-ignore-rules%s\n"+
				"  %sTo edit catclip's own rules:%s\n    %scatclip --hiss%s",
				colors.Warn, colors.Reset, shown,
				colors.Dim, colors.Reset, colors.OK, args, colors.Reset, colors.OK, args, colors.Reset,
				colors.Dim, colors.Reset, colors.OK, colors.Reset,
				colors.Dim, colors.Reset, colors.OK, colors.Reset), true
		}
	}
	return fmt.Sprintf("%sWarning:%s %s has no files, not even ignored ones.", colors.Warn, colors.Reset, shown), true
}

// generalNoFilesMessage is the last resort when catclip cannot tell why the
// targets brought nothing. One text for every case, `catclip .` included,
// so no picker suggestion (it could open empty). The ignore tips of the old
// text stay (user): --all-ignore-rules and --hiss with their own lines;
// "name the complete path" replaces the old `catclip <ignored-path>`.
func generalNoFilesMessage(scopes []command.ExecutionScope, colors platform.Palette) string {
	var targets []string
	noIgnore, withBinaries := len(scopes) > 0, len(scopes) > 0
	for _, s := range scopes {
		targets = append(targets, s.Targets...)
		noIgnore = noIgnore && s.NoIgnore
		withBinaries = withBinaries && s.WithBinaries
	}
	if len(targets) == 0 {
		targets = []string{"."}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%sWarning:%s No files found in %s.\n\n  %sCheck the target, and the folder catclip runs in.%s",
		colors.Warn, colors.Reset, targetsShown(targets), colors.Dim, colors.Reset)
	if !noIgnore {
		fmt.Fprintf(&b, "\n\n  %sIgnored files are skipped: name the complete path, or add %s.%s\n"+
			"  %sTo see every ignore rule (.gitignore and .hiss):%s\n    %scatclip --all-ignore-rules%s\n"+
			"  %sTo edit catclip's own rules:%s\n    %scatclip --hiss%s",
			colors.Dim, optionNames("-ni", "--no-ignore", colors), colors.Reset,
			colors.Dim, colors.Reset, colors.OK, colors.Reset,
			colors.Dim, colors.Reset, colors.OK, colors.Reset)
	}
	if !withBinaries {
		fmt.Fprintf(&b, "\n\n  %sBinary files are skipped: name the complete path, or add %s.%s",
			colors.Dim, optionNames("-wb", "--with-binaries", colors), colors.Reset)
	}
	return b.String()
}

// optionNames colors a short and long option name like a command, inside a
// dim hint line (as skippedFilesHint does).
func optionNames(short, long string, colors platform.Palette) string {
	return colors.Reset + colors.OK + short + colors.Reset + colors.Dim + " (" + colors.Reset + colors.OK + long + colors.Reset + colors.Dim + ")"
}

func targetsShown(targets []string) string {
	quoted := make([]string, len(targets))
	for i, t := range targets {
		quoted[i] = SingleQuoted(t)
	}
	return strings.Join(quoted, ", ")
}

func targetsArgs(targets []string) string {
	quoted := make([]string, len(targets))
	for i, t := range targets {
		quoted[i] = ShellQuoteArg(t)
	}
	return strings.Join(quoted, " ")
}
