package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"example.com/agentflow/internal/exitcode"
	"example.com/agentflow/internal/policy"
	"example.com/agentflow/internal/task"
)

// taskCommand 处理任务管理命令
func taskCommand(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "缺少task子命令")
		return exitcode.InvalidArgs
	}

	switch args[0] {
	case "run":
		return taskRunCommand(args[1:])

	case "-h", "--help", "help":
		fmt.Println(usage)
		return exitcode.Success

	default:
		fmt.Fprintln(os.Stderr, "未知task子命令:", args[0])
		return exitcode.InvalidArgs
	}
}

// taskRunCommand 解析并执行多步骤任务
func taskRunCommand(args []string) int {
	flags := flag.NewFlagSet("task run", flag.ContinueOnError)

	file := flags.String(
		"file", "", "任务配置文件",
	)

	workspace := flags.String(
		"workspace", "", "任务工作目录",
	)

	policyPath := flags.String(
		"policy", "", "执行策略文件",
	)

	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), usage)
	}

	// 1. 解析CLI参数
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return exitcode.Success
		}

		return exitcode.InvalidArgs
	}

	if *file == "" || *workspace == "" || flags.NArg() != 0 {
		flags.Usage()
		return exitcode.InvalidArgs
	}

	// 2. 读取任务配置
	spec, err := task.LoadSpec(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取任务配置失败", err)
		return exitcode.InvalidArgs
	}

	// 3. 初始化默认策略
	cfg := policy.Config{
		WorkspaceMode: "ro",
		Network:       "isolated",
	}

	// 4. 读取用户策略
	if *policyPath != "" {
		cfg, err = policy.Read(*policyPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取策略失败", err)
			return exitcode.InvalidArgs
		}
	}

	// 5. 创建任务对象和执行器
	t := task.NewTask(spec)
	executor := task.NewExecutor(*workspace, cfg)

	// 6. 监听用户中断信号
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	// 7. 执行任务
	result, err := executor.Execute(ctx, t)
	if err != nil {
		fmt.Fprintln(os.Stderr, "执行任务失败", err)
		return exitcode.RuntimeError
	}

	// 8. 输出任务结果
	return outputTaskResult(result)
}

// outputTaskResult 输出任务执行结果
func outputTaskResult(result task.TaskResult) int {
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "输出任务结果失败", err)
		return exitcode.RuntimeError
	}

	switch result.Status {
	case task.StatusSuccess:
		return exitcode.Success

	case task.StatusTimedOut:
		return exitcode.Timeout

	case task.StatusCancelled:
		return exitcode.Interrupted

	default:
		return exitcode.Failure
	}
}
