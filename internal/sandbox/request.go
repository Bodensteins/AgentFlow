package sandbox

import (
	"time"

	"example.com/agentflow/internal/policy"
)

// Request 描述一次沙箱执行请求
type Request struct {
	// 执行环境
	Workspace string
	Rootfs    string

	// 进程配置
	Args []string
	Cwd  string
	Env  map[string]string

	// 执行策略
	Policy  policy.Config
	Timeout time.Duration

	// Bundle管理
	BundleRoot string
	KeepBundle bool
}
