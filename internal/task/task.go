package task

import (
	"crypto/rand"
	"fmt"
)

// Task 描述一个运行中的任务
type Task struct {
	ID     string
	Spec   TaskSpec
	Status Status
	Steps  []Step
}

// Step 描述一个运行时步骤
type Step struct {
	Spec   StepSpec
	Status Status
}

// NewTask 根据任务配置创建任务
func NewTask(spec TaskSpec) *Task {
	task := &Task{
		ID:     "task-" + rand.Text(),
		Spec:   spec,
		Status: StatusPending,
		Steps:  make([]Step, len(spec.Steps)),
	}

	for i, stepSpec := range spec.Steps {
		task.Steps[i] = Step{
			Spec:   stepSpec,
			Status: StatusPending,
		}
	}

	return task
}

// Transition 修改任务状态
func (t *Task) Transition(next Status) error {
	if next == StatusSkipped {
		return fmt.Errorf("任务不能进入skipped状态")
	}

	return t.Status.transition(next)
}

// Transition 修改步骤状态
func (s *Step) Transition(next Status) error {
	return s.Status.transition(next)
}

// SkipPendingSteps 跳过所有尚未执行的步骤
func (t *Task) SkipPendingSteps() error {
	for i := range t.Steps {
		step := &t.Steps[i]

		if step.Status == StatusPending {
			if err := step.Transition(StatusSkipped); err != nil {
				return err
			}
		}
	}

	return nil
}
