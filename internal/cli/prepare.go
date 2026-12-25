package cli

import (
	"fmt"
	"os"

	"example.com/agentflow/internal/exitcode"
	"example.com/agentflow/internal/oci"
	"example.com/agentflow/internal/policy"
)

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
