package task

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"time"
)

const (
	DefaultTaskTimeout = "30s"
	DefaultStepTimeout = "2s"
	DefaultStepCwd     = "/work"
)

// LoadSpec 读取并解析任务配置文件
func LoadSpec(filename string) (TaskSpec, error) {
	file, err := os.Open(filename)
	if err != nil {
		return TaskSpec{}, fmt.Errorf("打开任务配置失败: %w", err)
	}
	defer file.Close()

	var spec TaskSpec

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&spec); err != nil {
		return TaskSpec{}, fmt.Errorf("解析任务配置失败: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return TaskSpec{}, fmt.Errorf("任务配置只能包含一个JSON对象")
	}

	spec.setDefaults()

	if err := spec.Validate(); err != nil {
		return TaskSpec{}, err
	}

	return spec, nil
}

// setDefaults 填充任务及步骤的默认配置
func (s *TaskSpec) setDefaults() {
	if s.Timeout == "" {
		s.Timeout = DefaultTaskTimeout
	}

	for i := range s.Steps {
		step := &s.Steps[i]

		if step.Timeout == "" {
			step.Timeout = DefaultStepTimeout
		}

		if step.Cwd == "" {
			step.Cwd = DefaultStepCwd
		}
	}
}

// Validate 校验任务配置
func (s *TaskSpec) Validate() error {
	if s.Name == "" {
		return fmt.Errorf("任务名称不能为空")
	}

	timeout, err := time.ParseDuration(s.Timeout)
	if err != nil || timeout <= 0 {
		return fmt.Errorf("无效的任务超时时间: %s", s.Timeout)
	}

	if len(s.Steps) == 0 {
		return fmt.Errorf("任务至少需要一个步骤")
	}

	names := make(map[string]struct{})

	for i, step := range s.Steps {
		if step.Name == "" {
			return fmt.Errorf("第%d个步骤名称不能为空", i+1)
		}

		if _, exists := names[step.Name]; exists {
			return fmt.Errorf("步骤名称重复: %s", step.Name)
		}

		names[step.Name] = struct{}{}

		if err := step.Validate(); err != nil {
			return fmt.Errorf("步骤%s配置错误: %w", step.Name, err)
		}
	}

	return nil
}

// Validate 校验步骤配置
func (s *StepSpec) Validate() error {
	if len(s.Args) == 0 || s.Args[0] == "" {
		return fmt.Errorf("执行命令不能为空")
	}

	timeout, err := time.ParseDuration(s.Timeout)
	if err != nil || timeout <= 0 {
		return fmt.Errorf("无效的步骤超时时间: %s", s.Timeout)
	}

	if !path.IsAbs(s.Cwd) {
		return fmt.Errorf("工作目录必须是绝对路径")
	}

	return nil
}
