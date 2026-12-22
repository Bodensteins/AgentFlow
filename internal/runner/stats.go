package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type ResourceStats struct {
	CPUUsageUsec     uint64 `json:"cpu_usage_usec"`
	CPUThrottledUsec uint64 `json:"cpu_throttled_usec"`
	MemoryPeakBytes  uint64 `json:"memory_peak_bytes"`
	OOMKills         uint64 `json:"oom_kills"`
	PidsLimitHits    uint64 `json:"pids_limit_hits"`

	SampleStage string `json:"sample_stage"`
}

// 读取单个数值的文件
func readUintFile(path string) (uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	return strconv.ParseUint(
		strings.TrimSpace(string(data)),
		10,
		64,
	)
}

// 读取键值对文件
func readStatFile(path string) (map[string]uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	stats := make(map[string]uint64)

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)

		if len(fields) != 2 {
			continue
		}

		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析 %s 失败: %w", path, err)
		}

		stats[fields[0]] = value
	}

	return stats, nil
}

// 统一的资源统计
func readResourceStats(cg string) (ResourceStats, error) {
	var stats ResourceStats

	cpu, err := readStatFile(filepath.Join(cg, "cpu.stat"))
	if err != nil {
		return stats, err
	}

	memoryPeak, err := readUintFile(filepath.Join(cg, "memory.peak"))
	if err != nil {
		return stats, err
	}

	memoryEvents, err := readStatFile(filepath.Join(cg, "memory.events"))
	if err != nil {
		return stats, err
	}

	pidsEvents, err := readStatFile(filepath.Join(cg, "pids.events"))
	if err != nil {
		return stats, err
	}

	stats.CPUUsageUsec = cpu["usage_usec"]
	stats.CPUThrottledUsec = cpu["throttled_usec"]
	stats.MemoryPeakBytes = memoryPeak
	stats.OOMKills = memoryEvents["oom_kill"]
	stats.PidsLimitHits = pidsEvents["max"]

	return stats, nil
}

// 根据pid获取Cgroup路径
func getCgroupPath(pid int) (string, error) {
	path := fmt.Sprintf("/proc/%d/cgroup", pid)

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	cgPath, ok := strings.CutPrefix(
		strings.TrimSpace(string(data)),
		"0::",
	)

	if !ok {
		return "", fmt.Errorf("无法获取Cgroup v2路径")
	}

	return filepath.Join("/sys/fs/cgroup", cgPath), nil
}

// 资源采样
func monitorResources(
	ctx context.Context,
	cg string,
) *ResourceStats {

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var latest *ResourceStats

	sample := func(stage string) {
		stats, err := readResourceStats(cg)
		if err != nil {
			return
		}

		stats.SampleStage = stage

		if latest == nil {
			latest = new(ResourceStats)
		}

		*latest = stats
	}

	// 初始采样
	sample("initial")

	for {
		select {
		case <-ticker.C:
			sample("periodic")

		case <-ctx.Done():
			sample("on_stop")
			return latest
		}
	}
}
