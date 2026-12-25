package main

import (
	"os"

	"example.com/agentflow/internal/cli"
)

func main() {
	os.Exit(cli.RunCLI(os.Args))
}
