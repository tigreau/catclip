package catclip

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/tigreau/catclip/internal/cli"
	"github.com/tigreau/catclip/internal/discovery"
)

// catclip reads only what is under the folder it runs in: bundle labels stay
// relative (so --unpack and a chat can use them), Git filters and ignore
// rules belong to that folder, and a chat that tells the user which commands
// to run cannot ask for files elsewhere (~/.ssh). A full path that points
// inside the folder (a file dragged into the terminal, an agent that writes
// full paths) is the same file, so it becomes the relative path and the run
// continues. A full path outside is refused with the cd that works (v0.7.17,
// user 2026-11-24). This runs before every output mode, so --headless gets
// the same rule as the others.

// relativizeAbsoluteTargets rewrites each absolute positional target (in
// every --then scope) as a path relative to root, or refuses one outside it.
// Flag values (after the first flag of a scope) and everything after "--"
// are left alone.
func relativizeAbsoluteTargets(args []string, root string) ([]string, error) {
	var out []string
	positional := true
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			return orArgs(out, args), nil
		case arg == "--then":
			positional = true
			continue
		case isPositionalGlobTailToken(arg):
			positional = false
			i += cli.FixedValueCount(arg)
			continue
		}
		if !positional || !isAbsoluteTarget(arg) {
			continue
		}
		rel, err := targetRelativeToRoot(root, arg)
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = append([]string(nil), args...)
		}
		out[i] = rel
	}
	return orArgs(out, args), nil
}

// orArgs returns the rewritten copy, or args when nothing changed.
func orArgs(out, args []string) []string {
	if out == nil {
		return args
	}
	return out
}

// isAbsoluteTarget also counts \dir and /dir on Windows: they are rooted at
// the current drive, never relative to the folder catclip runs in.
func isAbsoluteTarget(target string) bool {
	if filepath.IsAbs(target) {
		return true
	}
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(target, `\`) || strings.HasPrefix(target, "/") ||
			(len(target) >= 2 && target[1] == ':')
	}
	return false
}

// targetRelativeToRoot returns target relative to root with forward slashes,
// "." for root itself. filepath.Rel compares whole names, so catclip-old is
// not inside catclip, and on Windows it ignores letter case. When the plain
// comparison says outside, the real paths are compared too: on macOS /tmp is
// /private/tmp, so the same folder can be spelled two ways.
func targetRelativeToRoot(root, target string) (string, error) {
	abs, err := filepath.Abs(target)
	if err != nil {
		return "", outsideFolderError(root, target)
	}
	if rel, ok := relativeInside(root, abs); ok {
		return rel, nil
	}
	realRoot, rootErr := filepath.EvalSymlinks(root)
	realTarget, targetErr := filepath.EvalSymlinks(abs)
	if rootErr == nil && targetErr == nil {
		if rel, ok := relativeInside(realRoot, realTarget); ok {
			return rel, nil
		}
	}
	return "", outsideFolderError(root, target)
}

func relativeInside(root, abs string) (string, bool) {
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// outsideFolderError names the folder to run catclip from: the project the
// path belongs to (the nearest folder above it with .git), else the path's
// own folder, with the target relative to it.
func outsideFolderError(root, target string) error {
	dir, rel := suggestedFolder(target)
	return newUsageError("Error: %s is outside this folder.\n"+
		"  catclip only reads files under the folder it runs in.\n"+
		"  Run it from that folder instead:\n"+
		"    cd %s\n"+
		"    %s",
		discovery.SingleQuoted(target), discovery.SingleQuoted(dir),
		cli.FormatResolvedStartupCommand([]string{rel}))
}

func suggestedFolder(target string) (dir, rel string) {
	abs, err := filepath.Abs(target)
	if err != nil {
		return filepath.Dir(target), filepath.Base(target)
	}
	start := filepath.Dir(abs)
	if info, err := os.Stat(abs); err == nil && info.IsDir() {
		start = abs
	}
	for d := start; ; {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			if r, ok := relativeInside(d, abs); ok {
				return d, r
			}
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	r, _ := relativeInside(start, abs)
	return start, r
}
