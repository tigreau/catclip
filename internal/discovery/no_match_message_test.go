package discovery

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tigreau/catclip/internal/command"
	"github.com/tigreau/catclip/internal/platform"
)

// The filter that removed the last files names itself, with the command that
// shows what it searched in: the scope cut just before it (v0.7.17).
func TestEmptiedByStageNamesTheFilter(t *testing.T) {
	scope := func(stages ...command.Stage) command.ExecutionScope {
		return command.ExecutionScope{Targets: []string{"src"}, Stages: stages}
	}
	exclude := command.Stage{Kind: command.StageExclude, Values: []string{"*.css"}}
	// Quoting follows the Resolved command (platform-dependent), so render it.
	cutArgs := strings.Join(command.CanonicalScopeArgs(scope(exclude)), " ")
	for _, tt := range []struct {
		name  string
		scope command.ExecutionScope
		at    int
		want  []string
	}{
		{"pattern", scope(exclude, command.Stage{Kind: command.StageOnly, Values: []string{"*.zzz"}}), 1,
			[]string{"--only '*.zzz' matched no file.", "catclip " + cutArgs + " -ot", "catclip " + cutArgs + " --only-tree"}},
		{"word", scope(command.Stage{Kind: command.StageOnly, Values: []string{"noth"}}), 0,
			[]string{"--only 'noth' matched no file or folder.", "catclip src -ot"}},
		{"path", scope(command.Stage{Kind: command.StageOnly, Values: []string{"react/index.js"}}), 0,
			[]string{"A path with / starts from the folder you run catclip in."}},
		{"exclude", scope(command.Stage{Kind: command.StageExclude, Values: []string{"*.go"}}), 0,
			[]string{"--exclude '*.go' removed every file."}},
		{"size", scope(command.Stage{Kind: command.StageSize, Nums: []int{100, 200}}), 0,
			[]string{"No file between 100 and 200 KiB."}},
		{"contains", scope(command.Stage{Kind: command.StageContains, Values: []string{`shop\.utils`}}), 0,
			[]string{`No file contains 'shop\.utils'.`, "regular expression", "To see what --contains searched in"}},
		{"not-contains", scope(command.Stage{Kind: command.StageNotContains, Values: []string{"import"}}), 0,
			[]string{"Every file contains 'import', so --not-contains left none."}},
		{"snippet", scope(command.Stage{Kind: command.StageSnippet, Values: []string{`Main(`}}), 0,
			[]string{"No lines matched --snippet 'Main('.", `'print\('`, `'C:\\Users'`}},
	} {
		diag := emptiedByStageDiagnostic(tt.scope, tt.at, 0, false, platform.Palette{}, stageInput{})
		if diag == nil || !diag.ExplainsEmptyResult {
			t.Fatalf("%s: no explaining diagnostic", tt.name)
		}
		for _, want := range tt.want {
			if !strings.Contains(diag.GroupedMessage, want) {
				t.Errorf("%s: missing %q in:\n%s", tt.name, want, diag.GroupedMessage)
			}
		}
		if strings.Contains(diag.GroupedMessage, "No text files found") {
			t.Errorf("%s: the general guess must not appear:\n%s", tt.name, diag.GroupedMessage)
		}
	}
	// Scripts get the plain list instead of the tree.
	headless := emptiedByStageDiagnostic(scope(command.Stage{Kind: command.StageOnly, Values: []string{"*.zzz"}}), 0, 0, true, platform.Palette{}, stageInput{})
	// The suggestion doesn't repeat --headless (user, 2026-11-29).
	if !strings.Contains(headless.GroupedMessage, "catclip src --paths") || strings.Contains(headless.GroupedMessage, "--headless") || strings.Contains(headless.GroupedMessage, "-ot") {
		t.Errorf("headless:\n%s", headless.GroupedMessage)
	}
	// --depth, Git filters and output forms explain themselves elsewhere.
	if emptiedByStageDiagnostic(scope(command.Stage{Kind: command.StageChanged}), 0, 0, false, platform.Palette{}, stageInput{}) != nil {
		t.Error("Git filters keep their own message")
	}
}

// The general fallback names the target, keeps the ignore tips, and leaves
// out the lines whose option is already on.
func TestGeneralNoFilesMessage(t *testing.T) {
	got := generalNoFilesMessage([]command.ExecutionScope{{Targets: []string{"docs"}}}, platform.Palette{})
	for _, want := range []string{"Warning: No files found in 'docs'.", "Check the target, and the folder catclip runs in.",
		"-ni (--no-ignore)", "catclip --all-ignore-rules", "catclip --hiss", "-wb (--with-binaries)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, gone := range []string{"Possible causes", "<ignored-path>", "No text files found"} {
		if strings.Contains(got, gone) {
			t.Errorf("%q should be gone:\n%s", gone, got)
		}
	}
	got = generalNoFilesMessage([]command.ExecutionScope{{NoIgnore: true, WithBinaries: true}}, platform.Palette{})
	if strings.Contains(got, "Ignored files") || strings.Contains(got, "Binary files") || !strings.Contains(got, "in '.'") {
		t.Errorf("options already on:\n%s", got)
	}
}

// A guessed path that does not exist (a chat agent asking for code) lists
// what its folder has instead of suggesting --no-ignore.
func TestTargetNotFoundListsTheFolderOfAMissingPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join("internal", "store"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("internal", "store", "store.go"), []byte("package store\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := targetNotFoundWarning("internal/store/user.go", 0, platform.Palette{}, notFoundContext{})
	if !strings.Contains(got, "internal/store/ has: store.go") || !strings.Contains(got, "catclip internal/store") || strings.Contains(got, "--no-ignore") {
		t.Fatalf("got:\n%s", got)
	}
	got = targetNotFoundWarning("elsewhere/user.go", 0, platform.Palette{}, notFoundContext{})
	if !strings.Contains(got, "catclip user.go") {
		t.Fatalf("got:\n%s", got)
	}
}

// A missing name says how to find the right one without copying anything:
// the picker or the tree for a person, the plain list on stdout for an agent.
func TestTargetNotFoundSuggestsBrowsingWithoutCopying(t *testing.T) {
	person := targetNotFoundWarning("nonexistent", 0, platform.Palette{}, notFoundContext{})
	agent := targetNotFoundWarning("nonexistent", 0, platform.Palette{}, notFoundContext{Headless: true})
	for _, want := range []string{"and no similar name (fuzzy search)", "    catclip\n", "(both do the same)", "    catclip . -ot\n", "    catclip . --only-tree", "-ni (--no-ignore)", "-wb (--with-binaries)"} {
		if !strings.Contains(person, want) {
			t.Errorf("person: missing %q in:\n%s", want, person)
		}
	}
	// An agent gets the plain list on stdout: no picker, no tree to parse.
	// The suggestion doesn't repeat --headless (user, 2026-11-29).
	if !strings.Contains(agent, "catclip . --paths") || strings.Contains(agent, "--headless") || strings.Contains(agent, "    catclip\n") || strings.Contains(agent, "-ot") {
		t.Errorf("agent: the plain list on stdout, no picker, no tree:\n%s", agent)
	}
	// A person: --paths would only copy the list to the clipboard.
	if strings.Contains(person, "--paths") {
		t.Errorf("person: --paths only copies the list:\n%s", person)
	}
}

// A hint line disappears once its option is on; with both on, none is left.
func TestTargetNotFoundLeavesOutOptionsAlreadyOn(t *testing.T) {
	for _, tt := range []struct {
		run             notFoundContext
		ignored, binary bool
	}{
		{notFoundContext{}, true, true},
		{notFoundContext{WithBinaries: true}, true, false},
		{notFoundContext{NoIgnore: true}, false, true},
		{notFoundContext{NoIgnore: true, WithBinaries: true}, false, false},
	} {
		got := targetNotFoundWarning("nonexistent", 0, platform.Palette{}, tt.run)
		if strings.Contains(got, "Ignored files are skipped") != tt.ignored || strings.Contains(got, "Binary files are skipped") != tt.binary {
			t.Errorf("%+v:\n%s", tt.run, got)
		}
		if strings.HasSuffix(got, "\n") {
			t.Errorf("%+v: the message must not end with blank lines:\n%q", tt.run, got)
		}
	}
}

// A missed --only path lists the files deeper down that end with it, so the
// reader can judge; nothing deeper down leaves only the explanation (v0.7.17).
func TestOnlyPathListsDeeperMatches(t *testing.T) {
	message := func(value string, paths ...string) string {
		s := command.ExecutionScope{Targets: []string{"."}, Stages: []command.Stage{{Kind: command.StageOnly, Values: []string{value}}}}
		diag := emptiedByStageDiagnostic(s, 0, 0, false, platform.Palette{}, stageInput{len(paths), func(i int) string { return paths[i] }})
		return diag.GroupedMessage
	}
	explain := "A path with / starts from the folder you run catclip in."

	one := message("shop/zzz.py", "shop/cart.py", "plugins/shop/zzz.py", "myshop/zzz.py")
	for _, want := range []string{explain, "Deeper down there is:\n    plugins/shop/zzz.py\n", "To use it, start the path with */:", `*/shop/zzz.py`} {
		if !strings.Contains(one, want) {
			t.Errorf("one match: missing %q in:\n%s", want, one)
		}
	}
	if strings.Contains(one, "myshop/zzz.py") {
		t.Errorf("a name that only ends the same is not the path:\n%s", one)
	}

	many := message("x86/Makefile", "a/x86/Makefile", "b/x86/Makefile", "c/x86/Makefile", "d/x86/Makefile", "e/x86/Makefile")
	for _, want := range []string{"Deeper down there are:", "c/x86/Makefile\n    and 2 more", "To use them"} {
		if !strings.Contains(many, want) {
			t.Errorf("many matches: missing %q in:\n%s", want, many)
		}
	}
	if strings.Contains(many, "d/x86/Makefile") {
		t.Errorf("only three are listed:\n%s", many)
	}

	for name, got := range map[string]string{
		"no match":     message("shop/zzz.py", "shop/cart.py"),
		"folder value": message("shop/sub/", "a/shop/sub/x.py"),
	} {
		if !strings.Contains(got, explain) || strings.Contains(got, "Deeper down") || strings.Contains(got, "*/") {
			t.Errorf("%s: only the explanation line:\n%s", name, got)
		}
	}
}
