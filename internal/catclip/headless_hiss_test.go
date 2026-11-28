package catclip

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tigreau/catclip/internal/discovery"
)

// Under --headless, --hiss prints the path instead of opening an editor, and
// --hiss-reset overwrites only with --yes (v0.7.17, user 2026-11-27). The
// config folder is a temp dir, so the real .hiss is never touched.
func TestHeadlessHissActions(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := discovery.GlobalHissPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	const mine = "# my own rule\nsecret-notes/\n"
	if err := os.WriteFile(path, []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if err := runEditHiss(hissConfig{Headless: true}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != path {
		t.Errorf("stdout = %q, want the path %q only", got, path)
	}
	if !strings.Contains(errOut.String(), "catclip --all-ignore-rules --headless") {
		t.Errorf("stderr should point to --all-ignore-rules:\n%s", errOut.String())
	}

	errOut.Reset()
	err := runResetHiss(hissConfig{Headless: true}, &errOut)
	if err == nil || !strings.Contains(err.Error(), "--headless can't ask first") || !strings.Contains(err.Error(), "catclip --hiss-reset --headless --yes") {
		t.Fatalf("without --yes: want the confirm error, got %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != mine {
		t.Fatalf("without --yes the file must stay unchanged, got %q", data)
	}

	errOut.Reset()
	if err := runResetHiss(hissConfig{Headless: true, Yes: true}, &errOut); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != discovery.DefaultHissContents {
		t.Fatal("with --yes the defaults must be written")
	}
	if !strings.Contains(errOut.String(), "Restored the default rules in") {
		t.Errorf("confirmation should name the file: %q", errOut.String())
	}
}
