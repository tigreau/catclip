//go:build !windows

package platform

import "syscall"

func isBrokenPipeErrno(errno syscall.Errno) bool { return errno == syscall.EPIPE }
