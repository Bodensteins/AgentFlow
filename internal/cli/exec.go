package cli

import (
	"flag"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"example.com/agentflow/internal/bundle"
	"example.com/agentflow/internal/exitcode"
	"example.com/agentflow/internal/policy"
	"example.com/agentflow/internal/runner"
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

	// 6. 创建临时Bundle
	b, err := bundle.New(*bundleRoot)
	if err != nil {
		fmt.Fprintln(os.Stderr, "创建Bundle失败", err)
		return exitcode.RuntimeError
	}

	// 7. 根据用户配置决定是否保留Bundle
	if *keepBundle {
		fmt.Fprintln(os.Stderr, "Bundle目录:", b.Dir())
	} else {
		defer func() {
			if err := b.Cleanup(); err != nil {
				fmt.Fprintln(os.Stderr, "清理Bundle失败", err)
			}
		}()
	}

	// 8. 构建BusyBox Rootfs
	if err := b.PrepareRootfs(rootfsPath); err != nil {
		fmt.Fprintln(os.Stderr, "准备Rootfs失败", err)
		return exitcode.RuntimeError
	}

	// 9. 自动生成OCI配置并应用Policy
	// 构建容器进程参数
	opts := bundle.ProcessOptions{
		Args: command,
		Cwd:  *cwd,
		Env:  env,
	}

	// 自动生成OCI配置并应用Policy
	if err := b.BuildConfig(*workspace, opts, cfg); err != nil {
		fmt.Fprintln(os.Stderr, "生成OCI配置失败", err)
		return exitcode.RuntimeError
	}

	// 10. 执行容器任务
	return runner.Run(b.Dir(), *timeout)
}
