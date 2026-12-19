package oci

import "fmt"

// applyNetwork 根据网络策略配置Network Namespace
func applyNetwork(linux map[string]any, mode string) error {
	namespaces, ok := linux["namespaces"].([]any)
	if !ok {
		return fmt.Errorf("缺少namespaces配置")
	}

	filtered := make([]any, 0, len(namespaces))

	// 移除原有网络命名空间配置
	for _, entry := range namespaces {
		ns, ok := entry.(map[string]any)
		if !ok {
			return fmt.Errorf("无效的namespace配置")
		}

		if ns["type"] != "network" {
			filtered = append(filtered, entry)
		}
	}

	// 根据策略重新配置网络命名空间
	switch mode {
	case "isolated":
		filtered = append(filtered, map[string]any{
			"type": "network",
		})

	case "host":
		// 继承宿主机网络命名空间

	default:
		return fmt.Errorf("不支持的网络模式: %s", mode)
	}

	linux["namespaces"] = filtered

	return nil
}
