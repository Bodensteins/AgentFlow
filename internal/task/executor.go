package task

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/agentflow/internal/bundle"
	"example.com/agentflow/internal/policy"
	"example.com/agentflow/internal/runner"
	"example.com/agentflow/internal/sandbox"
)

// Executor 任务执行器
type Executor struct {
	workspace string
	policy    policy.Config
}

// NewExecutor 创建任务执行器
func NewExecutor(
	workspace string,
	cfg policy.Config,
) *Executor {
	return &Executor{
		workspace: workspace,
		policy:    cfg,
	}
}

// executeStep 执行单个沙箱步骤
func (e *Executor) executeStep(
	ctx context.Context,
	spec StepSpec,
) (*runner.Result, error) {

	// 1. 解析步骤超时时间
	timeout, err := time.ParseDuration(spec.Timeout)
	if err != nil {
		return nil, fmt.Errorf("解析步骤超时时间失败: %w", err)
	}

	// 2. 获取模板路径
	var rootfs string

	if spec.Template != "" {
		rootfs, err = bundle.TemplateRootfs(spec.Template)
		if err != nil {
			return nil, err
		}
	}

	// 3. 构建沙箱执行请求
	req := sandbox.Request{
		Workspace: e.workspace,
		Rootfs:    rootfs,
		Args:      spec.Args,
		Cwd:       spec.Cwd,
		Env:       spec.Env,
		Policy:    e.policy,
		Timeout:   timeout,
	}

	// 4. 执行沙箱
	execution, err := sandbox.Execute(ctx, req)

	if err != nil {
		return nil, errors.Join(err, execution.CleanupError)
	}

	return &execution.Result, execution.CleanupError
}

// resolveStepStatus 将沙箱执行结果转换为步骤状态
func resolveStepStatus(
	ctx context.Context,
	result *runner.Result,
	err error,
) Status {
	if err != nil {
		switch err := ctx.Err(); {
		case errors.Is(err, context.DeadlineExceeded):
			return StatusTimedOut
		case errors.Is(err, context.Canceled):
			return StatusCancelled
		default:
			return StatusFailed
		}
	}

	// Runner状态常量转换为TaskStep状态常量
	switch result.Status {
	case runner.StatusSuccess:
		return StatusSuccess

	case runner.StatusTimedOut:
		return StatusTimedOut

	case runner.StatusCancelled:
		return StatusCancelled

	default:
		return StatusFailed
	}
}

// Execute 按顺序执行任务中的所有步骤
func (e *Executor) Execute(
	parentCtx context.Context,
	task *Task,
) (TaskResult, error) {
	// 计时器
	start := time.Now()

	// 1. 解析任务总超时时间
	timeout, err := time.ParseDuration(task.Spec.Timeout)
	if err != nil {
		return TaskResult{}, fmt.Errorf(
			"解析任务超时时间失败: %w", err,
		)
	}

	// 2. 创建任务级Context
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	// 3. 更新任务状态
	if err := task.Transition(StatusRunning); err != nil {
		return TaskResult{}, err
	}

	// 4. 初始化执行结果
	result := TaskResult{
		TaskID:     task.ID,
		Name:       task.Spec.Name,
		TotalSteps: len(task.Steps),
		Steps:      make([]StepResult, len(task.Steps)),
	}

	finalStatus := StatusSuccess

	// 5. 顺序执行所有步骤
	for i := range task.Steps {
		step := &task.Steps[i]

		// 检查任务是否已经取消或超时
		if ctx.Err() != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				finalStatus = StatusTimedOut
				result.TimeoutScope = TimeoutScopeTask
			} else {
				finalStatus = StatusCancelled
			}

			break
		}

		// 更新步骤状态
		if err := step.Transition(StatusRunning); err != nil {
			return TaskResult{}, err
		}

		// 执行单个步骤
		stepStart := time.Now()

		runResult, runErr := e.executeStep(ctx, step.Spec)

		result.Steps[i].DurationMs = time.Since(stepStart).Milliseconds()

		// 解析步骤状态
		status := resolveStepStatus(ctx, runResult, runErr)

		if err := step.Transition(status); err != nil {
			return TaskResult{}, err
		}

		// 保存执行结果
		result.Steps[i].Result = runResult

		if runErr != nil {
			result.Steps[i].Error = runErr.Error()
		}

		// Fail-Fast
		if status != StatusSuccess {
			finalStatus = status
			result.FailedStep = step.Spec.Name

			if status == StatusTimedOut {
				if runResult != nil && runResult.LocalTimeout {
					result.TimeoutScope = TimeoutScopeStep
				} else {
					result.TimeoutScope = TimeoutScopeTask
				}
			}

			break
		}
	}

	// 6. 跳过尚未执行的步骤
	if finalStatus != StatusSuccess {
		if err := task.SkipPendingSteps(); err != nil {
			return TaskResult{}, err
		}
	}

	// 7. 更新任务最终状态
	if err := task.Transition(finalStatus); err != nil {
		return TaskResult{}, err
	}

	// 8. 汇总所有步骤状态
	for i, step := range task.Steps {
		result.Steps[i].Name = step.Spec.Name
		result.Steps[i].Status = step.Status

		switch step.Status {
		case StatusSuccess:
			result.CompletedSteps++

		case StatusSkipped:
			result.SkippedSteps++
		}
	}

	// 汇总任务执行结果
	result.Status = task.Status
	result.Resources = aggregateResources(result.Steps)
	result.DurationMs = time.Since(start).Milliseconds()

	return result, nil
}
