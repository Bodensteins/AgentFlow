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
func Prepare(
	configPath string,
	workspace string,
	cfg policy.Config,
) error {
	config, err := ReadConfig(configPath)
	if err != nil {
		return err
	}

	if err := ApplyPolicy(config, workspace, cfg); err != nil {
		return err
	}

	return json.NewEncoder(os.Stdout).Encode(config)
}

// ReadConfig 读取OCI配置文件
func ReadConfig(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config map[string]any

	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return config, nil
}

// ApplyPolicy 将AgentFlow执行策略应用到OCI配置
func ApplyPolicy(
	config map[string]any,
	workspace string,
	cfg policy.Config,
) error {
	// 获取Linux配置
	linux, ok := config["linux"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少linux配置")
	}

	// 工作目录挂载
	if err := applyWorkspace(
		config, workspace, cfg.WorkspaceMode,
	); err != nil {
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

	// 资源采样模式
	annotations := getOrCreateMap(config, "annotations")

	mode := cfg.Resources.SamplingMode
	if mode == "" {
		mode = policy.DefaultSamplingMode
	}

	annotations[SamplingModeKey] = mode

	return nil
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
