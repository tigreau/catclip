package platform

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestIsBrokenPipeRecognisesAClosedReader(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	_, writeErr := w.Write([]byte("catclip 0.7.17\n"))
	w.Close()
	if writeErr == nil {
		t.Skip("this OS accepted the write")
	}
	if !IsBrokenPipe(writeErr) {
		t.Fatalf("a write to a closed pipe is a broken pipe: %#v", writeErr)
	}
	if IsBrokenPipe(&fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist}) || IsBrokenPipe(errors.New("other")) || IsBrokenPipe(nil) {
		t.Fatal("other errors are not broken pipes")
	}
}
