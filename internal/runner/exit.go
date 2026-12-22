package runner

import (
	"context"
	"errors"

	"example.com/agentflow/internal/exitcode"
)

// ExitCode 将Linux进程退出状态转换为退出码
func (e ProcessExit) ExitCode() int {
	if e.Status.Exited() {
		return e.Status.ExitStatus()
	}

	if e.Status.Signaled() {
		return 128 + int(e.Status.Signal())
	}

	return exitcode.Failure
}

// resolveCLIExitCode 确定AgentFlow最终退出码
func resolveCLIExitCode(
	exit ProcessExit,
	runErr error,
	cleanupErr error,
) int {

	if cleanupErr != nil {
		return exitcode.RuntimeError
	}

	if errors.Is(runErr, context.DeadlineExceeded) {
		return exitcode.Timeout
	}

	if errors.Is(runErr, context.Canceled) {
		return exitcode.Interrupted
	}

	if runErr != nil {
		return exitcode.RuntimeError
	}

	return exit.ExitCode()
}
