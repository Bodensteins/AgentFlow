package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"example.com/agentflow/internal/exitcode"
	"example.com/agentflow/internal/oci"
	"example.com/agentflow/internal/policy"
	"example.com/agentflow/internal/runner"
)

const usage = `用法：
  agentflow prepare <config.json> <工作目录> <ro|rw>
  agentflow prepare <config.json> <工作目录> --policy <policy.json>
  agentflow run --bundle <目录> [--timeout 2s]
  agentflow --help`

func main() {
	os.Exit(runCLI(os.Args))
}

// runCLI 负责命令分发
func runCLI(args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		return exitcode.InvalidArgs
	}

	switch args[1] {
	case "-h", "--help", "help":
		fmt.Println(usage)
		return exitcode.Success

	case "prepare":
		return prepareCommand(args[2:])

	case "run":
		return runCommand(args[2:])

	default:
		fmt.Fprintf(os.Stderr, "未知命令 %q\n%s\n", args[1], usage)
		return exitcode.InvalidArgs
	}
}

// prepareCommand 解析prepare命令
func prepareCommand(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(usage)
		return exitcode.Success
	}

	var cfg policy.Config

	switch {
	case len(args) == 3 && (args[2] == "ro" || args[2] == "rw"):
		cfg = policy.Config{
			WorkspaceMode: args[2],
			Network:       "isolated",
		}

	case len(args) == 4 && args[2] == "--policy":
		var err error

		cfg, err = policy.Read(args[3])
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取策略失败", err)
			return exitcode.InvalidArgs
		}

	default:
		fmt.Fprintln(os.Stderr, usage)
		return exitcode.InvalidArgs
	}

	if err := oci.Prepare(args[0], args[1], cfg); err != nil {
		fmt.Fprintln(os.Stderr, "生成配置失败", err)
		return exitcode.Failure
	}

	return exitcode.Success
}

// runCommand 解析run命令
func runCommand(args []string) int {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)

	bundle := flags.String("bundle", "", "OCI Bundle目录")
	timeout := flags.Duration("timeout", 2*time.Second, "任务运行时限")

	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), usage)
	}

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return exitcode.Success
		}

		return exitcode.InvalidArgs
	}

	if *bundle == "" || *timeout <= 0 || flags.NArg() != 0 {
		flags.Usage()
		return exitcode.InvalidArgs
	}

	return runner.Run(*bundle, *timeout)
}
