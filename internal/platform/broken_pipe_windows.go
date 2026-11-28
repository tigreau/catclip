package platform

import "syscall"

const (
	errorBrokenPipe syscall.Errno = 109 // ERROR_BROKEN_PIPE
	errorNoData     syscall.Errno = 232 // ERROR_NO_DATA: "The pipe is being closed."
)

func isBrokenPipeErrno(errno syscall.Errno) bool {
	return errno == errorBrokenPipe || errno == errorNoData
}
