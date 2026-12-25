package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"example.com/agentflow/internal/bundle"
	"example.com/agentflow/internal/exitcode"
	"example.com/agentflow/internal/policy"
	"example.com/agentflow/internal/sandbox"
)

// execCommand 自动构建Bundle并执行用户任务
func execCommand(args []string) int {
	// 1. 定义命令行参数
	flags := flag.NewFlagSet("exec", flag.ContinueOnError)

	workspace := flags.String(
		"workspace", "", "宿主机工作目录",
	)

	policyPath := flags.String(
		"policy", "", "执行策略文件",
	)

	timeout := flags.Duration(
		"timeout", 2*time.Second, "任务运行时限",
	)

	bundleRoot := flags.String(
		"bundle-root", "", "Bundle临时存储根目录",
	)

	keepBundle := flags.Bool(
		"keep-bundle", false, "执行结束后保留Bundle",
	)

	rootfs := flags.String(
		"rootfs",
		"",
		"使用已有的Rootfs目录",
	)

	template := flags.String(
		"template",
		"",
		"指定运行环境模板",
	)

	// 配置环境变量和工作目录
	cwd := flags.String(
		"cwd", "/work", "容器工作目录",
	)

	env := make(map[string]string)

	flags.Func("env", "环境变量 KEY=VALUE，可重复指定",
		func(value string) error {
			key, val, ok := strings.Cut(value, "=")

			if !ok || key == "" {
				return fmt.Errorf("无效的环境变量: %s", value)
			}

			env[key] = val

			return nil
		},
	)

	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), usage)
	}

	// 2. 解析命令行参数
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return exitcode.Success
		}
		return exitcode.InvalidArgs
	}

	// template和rootfs互斥
	if *template != "" && *rootfs != "" {
		fmt.Fprintln(os.Stderr, "--template和--rootfs不能同时使用")
		return exitcode.InvalidArgs
	}

	// 确定实际使用的Rootfs路径
	rootfsPath := *rootfs

	if *template != "" {
		templatePath, err := bundle.TemplateRootfs(*template)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitcode.InvalidArgs
		}

		rootfsPath = templatePath
	}

	// 检查工作目录是否合法
	if !path.IsAbs(*cwd) {
		fmt.Fprintln(os.Stderr, "容器工作目录必须是绝对路径")
		return exitcode.InvalidArgs
	}

	// 3. 获取用户执行命令
	command := flags.Args()

	if *workspace == "" || *timeout <= 0 || len(command) == 0 {
		flags.Usage()
		return exitcode.InvalidArgs
	}

	// 4. 初始化默认策略
	cfg := policy.Config{
		WorkspaceMode: "ro",
		Network:       "isolated",
	}

	// 5. 读取自定义策略
	if *policyPath != "" {
		var err error

		cfg, err = policy.Read(*policyPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取策略失败", err)
			return exitcode.InvalidArgs
		}
	}

	// 6. 构建沙箱执行请求
	req := sandbox.Request{
		Workspace:  *workspace,
		Rootfs:     rootfsPath,
		Args:       command,
		Cwd:        *cwd,
		Env:        env,
		Policy:     cfg,
		Timeout:    *timeout,
		BundleRoot: *bundleRoot,
		KeepBundle: *keepBundle,
	}

	// 7. 执行沙箱任务
	execution, err := sandbox.Execute(
		context.Background(),
		req,
	)

	// 8. 输出Bundle管理信息
	if execution.KeptBundle != "" {
		fmt.Fprintln(os.Stderr, "Bundle目录:", execution.KeptBundle)
	}

	if execution.CleanupError != nil {
		fmt.Fprintln(os.Stderr, "清理Bundle失败", execution.CleanupError)
	}

	// 9. 输出执行结果
	return outputRunResult(execution.Result, err)
}
