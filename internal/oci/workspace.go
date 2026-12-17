package oci

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"example.com/agentflow/internal/policy"
)

// Prepare 实现prepare命令，管理宿主目录的容器挂载及policy
func Prepare(configPath, workspace string, cfg policy.Config) error {
	mode := cfg.WorkspaceMode
	network := cfg.Network

	if mode != "ro" && mode != "rw" {
		return fmt.Errorf("工作区模式必须是 ro 或 rw")
	}

	// 宿主机workspace绝对路径
	source, err := filepath.Abs(workspace)
	if err != nil {
		return err
	}

	// 读config.json配置
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	//将config.json的数据反序列化存入map
	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}

	// 读mount配置
	mounts, ok := config["mounts"].([]any)
	if !ok {
		return fmt.Errorf("模板缺少 mounts 数组")
	}

	// 检查是否已挂载
	for _, entry := range mounts {
		if mount, ok := entry.(map[string]any); ok && mount["destination"] == "/work" {
			return fmt.Errorf("模板已经挂载了 /work")
		}
	}

	// 挂载配置
	config["mounts"] = append(mounts, map[string]any{
		"source":      source,
		"destination": "/work",
		"type":        "none",
		"options":     []string{"bind", mode},
	})

	// 添加网络配置
	if err := applyNetwork(config, network); err != nil {
		return err
	}

	linux, ok := config["linux"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少 linux 配置")
	}
	// 添加资源限制
	if err := applyResources(linux, cfg.Resources); err != nil {
		return err
	}

	return json.NewEncoder(os.Stdout).Encode(config)
}
