package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"time"
)

func Run(bundle string, timeout time.Duration) int {
	// 从创建stateDir开始，到返回退出码结束
	// 创建容器临时状态目录
	stateDir, err := os.MkdirTemp("", "agentflow-runc-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "创建状态目录失败", err)
		return 125
	}

	// 复用temp生成的目录随机后缀作为容器ID
	containerID := filepath.Base(stateDir)

	// runc组装用户输入的命令

	// 使用signal.NotifyContext接收中断信号，如Ctrl C
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt)
	// 退出时解除信号监听
	defer stopSignals()
	// 超时中断
	ctx, cancel := context.WithTimeout(signalCtx, timeout)
	//fmt.Println(*bundle)
	// runc --root stateDir run --keep --pid-file "xxx" --bundle "xxx" learning-timeout
	pidFile := filepath.Join(stateDir, "init.pid")
	cmd := exec.CommandContext(
		ctx,
		"runc",
		"--systemd-cgroup",
		"--root", stateDir,
		"run",
		"--keep",
		"--pid-file", pidFile,
		"--bundle", bundle,
		containerID,
	)

	// 将命令的输出存至缓冲区
	var stdout, stderr CappedOutput
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	cmd.WaitDelay = time.Second // 管道等待的上限1秒
	statsCh := make(chan *ResourceStats, 1)
	// 创建资源监控协程
	go func() {
		statsCh <- monitorResources(ctx, pidFile)
	}()
	// 执行用户命令
	err = cmd.Run()
	ctxErr := ctx.Err()
	timedOut := err != nil && ctxErr == context.DeadlineExceeded
	cancelled := err != nil && ctxErr == context.Canceled
	cancel()

	// 从channel接收资源统计结果
	// 必须放在cancel()之后，否则会死锁
	stats := <-statsCh

	// 检查容器初始主进程pid是否存在
	_, pidErr := os.Stat(pidFile)
	workloadStarted := pidErr == nil

	// runc --root stateDir delete force, containerID
	// runc自动运行清理容器的过程
	// delete --force删除所有状态内容
	cleanupCtx, cancelCleanup := context.WithTimeout(context.Background(), 12*time.Second)
	output, cleanupErr := exec.CommandContext(
		cleanupCtx,
		"runc",
		"--systemd-cgroup",
		"--root", stateDir,
		"delete",
		"--force",
		containerID,
	).CombinedOutput()
	cancelCleanup()

	if cleanupErr != nil {
		fmt.Fprintf(os.Stderr, "清理容器失败（%s）：%v\n%s", stateDir, cleanupErr, output)
		return 125
	}

	if err := os.Remove(pidFile); err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "删除 PID 文件失败", err)
		return 125
	}

	if removeErr := os.Remove(stateDir); removeErr != nil {
		fmt.Fprintln(os.Stderr, "删除状态目录失败", removeErr)
		return 125
	}

	// 先把结束码存下来
	code := 0
	if err != nil {
		code = 1
		if timedOut {
			code = 124
		} else if cancelled {
			code = 130
		} else if !workloadStarted {
			code = 125
			if stderr.String() == "" {
				fmt.Fprintln(&stderr, "容器启动失败", err)
			}
		} else if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() >= 0 {
			code = exitErr.ExitCode()
		} else {
			fmt.Fprintln(&stderr, "执行失败", err)
		}
	}

	// 保存结束码、超时判断、输出流、错误流以及资源统计信息至map
	result := map[string]any{
		"cli_exit_code":    code,
		"timed_out":        timedOut,
		"cancelled":        cancelled,
		"workload_started": workloadStarted,
		"stdout":           stdout.String(),
		"stderr":           stderr.String(),
		"stdout_truncated": stdout.Truncated(),
		"stderr_truncated": stderr.Truncated(),
		"resources":        stats,
	}

	// 将输出信息转为json
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "输出 JSON 失败", err)
		return 125
	}

	return code
}
