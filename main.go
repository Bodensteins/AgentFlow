package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"example.com/agentflow/internal/oci"
	"example.com/agentflow/internal/policy"
	"example.com/agentflow/internal/runner"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: ./agentflow run <command>")
		os.Exit(1)
	}

	// agentflow的prepare命令，挂载目录并生成config.json配置
	if os.Args[1] == "prepare" {
		var cfg policy.Config
		switch {
		// 没有传入policy.json，参数直接指定
		case len(os.Args) == 5:
			cfg = policy.Config{
				WorkspaceMode: os.Args[4],
				Network:       "isolated",
			}
		// 接受policy.json文件
		case len(os.Args) == 6 && os.Args[4] == "--policy":
			var err error
			cfg, err = policy.Read(os.Args[5])
			if err != nil {
				fmt.Fprintln(os.Stderr, "读取策略失败", err)
				os.Exit(2)
			}
		default:
			fmt.Fprintln(os.Stderr, "用法：./agentflow prepare <config.json> <工作目录> <ro|rw>")
			fmt.Fprintln(os.Stderr, "  或：./agentflow prepare <config.json> <工作目录> --policy <policy.json>")
			os.Exit(2)
		}

		if err := oci.PrepareWorkspace(
			os.Args[2],
			os.Args[3],
			cfg.WorkspaceMode,
			cfg.Network,
		); err != nil {
			fmt.Fprintln(os.Stderr, "生成配置失败", err)
			os.Exit(1)
		}
		return
	}

	// agentflow的run命令，运行容器任务
	if os.Args[1] == "run" {
		flags := flag.NewFlagSet("run", flag.ExitOnError)
		bundle := flags.String("bundle", "", "OCI Bundle 目录")
		timeout := flags.Duration("timeout", 2*time.Second, "任务运行时限")
		flags.Parse(os.Args[2:])

		if *bundle == "" || *timeout <= 0 || flags.NArg() != 0 {
			fmt.Fprintln(os.Stderr, "用法：./agentflow run --bundle <目录> [--timeout 2s]")
			os.Exit(2)
		}

		os.Exit(runner.Run(*bundle, *timeout))

	}
}
