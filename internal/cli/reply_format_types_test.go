package cli

import (
	"strings"
	"testing"
)

// The reply guide explains every entry type catclip writes into a bundle
// (v0.7.17, user 2026-11-28: --changed-diff bundles hold type="untracked"
// new files, which the guide did not mention). The diff row covers all three
// patch types (diff, staged-diff, unstaged-diff): a chat reads them as
// patches from its description (user: "just diff works"). If output gains a
// new type, add it to the guide and to this list.
func TestReplyFormatExplainsEveryBundleType(t *testing.T) {
	for _, tag := range []string{`type="diff"`, `type="untracked"`, `type="binary"`, `partial="true"`} {
		if !strings.Contains(UnpackReplyFormatDefault, tag) {
			t.Errorf("the reply guide does not explain %s", tag)
		}
	}
	if !strings.Contains(UnpackReplyFormatDefault, "Change it as a whole file (case A)") {
		t.Error("the untracked row should point to case A")
	}
}
