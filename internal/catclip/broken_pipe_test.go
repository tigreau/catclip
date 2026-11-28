package catclip

import (
	"io/fs"
	"os"
	"syscall"
	"testing"
)

// Only a closed reader of catclip's own stdout is quiet; a broken pipe to a
// clipboard tool is a failed copy and must still be reported.
func TestOnlyStdoutBrokenPipesAreQuiet(t *testing.T) {
	stdout := &fs.PathError{Op: "write", Path: os.Stdout.Name(), Err: syscall.EPIPE}
	if !isStdoutBrokenPipe(stdout) {
		t.Fatal("a closed reader of stdout should be quiet")
	}
	for name, err := range map[string]error{
		"clipboard pipe": &fs.PathError{Op: "write", Path: "|1", Err: syscall.EPIPE},
		"stdout, other":  &fs.PathError{Op: "write", Path: os.Stdout.Name(), Err: syscall.ENOSPC},
		"stdout read":    &fs.PathError{Op: "read", Path: os.Stdout.Name(), Err: syscall.EPIPE},
		"plain EPIPE":    syscall.EPIPE,
	} {
		if isStdoutBrokenPipe(err) {
			t.Errorf("%s must still be reported", name)
		}
	}
}
