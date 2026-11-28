package search

import (
	"bufio"
	"context"
	"os/exec"
	"time"
)

// AnyFile reports whether rg lists at least one file under opts.Paths with
// the same ignore rules as discovery (ripgrepFileArgs). It stops rg at the
// first file, so the answer costs milliseconds even in folders with 100,000
// ignored files; it is meant for error paths that only need "is there
// anything?" (v0.7.17). A timeout guards against a hung rg.
func AnyFile(workingDir string, opts RipgrepFileOptions) (bool, error) {
	bin, ok := RipgrepBinary()
	if !ok {
		return false, errRipgrepUnavailable
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, ripgrepFileArgs(opts, false)...)
	cmd.Dir = workingDir
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return false, err
	}
	if err := cmd.Start(); err != nil {
		return false, err
	}
	found := false
	reader := bufio.NewReader(stdout)
	if _, err := reader.ReadByte(); err == nil {
		found = true
	}
	cancel() // stop rg at the first file; its exit error is expected then
	_ = cmd.Wait()
	return found, nil
}
