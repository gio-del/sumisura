package generation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// The time limits of the local processes Render and the quality checks run.
// Both finish in seconds; a process still running at its limit is stuck, and
// nothing else would end the request waiting on it, since the render route
// has no deadline and the server no response timeout (ADR-0021). Variables
// so tests can shorten them.
var (
	typstTimeout     = 60 * time.Second
	pdftotextTimeout = 30 * time.Second
)

// processWaitDelay bounds the wait for a killed process's output pipes,
// which a child of its own could still be holding open.
const processWaitDelay = 2 * time.Second

// runProcess runs name, killing it when ctx is cancelled or after limit,
// and returns its stdout and stderr. The error says which of the two
// stopped it.
func runProcess(ctx context.Context, limit time.Duration, name string, args ...string) (stdout, stderr []byte, err error) {
	runCtx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	cmd := exec.CommandContext(runCtx, name, args...)
	cmd.WaitDelay = processWaitDelay
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut

	err = cmd.Run()
	switch {
	case err == nil:
	case ctx.Err() != nil:
		err = fmt.Errorf("%s was stopped: %w", name, ctx.Err())
	case errors.Is(runCtx.Err(), context.DeadlineExceeded):
		err = fmt.Errorf("%s did not finish within %s and was stopped: %w", name, limit, context.DeadlineExceeded)
	}
	return out.Bytes(), errOut.Bytes(), err
}
