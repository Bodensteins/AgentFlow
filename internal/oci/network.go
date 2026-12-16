package oci

import "fmt"

func applyNetwork(config map[string]any, mode string) error {
	linux, ok := config["linux"].(map[string]any) // 类型断言，必须是map[string]any类型
	if !ok {
		return fmt.Errorf("缺少 linux 配置")
	}

	namespaces, ok := linux["namespaces"].([]any)
	if !ok {
		return fmt.Errorf("缺少 namespaces 配置")
	}

	// 过滤原有的 network 配置
	filtered := make([]any, 0, len(namespaces))

	// 除network项外，其他全部照搬
	for _, entry := range namespaces {
		ns, ok := entry.(map[string]any)
		if !ok {
			return fmt.Errorf("无效的 namespace 配置")
		}

		if ns["type"] != "network" {
			filtered = append(filtered, entry)
		}
	}

	// 根据策略重新设置网络命名空间
	// namespaces里有{"type":network}则是单独的网络命名空间，没有则继承宿主机命名空间
	switch mode {
	case "isolated":
		filtered = append(filtered, map[string]any{
			"type": "network",
		})

	case "host":
		// 继承宿主网络命名空间

	default:
		return fmt.Errorf("不支持的网络模式: %s", mode)
	}

	linux["namespaces"] = filtered

	return nil
}
