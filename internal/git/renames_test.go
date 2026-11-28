package git

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseRenamesReadsOnlyRenames(t *testing.T) {
	out := "M\x00edited.go\x00R100\x00old.go\x00dir/new.go\x00D\x00gone.go\x00C075\x00a.go\x00copy.go\x00R087\x00x y.go\x00z.go\x00"
	want := map[string]string{"dir/new.go": "old.go", "z.go": "x y.go"}
	if got := parseRenames(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// A staged move is one patch with the rename and only the changed lines; an
// unchanged move is the rename header alone.
func TestRenameSourceAndDiffForStagedMoves(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	run := func(args ...string) {
		t.Helper()
		if _, err := Capture(root, args...); err != nil {
			t.Fatal(args, err)
		}
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	run("config", "user.email", "t@example.test")
	run("config", "user.name", "t")
	run("config", "core.autocrlf", "false")
	write("same.txt", "s1\ns2\ns3\ns4\n")
	write("edit.txt", "e1\ne2\ne3\ne4\n")
	run("add", ".")
	run("commit", "-qm", "init")
	run("mv", "same.txt", "moved.txt")
	run("mv", "edit.txt", "edited.txt")
	write("edited.txt", "e1\ne2\ne3\nE4\n")
	run("add", "edited.txt")

	ctx := Context{Enabled: true, Root: root, HasHead: true}
	for _, staged := range []bool{true, false} {
		for newPath, oldPath := range map[string]string{"moved.txt": "same.txt", "edited.txt": "edit.txt"} {
			if got, ok := RenameSource(ctx, newPath, staged); !ok || got != oldPath {
				t.Fatalf("staged=%v: RenameSource(%s) = %q, %v; want %s", staged, newPath, got, ok, oldPath)
			}
		}
	}
	if _, ok := RenameSource(ctx, "unrelated.txt", true); ok {
		t.Fatal("a file that was not moved has no rename source")
	}
	same, err := RenameDiff(ctx, "same.txt", "moved.txt", true)
	if err != nil || !strings.Contains(same, "rename from same.txt\nrename to moved.txt\n") || strings.Contains(same, "@@") {
		t.Fatalf("an unchanged move shows only the rename:\n%s (%v)", same, err)
	}
	edited, err := RenameDiff(ctx, "edit.txt", "edited.txt", false)
	if err != nil || !strings.Contains(edited, "rename from edit.txt") || !strings.Contains(edited, "-e4\n+E4\n") || strings.Contains(edited, "+e1") {
		t.Fatalf("an edited move shows the rename and only the changed lines:\n%s (%v)", edited, err)
	}
}
