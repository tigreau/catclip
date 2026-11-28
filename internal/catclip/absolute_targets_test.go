package catclip

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestRelativizeAbsoluteTargetsInsideTheFolder(t *testing.T) {
	root := t.TempDir()
	mustMkdirAll(t, filepath.Join(root, "src", "lib"))
	inFile := filepath.Join(root, "src", "lib", "api.ts")
	for name, tt := range map[string]struct{ in, want []string }{
		"file":          {[]string{inFile}, []string{"src/lib/api.ts"}},
		"folder":        {[]string{filepath.Join(root, "src")}, []string{"src"}},
		"the folder":    {[]string{root}, []string{"."}},
		"trailing sep":  {[]string{filepath.Join(root, "src") + string(filepath.Separator)}, []string{"src"}},
		"relative kept": {[]string{"src", inFile}, []string{"src", "src/lib/api.ts"}},
		"then scope":    {[]string{"src", "--paths", "--then", inFile, "--paths"}, []string{"src", "--paths", "--then", "src/lib/api.ts", "--paths"}},
		"flag values":   {[]string{"src", "--lines", "1", "20"}, []string{"src", "--lines", "1", "20"}},
		"after --":      {[]string{"--", inFile}, []string{"--", inFile}},
	} {
		got, err := relativizeAbsoluteTargets(tt.in, root)
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %q, %v; want %q", name, got, err, tt.want)
		}
	}
}

func TestRelativizeAbsoluteTargetsIgnoresLetterCaseOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("letter case matters outside Windows")
	}
	root := t.TempDir()
	got, err := relativizeAbsoluteTargets([]string{strings.ToUpper(filepath.Join(root, "README.md"))}, root)
	if err != nil || len(got) != 1 || !strings.EqualFold(got[0], "README.md") {
		t.Fatalf("got %q, %v", got, err)
	}
}

// Outside paths are refused in every mode, with the folder to run from: the
// project the path belongs to (nearest .git above it), and the target
// relative to that project.
func TestRelativizeAbsoluteTargetsRefusesOutsideWithTheCdThatWorks(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "catclip")
	other := filepath.Join(base, "catclip-old") // a look-alike name is not inside
	mustMkdirAll(t, root)
	mustMkdirAll(t, filepath.Join(other, ".git"))
	mustMkdirAll(t, filepath.Join(other, "src"))
	target := filepath.Join(other, "src", "login.go")
	if err := os.WriteFile(target, []byte("package src\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := relativizeAbsoluteTargets([]string{"README.md", "--then", target, "--headless"}, root)
	if err == nil {
		t.Fatal("a path outside the folder must be refused")
	}
	msg := err.Error()
	for _, want := range []string{"is outside this folder", "cd '" + other + "'", "catclip src/login.go"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
}

func mustMkdirAll(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}
