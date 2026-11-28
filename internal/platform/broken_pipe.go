package platform

import (
	"errors"
	"syscall"
)

// IsBrokenPipe reports whether err is a write to a pipe whose reader has
// gone. Callers decide which pipes that is harmless for (see
// isStdoutBrokenPipe: only catclip's own stdout).
//
// Where it happens: on macOS and Linux a closed stdout ends a Go program
// with SIGPIPE, silently, before any error is returned. On Windows the write
// fails with ERROR_NO_DATA ("The pipe is being closed") or ERROR_BROKEN_PIPE
// instead. Seen in Git Bash (`catclip --version | head -1`, v0.7.16).
// PowerShell's `Select-Object -First 1` never shows it: PowerShell stops
// catclip itself (exit code -1) before the pipe closes (checked 2026-11-24).
func IsBrokenPipe(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.EPIPE) {
		return true
	}
	var errno syscall.Errno
	return errors.As(err, &errno) && isBrokenPipeErrno(errno)
}
