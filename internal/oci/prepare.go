package oci

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"example.com/agentflow/internal/policy"
)

const SamplingModeKey = "dev.agentflow.sampling-mode"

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

	// 写入资源采样模式
	annotations, ok := config["annotations"].(map[string]any)
	if !ok {
		annotations = make(map[string]any)
		config["annotations"] = annotations
	}
	mode := cfg.Resources.SamplingMode
	if mode == "" {
		mode = policy.DefaultSamplingMode
	}

	annotations[SamplingModeKey] = mode

	return json.NewEncoder(os.Stdout).Encode(config)
}

// ReadSamplingMode 从OCI配置读取资源采样模式
func ReadSamplingMode(bundle string) (string, error) {
	data, err := os.ReadFile(
		filepath.Join(bundle, "config.json"),
	)
	if err != nil {
		return "", err
	}

	var config struct {
		Annotations map[string]string `json:"annotations"`
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return "", err
	}

	mode := config.Annotations[SamplingModeKey]

	switch mode {
	case "":
		return policy.DefaultSamplingMode, nil
	case "final", "periodic":
		return mode, nil
	default:
		return "", fmt.Errorf("不支持的采样模式: %s", mode)
	}
}
