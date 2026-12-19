package oci

import (
	"fmt"

	"example.com/agentflow/internal/policy"
)

// applySecurity 应用完整的安全策略
func applySecurity(
	config map[string]any,
	linux map[string]any,
	cfg policy.Security,
) error {

	// 应用基础安全配置
	if err := applyBaselineSecurity(config); err != nil {
		return err
	}

	// 生成最终安全策略
	security := cfg.Effective()

	// 应用系统调用过滤
	if err := applySeccomp(linux, security.DenySyscalls); err != nil {
		return err
	}

	// 应用路径访问限制
	if err := applyPaths(linux, security); err != nil {
		return err
	}

	return nil
}

// applyBaselineSecurity 应用基础安全配置
func applyBaselineSecurity(config map[string]any) error {
	process, ok := config["process"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少OCI process配置")
	}

	root, ok := config["root"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少OCI root配置")
	}

	// 清空Linux Capabilities
	process["capabilities"] = map[string]any{
		"bounding":    []string{},
		"effective":   []string{},
		"permitted":   []string{},
		"inheritable": []string{},
		"ambient":     []string{},
	}

	// 禁止通过execve获得额外权限
	process["noNewPrivileges"] = true

	// 根文件系统只读
	root["readonly"] = true

	return nil
}
