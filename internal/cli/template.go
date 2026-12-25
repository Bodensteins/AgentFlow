package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"example.com/agentflow/internal/bundle"
	"example.com/agentflow/internal/exitcode"
)

// agentflow bundle模板相关命令
func templateCommand(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "缺少template子命令")
		return exitcode.InvalidArgs
	}

	switch args[0] {
	case "create":
		return createTemplateCommand(args)

	case "list":
		return listTemplateCommand(args)

	case "remove":
		return removeTemplateCommand(args)

	default:
		fmt.Fprintln(os.Stderr, "未知template子命令:", args[0])
		return exitcode.InvalidArgs
	}
}

// createTemplateCommand创建模板
func createTemplateCommand(args []string) int {
	if len(args) != 2 || args[0] != "create" {
		fmt.Fprintln(os.Stderr,
			"用法: agentflow template create <busybox|python>")
		return exitcode.InvalidArgs
	}

	name := args[1]

	rootfs, err := bundle.TemplateRootfs(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitcode.InvalidArgs
	}

	switch name {
	case "busybox":
		err = bundle.CreateBusyBoxTemplate(rootfs)

	case "python":
		err = bundle.CreatePythonTemplate(rootfs)

	default:
		fmt.Fprintln(os.Stderr, "不支持的模板类型", name)
		return exitcode.InvalidArgs
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "创建模板失败", err)
		return exitcode.RuntimeError
	}

	fmt.Println("模板创建成功:", name)
	fmt.Println("Rootfs:", rootfs)

	return exitcode.Success
}

// listTemplateCommand列出现有模板信息
func listTemplateCommand(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "用法: agentflow template list")
		return exitcode.InvalidArgs
	}

	templates, err := bundle.ListTemplates()
	if err != nil {
		fmt.Fprintln(os.Stderr, "获取模板列表失败", err)
		return exitcode.RuntimeError
	}

	if len(templates) == 0 {
		fmt.Println("暂无模板")
		return exitcode.Success
	}

	w := tabwriter.NewWriter(
		os.Stdout, 0, 0, 4, ' ', 0,
	)

	fmt.Fprintln(w, "NAME\tSIZE\tROOTFS")

	for _, t := range templates {
		fmt.Fprintf(
			w,
			"%s\t%.2f MiB\t%s\n",
			t.Name,
			float64(t.SizeBytes)/(1024*1024),
			t.Rootfs,
		)
	}

	w.Flush()

	return exitcode.Success
}

// removeTemplateCommand删除模板
func removeTemplateCommand(args []string) int {
	if len(args) != 2 {
		fmt.Fprintln(os.Stderr,
			"用法: agentflow template remove <name>")
		return exitcode.InvalidArgs
	}

	name := args[1]

	if err := bundle.RemoveTemplate(name); err != nil {
		fmt.Fprintln(os.Stderr, "删除模板失败", err)
		return exitcode.RuntimeError
	}

	fmt.Println("模板删除成功:", name)
	return exitcode.Success
}
