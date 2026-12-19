package runner

import (
	"context"
	"errors"
	"os/exec"

	"example.com/agentflow/internal/exitcode"
)

// resolveExitCode 根据任务执行结果确定CLI退出码
func resolveExitCode(
	runErr error,
	ctxErr error,
	cleanupErr error,
	workloadStarted bool,
) int {

	if cleanupErr != nil {
		return exitcode.RuntimeError
	}

	if runErr == nil {
		return exitcode.Success
	}

	if errors.Is(ctxErr, context.DeadlineExceeded) {
		return exitcode.Timeout
	}

	if errors.Is(ctxErr, context.Canceled) {
		return exitcode.Interrupted
	}

	if !workloadStarted {
		return exitcode.RuntimeError
	}

	var exitErr *exec.ExitError

	if errors.As(runErr, &exitErr) && exitErr.ExitCode() >= 0 {
		return exitErr.ExitCode()
	}

	return exitcode.Failure
}
