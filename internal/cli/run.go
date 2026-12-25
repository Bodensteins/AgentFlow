package cli

import (
	"context"
	"flag"
	"fmt"
	"time"

	"example.com/agentflow/internal/exitcode"
	"example.com/agentflow/internal/runner"
)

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

	result, err := runner.Run(
		context.Background(),
		*bundle,
		*timeout,
	)

	return outputRunResult(result, err)
}
