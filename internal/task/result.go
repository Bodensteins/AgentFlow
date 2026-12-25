package task

import "example.com/agentflow/internal/runner"

// TaskResult 任务执行结果
type TaskResult struct {
	TaskID         string       `json:"task_id"`
	Name           string       `json:"name"`
	Status         Status       `json:"status"`
	DurationMs     int64        `json:"duration_ms"`
	TotalSteps     int          `json:"total_steps"`
	CompletedSteps int          `json:"completed_steps"`
	SkippedSteps   int          `json:"skipped_steps"`
	FailedStep     string       `json:"failed_step,omitempty"`
	TimeoutScope   TimeoutScope `json:"timeout_scope,omitempty"`
	Steps          []StepResult `json:"steps"`

	Resources *TaskResources `json:"resources"`
}

// StepResult 单个步骤执行结果
type StepResult struct {
	Name       string         `json:"name"`
	Status     Status         `json:"status"`
	DurationMs int64          `json:"duration_ms"`
	Result     *runner.Result `json:"result,omitempty"`
	Error      string         `json:"error,omitempty"`
}

// TaskResources 汇总任务中各步骤的资源使用情况
type TaskResources struct {
	CPUUsageUsec     uint64 `json:"cpu_usage_usec"`
	CPUThrottledUsec uint64 `json:"cpu_throttled_usec"`
	MemoryPeakBytes  uint64 `json:"memory_peak_bytes"`
	OOMKills         uint64 `json:"oom_kills"`
	PidsLimitHits    uint64 `json:"pids_limit_hits"`
	SampledSteps     int    `json:"sampled_steps"`
}

// aggregateResources 聚合所有步骤的资源统计
func aggregateResources(steps []StepResult) *TaskResources {
	var total TaskResources

	for _, step := range steps {
		if step.Result == nil || step.Result.Resources == nil {
			continue
		}

		stats := step.Result.Resources

		// CPU时间可以累加
		total.CPUUsageUsec += stats.CPUUsageUsec
		total.CPUThrottledUsec += stats.CPUThrottledUsec

		// 内存峰值取最大的步骤
		total.MemoryPeakBytes = max(
			total.MemoryPeakBytes,
			stats.MemoryPeakBytes,
		)

		// 统计OOM和Pid超限次数
		total.OOMKills += stats.OOMKills
		total.PidsLimitHits += stats.PidsLimitHits

		total.SampledSteps++
	}

	if total.SampledSteps == 0 {
		return nil
	}

	return &total
}
