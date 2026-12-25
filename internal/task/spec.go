package task

// TaskSpec 描述一个任务的执行配置
type TaskSpec struct {
	Name    string     `json:"name"`
	Timeout string     `json:"timeout"`
	Steps   []StepSpec `json:"steps"`
}

// StepSpec 描述一个步骤的执行配置
type StepSpec struct {
	Name     string            `json:"name"`
	Template string            `json:"template"`
	Args     []string          `json:"args"`
	Timeout  string            `json:"timeout"`
	Cwd      string            `json:"cwd,omitempty"`
	Env      map[string]string `json:"env,omitempty"`
}
