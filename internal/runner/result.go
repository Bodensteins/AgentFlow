package runner

// Result 描述一次沙箱执行的完整结果
type Result struct {
	// 执行状态
	Status           Status `json:"status"`
	FailureReason    string `json:"failure_reason,omitempty"`
	CLIExitCode      int    `json:"cli_exit_code"`
	WorkloadStarted  bool   `json:"workload_started"`
	WorkloadExitCode *int   `json:"workload_exit_code"`
	Signal           string `json:"signal,omitempty"`

	// 生命周期
	TimedOut     bool `json:"timed_out"`
	Cancelled    bool `json:"cancelled"`
	LocalTimeout bool `json:"-"`

	// 输出信息
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	StdoutTruncated bool   `json:"stdout_truncated"`
	StderrTruncated bool   `json:"stderr_truncated"`

	// 资源统计
	SamplingMode string         `json:"sampling_mode"`
	Resources    *ResourceStats `json:"resources"`

	// 运行时错误
	ResourceError string `json:"resource_error,omitempty"`
	CleanupError  string `json:"cleanup_error,omitempty"`
}
