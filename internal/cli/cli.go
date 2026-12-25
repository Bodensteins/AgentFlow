package cli

import (
	"fmt"
	"os"

	"example.com/agentflow/internal/exitcode"
)

const usage = `用法：
  agentflow exec --workspace <目录> [选项] -- <命令> [参数...]
  agentflow --help

模板管理：
  agentflow template create <busybox|python>
  agentflow template list
  agentflow template remove <name>

OCI管理：
  agentflow prepare <config.json> <工作目录> <ro|rw>
  agentflow prepare <config.json> <工作目录> --policy <policy.json>
  agentflow run --bundle <目录> [--timeout 2s]

任务管理：
  agentflow task run --file <task.json> --workspace <目录> [--policy <policy.json>]

task run选项：
  --file          任务配置文件
  --workspace     任务共享工作目录
  --policy        任务执行策略文件

exec选项：
  --workspace     宿主机工作目录
  --template      指定运行环境模板（busybox、python）
  --rootfs        指定自定义Rootfs目录，不能与模板同时使用
  --policy        指定策略文件
  --timeout       执行超时时间，默认2s
  --cwd           容器工作目录，默认/work
  --env           环境变量KEY=VALUE，可重复指定
  --bundle-root   Bundle临时目录的创建位置
  --keep-bundle   执行结束后保留Bundle`

// RunCLI 负责命令分发
func RunCLI(args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		return exitcode.InvalidArgs
	}

	switch args[1] {
	case "-h", "--help", "help":
		fmt.Println(usage)
		return exitcode.Success

	case "task":
		return taskCommand(args[2:])

	case "exec":
		return execCommand(args[2:])

	case "prepare":
		return prepareCommand(args[2:])

	case "run":
		return runCommand(args[2:])

	case "template":
		return templateCommand(args[2:])

	default:
		fmt.Fprintf(
			os.Stderr,
			"未知命令 %q\n%s\n",
			args[1],
			usage,
		)
		return exitcode.InvalidArgs
	}
}
