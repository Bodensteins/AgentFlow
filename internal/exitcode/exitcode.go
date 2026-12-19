package exitcode

// AgentFlow CLI退出码
const (
	Success      = 0   // 执行成功
	Failure      = 1   // 一般执行错误
	InvalidArgs  = 2   // 参数错误
	Timeout      = 124 // 执行超时
	RuntimeError = 125 // 运行时内部错误
	Interrupted  = 130 // 用户主动中断
)
