package oci

import (
	"fmt"
	"math"

	"example.com/agentflow/internal/policy"
)

// 设置资源限制
// linux：OCI config.json中的linux对象
// cfg：用户设置的资源限制，包括CPU、Mem、Pid限制
func applyResources(linux map[string]any, cfg policy.Resources) error {
	if cfg.CPUMillis < 0 || cfg.MemoryMB < 0 || cfg.PidsLimit < 0 {
		return fmt.Errorf("资源限制不能为负数")
	}

	if cfg.CPUMillis == 0 &&
		cfg.MemoryMB == 0 &&
		cfg.PidsLimit == 0 {
		return nil
	}

	resources := getOrCreateMap(linux, "resources")

	// CPU 限制
	if cfg.CPUMillis > 0 {
		const period int64 = 100000

		if cfg.CPUMillis < 10 || cfg.CPUMillis > math.MaxInt64/100 {
			return fmt.Errorf("cpu_millis 超出有效范围")
		}

		cpu := getOrCreateMap(resources, "cpu")
		cpu["period"] = period
		cpu["quota"] = cfg.CPUMillis * (period / 1000)
	}

	// 内存限制
	if cfg.MemoryMB > 0 {
		const mib int64 = 1024 * 1024

		if cfg.MemoryMB > math.MaxInt64/mib {
			return fmt.Errorf("memory_mb 超出有效范围")
		}

		memory := getOrCreateMap(resources, "memory")
		memory["limit"] = cfg.MemoryMB * mib
	}

	// 进程数量限制
	if cfg.PidsLimit > 0 {
		pids := getOrCreateMap(resources, "pids")
		pids["limit"] = cfg.PidsLimit
	}

	return nil
}

func getOrCreateMap(parent map[string]any, key string) map[string]any {
	child, ok := parent[key].(map[string]any)
	if !ok {
		child = make(map[string]any)
		parent[key] = child
	}

	return child
}
