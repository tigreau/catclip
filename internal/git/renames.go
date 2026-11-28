package git

import (
	"strings"
	"sync"
)

// A moved file that git knows about (git mv, or a move that was staged) is a
// rename: --changed-diff shows it as one patch with "rename from/rename to"
// and only the changed lines, like `git diff -M`, instead of a whole new file
// whose old path is never named (v0.7.17, user 2026-11-24). A move git cannot
// know about (a plain mv, not staged) stays a deletion plus a new file.

// renameSources caches, per repository and comparison, new path -> old path
// (both repository-relative). It is filled only when a patch looks like a
// new file, so runs without moves never ask.
var renameSources sync.Map // renameKey -> map[string]string

type renameKey struct {
	root   string
	staged bool
}

// RenameSource returns the old path of a moved file, comparing the index with
// HEAD (staged) or the working tree with HEAD (otherwise). ok is false when
// the file was not moved or git cannot tell.
func RenameSource(ctx Context, repoPath string, staged bool) (old string, ok bool) {
	if !ctx.Enabled || !ctx.HasHead {
		return "", false
	}
	key := renameKey{root: ctx.Root, staged: staged}
	cached, found := renameSources.Load(key)
	if !found {
		cached, _ = renameSources.LoadOrStore(key, loadRenames(ctx, staged))
	}
	old, ok = cached.(map[string]string)[repoPath]
	return old, ok
}

func loadRenames(ctx Context, staged bool) map[string]string {
	args := []string{"diff", "--name-status", "-z", "-M"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "HEAD")
	out, err := Capture(ctx.Root, args...)
	if err != nil {
		return map[string]string{}
	}
	return parseRenames(out)
}

// parseRenames reads `git diff --name-status -z -M`: each rename is
// "R<score>", old path, new path; other entries are a status and one path.
func parseRenames(out string) map[string]string {
	renames := map[string]string{}
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		status := fields[i]
		switch {
		case status == "":
			continue
		case strings.HasPrefix(status, "R") || strings.HasPrefix(status, "C"):
			if i+2 >= len(fields) {
				return renames
			}
			if strings.HasPrefix(status, "R") {
				renames[normalizeRelPath(fields[i+2])] = normalizeRelPath(fields[i+1])
			}
			i += 2
		default:
			i++
		}
	}
	return renames
}

// RenameDiff is the patch of a moved file: both paths with rename detection,
// so git prints the rename header and only the lines that changed.
func RenameDiff(ctx Context, oldPath, newPath string, staged bool) (string, error) {
	args := []string{"--literal-pathspecs", "diff", "-M"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "HEAD", "--", oldPath, newPath)
	return Capture(ctx.Root, args...)
}
