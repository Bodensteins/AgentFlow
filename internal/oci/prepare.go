package oci

import (
	"encoding/json"
	"fmt"
	"os"

	"example.com/agentflow/internal/policy"
)

// Prepare 根据执行策略生成OCI配置
func Prepare(configPath, workspace string, cfg policy.Config) error {
	// 读取OCI配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	// JSON反序列化
	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}

	// 获取Linux配置
	linux, ok := config["linux"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少linux配置")
	}

	// 工作目录挂载
	if err := applyWorkspace(config, workspace, cfg.WorkspaceMode); err != nil {
		return err
	}

	// 网络隔离
	if err := applyNetwork(linux, cfg.Network); err != nil {
		return err
	}

	// 资源限制
	if err := applyResources(linux, cfg.Resources); err != nil {
		return err
	}

	// 安全策略
	if err := applySecurity(config, linux, cfg.Security); err != nil {
		return err
	}

	return json.NewEncoder(os.Stdout).Encode(config)
}
