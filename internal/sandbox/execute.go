package sandbox

import (
	"context"
	"fmt"

	"example.com/agentflow/internal/bundle"
	"example.com/agentflow/internal/runner"
)

// Execution 描述一次沙箱执行的结果
type Execution struct {
	Result       runner.Result
	KeptBundle   string
	CleanupError error
}

// Execute 执行一次沙箱任务
func Execute(
	ctx context.Context,
	req Request,
) (execution Execution, err error) {
	if err := ctx.Err(); err != nil {
		return execution, err
	}

	// 1. 创建Bundle
	b, err := bundle.New(req.BundleRoot)
	if err != nil {
		return execution, fmt.Errorf("创建Bundle失败: %w", err)
	}

	// 2. 管理Bundle生命周期
	if req.KeepBundle {
		execution.KeptBundle = b.Dir()
	} else {
		defer func() {
			execution.CleanupError = b.Cleanup()
		}()
	}

	// 3. 准备Rootfs
	if err := b.PrepareRootfs(req.Rootfs); err != nil {
		return execution, fmt.Errorf("准备Rootfs失败: %w", err)
	}

	// 4. 构建进程配置
	opts := bundle.ProcessOptions{
		Args: req.Args,
		Cwd:  req.Cwd,
		Env:  req.Env,
	}

	// 5. 生成OCI配置
	if err := b.BuildConfig(
		ctx,
		req.Workspace,
		opts,
		req.Policy,
	); err != nil {
		return execution, fmt.Errorf("生成OCI配置失败: %w", err)
	}

	// 6. 执行容器
	execution.Result, err = runner.Run(
		ctx,
		b.Dir(),
		req.Timeout,
	)

	return execution, err
}
