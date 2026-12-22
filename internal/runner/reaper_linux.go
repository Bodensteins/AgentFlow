package runner

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

// ProcessExit 先保留linux内核提供的原始退出状态和资源统计，后续再转为Json
type ProcessExit struct {
	Status unix.WaitStatus
	Usage  unix.Rusage
	Valid  bool
}

// enableSubreaper 将当前进程设置为后代进程的收养者
func enableSubreaper() error {
	// prctl: Process Control，用于设置或获取当前进程的某些属性
	err := unix.Prctl(
		unix.PR_SET_CHILD_SUBREAPER,
		1,
		0,
		0,
		0,
	)

	if err != nil {
		return fmt.Errorf("启用Subreaper失败: %w", err)
	}

	return nil
}

// waitProcess 等待指定子进程退出并回收
func waitProcess(pid int) (ProcessExit, error) {
	var result ProcessExit

	if pid <= 0 {
		return result, fmt.Errorf("无效的容器PID: %d", pid)
	}

	for {
		// wait4的options==0，阻塞调用，for循环不会占用CPU
		// 目前还是单任务CLI，暂时不监听SIGCHLD信号
		_, err := unix.Wait4(
			pid,
			&result.Status,
			0,
			&result.Usage,
		)

		if errors.Is(err, unix.EINTR) {
			continue
		}

		if err != nil {
			return result, fmt.Errorf(
				"等待进程%d失败: %w",
				pid,
				err,
			)
		}

		result.Valid = true
		return result, nil
	}
}
