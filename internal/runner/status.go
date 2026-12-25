package runner

import (
	"context"
	"errors"

	"example.com/agentflow/internal/exitcode"
	"golang.org/x/sys/unix"
)

type Status string

const (
	StatusSuccess      Status = "success"
	StatusFailed       Status = "failed"
	StatusTimedOut     Status = "timed_out"
	StatusCancelled    Status = "cancelled"
	StatusRuntimeError Status = "runtime_error"
)

func resolveStatus(
	exit ProcessExit,
	runErr error,
	cleanupErr error,
	workloadStarted bool,
	stats *ResourceStats,
) (Status, string) {

	// 容器清理失败
	if cleanupErr != nil {
		return StatusRuntimeError, "cleanup_error"
	}

	// 任务超时
	if errors.Is(runErr, context.DeadlineExceeded) {
		return StatusTimedOut, "timeout"
	}

	// 用户主动取消
	if errors.Is(runErr, context.Canceled) {
		return StatusCancelled, "cancelled"
	}

	// 容器启动失败
	if !workloadStarted {
		return StatusRuntimeError, "startup_error"
	}

	// 运行时执行失败
	if runErr != nil || !exit.Valid {
		return StatusRuntimeError, "execution_error"
	}

	// 被信号终止
	if exit.Status.Signaled() {
		if exit.Status.Signal() == unix.SIGKILL &&
			stats != nil &&
			stats.OOMKills > 0 {
			return StatusFailed, "possible_oom"
		}

		return StatusFailed, "signal"
	}

	// 非零退出码
	if exit.ExitCode() != exitcode.Success {
		return StatusFailed, "nonzero_exit"
	}

	return StatusSuccess, ""
}
