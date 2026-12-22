package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"time"

	"example.com/agentflow/internal/exitcode"
	"example.com/agentflow/internal/oci"
	"golang.org/x/sys/unix"
)

// 从创建容器开始，到返回退出码结束
func Run(bundle string, timeout time.Duration) int {
	// 0. 读取资源采样模式
	samplingMode, err := oci.ReadSamplingMode(bundle)
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取采样模式失败", err)
		return exitcode.RuntimeError
	}

	// 1. 启用Subreaper
	if err := enableSubreaper(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitcode.RuntimeError
	}

	// 2. 创建容器
	container, err := NewContainer(bundle)
	if err != nil {
		fmt.Fprintln(os.Stderr, "初始化容器失败", err)
		return exitcode.RuntimeError
	}

	// 3. 创建信号和超时Context
	// runc组装用户输入的命令
	// 使用signal.NotifyContext接收中断信号，如Ctrl C
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt)
	// 退出时解除信号监听
	defer stopSignals()
	// 超时中断
	ctx, cancel := context.WithTimeout(signalCtx, timeout)
	defer cancel()

	// 4. 创建输出缓冲区和管道
	var stdout, stderr CappedOutput
	// 标准输出管道
	stdoutPipe, err := newOutputPipe(&stdout)
	if err != nil {
		os.Remove(container.StateDir)
		fmt.Fprintln(os.Stderr, "创建stdout管道失败", err)
		return exitcode.RuntimeError
	}
	// 标准错误管道
	stderrPipe, err := newOutputPipe(&stderr)
	if err != nil {
		// 记得关掉标准输出管道
		stdoutPipe.writer.Close()
		stdoutPipe.wait()
		os.Remove(container.StateDir)
		fmt.Fprintln(os.Stderr, "创建stderr管道失败", err)
		return exitcode.RuntimeError
	}

	// 5. 执行容器生命周期
	var exit ProcessExit
	var stats *ResourceStats
	var cgErr error
	workloadStarted := false

	//创建容器
	runErr := container.Create(ctx, stdoutPipe, stderrPipe)

	if runErr == nil { // 创建时没有发生错误
		// 容器创建完成，提前获取Cgroup路径
		var cg string
		cg, cgErr = container.CgroupPath()
		var stopMonitor context.CancelFunc
		var statsCh chan *ResourceStats

		// 只有periodic模式下才会周期性采样
		if cgErr == nil && samplingMode == "periodic" {
			// 资源监控使用独立Context
			var monitorCtx context.Context
			monitorCtx, stopMonitor = context.WithCancel(
				context.Background(),
			)
			statsCh = make(chan *ResourceStats, 1)
			go func() {
				statsCh <- monitorResources(monitorCtx, cg)
			}()
		}

		// 启动用户程序
		runErr = container.Start(ctx)

		if runErr == nil { // 启动时没有错误
			workloadStarted = true
			// 等待容器退出、超时或取消
			exit, runErr = container.Wait(ctx)
		}

		// 停止资源监控并获取最终统计
		// 分两种模式，由stopMonitor是否为空判断
		if stopMonitor != nil {
			stopMonitor()
			stats = <-statsCh
		} else if cgErr == nil && workloadStarted {
			// final模式下存在采样和cgroup回收竞争的问题
			// cgroup可能在采样前就被回收，导致无法采样
			var snapshot ResourceStats
			snapshot, cgErr = readResourceStats(cg)

			if cgErr == nil {
				snapshot.SampleStage = "on_stop"
				stats = &snapshot
			}

		}
	}

	// 创建或启动阶段也可能发生超时
	if runErr != nil && !workloadStarted && ctx.Err() != nil {
		runErr = ctx.Err()
	}

	// 6. 清理容器
	cleanupErr := container.Cleanup()

	// 7. 等待输出复制完成
	stdoutErr := stdoutPipe.wait()
	stderrErr := stderrPipe.wait()

	if runErr == nil {
		runErr = errors.Join(stdoutErr, stderrErr)
	}

	// 8. 解析执行状态
	timedOut := errors.Is( // 超时
		runErr,
		context.DeadlineExceeded,
	)

	cancelled := errors.Is( // 主动取消
		runErr,
		context.Canceled,
	)

	code := resolveCLIExitCode( // 解析退出码
		exit,
		runErr,
		cleanupErr,
	)

	// 解析任务状态与失败原因
	status, failureReason := resolveStatus(
		exit,
		runErr,
		cleanupErr,
		workloadStarted,
		stats,
	)

	if runErr != nil &&
		!timedOut &&
		!cancelled &&
		stderr.String() == "" {
		fmt.Fprintln(&stderr, runErr)
	}

	// 9. 组装执行结果
	result := map[string]any{
		"status":             status,
		"cli_exit_code":      code,
		"workload_exit_code": nil,
		"timed_out":          timedOut,
		"cancelled":          cancelled,
		"workload_started":   workloadStarted,
		"stdout":             stdout.String(),
		"stderr":             stderr.String(),
		"stdout_truncated":   stdout.Truncated(),
		"stderr_truncated":   stderr.Truncated(),
		"resources":          stats,
		"sampling_mode":      samplingMode,
	}

	// 容器进程退出码
	if exit.Valid {
		result["workload_exit_code"] = exit.ExitCode()
	}

	// 失败原因
	if failureReason != "" {
		result["failure_reason"] = failureReason
	}

	// 进程终止信号
	if exit.Valid && exit.Status.Signaled() {
		result["signal"] = unix.SignalName(
			exit.Status.Signal(),
		)
	}

	if cleanupErr != nil {
		result["cleanup_error"] = cleanupErr.Error()
	}

	if cgErr != nil {
		result["resource_error"] = cgErr.Error()
	}

	// 10. 输出JSON
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "输出JSON失败", err)
		return exitcode.RuntimeError
	}

	return code
}
