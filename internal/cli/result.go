package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"example.com/agentflow/internal/exitcode"
	"example.com/agentflow/internal/runner"
)

// outputRunResult 输出沙箱执行结果并返回CLI退出码
func outputRunResult(result runner.Result, err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, "运行时错误", err)
		return exitcode.RuntimeError
	}

	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "输出JSON失败", err)
		return exitcode.RuntimeError
	}

	return result.CLIExitCode
}
