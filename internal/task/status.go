package task

import "fmt"

// Status 描述任务和步骤的执行状态
type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusSuccess   Status = "success"
	StatusFailed    Status = "failed"
	StatusTimedOut  Status = "timed_out"
	StatusCancelled Status = "cancelled"
	StatusSkipped   Status = "skipped"
)

// TimeoutScope 超时来源
type TimeoutScope string

const (
	TimeoutScopeTask TimeoutScope = "task"
	TimeoutScopeStep TimeoutScope = "step"
)

// IsTerminal 判断当前状态是否为终态
func (s *Status) IsTerminal() bool {
	switch *s {
	case StatusSuccess,
		StatusFailed,
		StatusTimedOut,
		StatusCancelled,
		StatusSkipped:
		return true
	default:
		return false
	}
}

// transition 执行状态转换
func (s *Status) transition(next Status) error {
	switch *s {
	case StatusPending:
		if next == StatusRunning || next == StatusSkipped {
			*s = next
			return nil
		}

	case StatusRunning:
		switch next {
		case StatusSuccess,
			StatusFailed,
			StatusTimedOut,
			StatusCancelled:
			*s = next
			return nil
		}
	}

	return fmt.Errorf("非法状态转换: %s -> %s", *s, next)
}
