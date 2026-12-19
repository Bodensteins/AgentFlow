package oci

import (
	"fmt"
	"path/filepath"
)

// applyWorkspace 将宿主机工作目录挂载到容器的/work
func applyWorkspace(config map[string]any, workspace, mode string) error {
	if mode != "ro" && mode != "rw" {
		return fmt.Errorf("工作区模式必须是ro或rw")
	}

	// 获取宿主机工作目录绝对路径
	source, err := filepath.Abs(workspace)
	if err != nil {
		return err
	}

	// 获取已有挂载配置
	mounts, ok := config["mounts"].([]any)
	if !ok {
		return fmt.Errorf("模板缺少mounts数组")
	}

	// 检查/work是否已经挂载
	for _, entry := range mounts {
		if mount, ok := entry.(map[string]any); ok && mount["destination"] == "/work" {
			return fmt.Errorf("模板已经挂载了/work")
		}
	}

	// 添加Bind Mount
	config["mounts"] = append(mounts, map[string]any{
		"source":      source,
		"destination": "/work",
		"type":        "none",
		"options":     []string{"bind", mode},
	})

	return nil
}
