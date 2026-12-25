package runner

import (
	"context"
	"errors"

	"example.com/agentflow/internal/exitcode"
	"golang.org/x/sys/unix"
)

func resolveStatus(
	exit ProcessExit,
	runErr error,
	cleanupErr error,
	workloadStarted bool,
	stats *ResourceStats,
) (string, string) {

	// 容器清理失败
	if cleanupErr != nil {
		return "runtime_error", "cleanup_error"
	}

	// 任务超时
	if errors.Is(runErr, context.DeadlineExceeded) {
		return "timed_out", "timeout"
	}

	// 用户主动取消
	if errors.Is(runErr, context.Canceled) {
		return "cancelled", "cancelled"
	}

	// 容器启动失败
	if !workloadStarted {
		return "runtime_error", "startup_error"
	}

	// 运行时执行失败
	if runErr != nil || !exit.Valid {
		return "runtime_error", "execution_error"
	}

	// 被信号终止
	if exit.Status.Signaled() {
		if exit.Status.Signal() == unix.SIGKILL &&
			stats != nil &&
			stats.OOMKills > 0 {
			return "failed", "possible_oom"
		}

		return "failed", "signal"
	}

	// 非零退出码
	if exit.ExitCode() != exitcode.Success {
		return "failed", "nonzero_exit"
	}

	return "success", ""
}
