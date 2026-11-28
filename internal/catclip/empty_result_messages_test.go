package catclip

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every empty result names its real cause (v0.7.17): the filter that removed
// the last files, or why the targets brought nothing.
func TestEmptyResultsNameTheirCause(t *testing.T) {
	project := setupTestProject(t, map[string]string{
		".gitignore":     "build/\n",
		"src/a.go":       "package a\n",
		"assets/a.png":   "\x89PNG\r\n\x1a\n\x00\x00\x00binary",
		"build/x.js":     "x\n",
		"out/build/y.js": "y\n",
	})
	if err := os.MkdirAll(filepath.Join(project, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		args       []string
		want, gone []string
	}{
		// The old bug: --only emptied it, not --contains.
		{[]string{".", "--only", "noth", "--contains", "nothing"},
			[]string{"--only 'noth' matched no file or folder.", "--paths"}, []string{"No file contains", "No text files found"}},
		{[]string{"src", "--only", "*.py"},
			[]string{"--only '*.py' matched no file."}, []string{"No text files found"}},
		{[]string{"empty"}, []string{"'empty' has no files, not even ignored ones."}, []string{"Possible causes"}},
		// An exactly named binary-only folder has its own target message.
		{[]string{"assets"}, []string{"Warning: 'assets' has only binary files.", "catclip assets -wb"}, []string{"Possible causes", "No files found"}},
		// Naming an ignored folder includes it; a folder holding only ignored
		// content is "everything ignored".
		{[]string{"out"}, []string{"Everything in 'out' is ignored.", "catclip out -ni", "catclip --all-ignore-rules"}, []string{"Possible causes"}},
	} {
		cfg := parseInProject(t, project, append(append([]string(nil), tt.args...), "--paths", "--headless"))
		var out, errOut bytes.Buffer
		_ = run(cfg, &out, &errOut)
		got := errOut.String()
		for _, want := range tt.want {
			if !strings.Contains(got, want) {
				t.Errorf("%v: missing %q in:\n%s", tt.args, want, got)
			}
		}
		for _, gone := range tt.gone {
			if strings.Contains(got, gone) {
				t.Errorf("%v: %q must not appear:\n%s", tt.args, gone, got)
			}
		}
	}
}
