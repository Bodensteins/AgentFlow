package oci

import (
	"fmt"
	"path"
	"slices"

	"example.com/agentflow/internal/policy"
)

func applyPaths(linux map[string]any, cfg policy.Security) error {
	if err := mergePaths(
		linux,
		"maskedPaths",
		cfg.MaskedPaths,
	); err != nil {
		return err
	}

	if err := mergePaths(
		linux,
		"readonlyPaths",
		cfg.ReadonlyPaths,
	); err != nil {
		return err
	}

	return nil
}

func mergePaths(linux map[string]any, key string, paths []string) error {
	if len(paths) == 0 {
		return nil
	}

	var existing []any

	// 先找是否已有该配置，有则保留之前的配置
	if value, exists := linux[key]; exists && value != nil {
		var ok bool

		existing, ok = value.([]any)
		if !ok {
			return fmt.Errorf("%s配置格式错误", key)
		}
	}

	// 再添加新配置
	for _, p := range paths {
		if !path.IsAbs(p) || path.Clean(p) != p {
			return fmt.Errorf("路径必须是规范的绝对路径: %s", p)
		}

		// 检查路径配置是否存在，不要添加重复内容
		if !slices.Contains(existing, any(p)) {
			existing = append(existing, p)
		}
	}

	linux[key] = existing

	return nil
}
