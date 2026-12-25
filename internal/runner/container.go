package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Container 容器类
type Container struct {
	ID       string
	Bundle   string
	StateDir string
	PIDFile  string

	PID    int
	exited chan struct{}
	result waitResult
}

// 进程执行结果结构体
type waitResult struct {
	exit ProcessExit
	err  error
}

// 封装runc命令上下文
func (c *Container) command(
	ctx context.Context,
	args ...string,
) *exec.Cmd {
	baseArgs := []string{
		"--systemd-cgroup",
		"--root", c.StateDir,
	}

	// 命令模板：runc --systemd-cgroup --root "$stateDir" ...
	return exec.CommandContext(
		ctx,
		"runc",
		append(baseArgs, args...)...,
	)
}

// NewContainer 创建新的容器配置
func NewContainer(bundle string) (*Container, error) {
	// 创建容器临时状态目录
	stateDir, err := os.MkdirTemp("", "agentflow-runc-")
	if err != nil {
		return nil, err
	}

	return &Container{
		ID:       filepath.Base(stateDir), // 复用temp生成的目录随机后缀作为容器ID
		Bundle:   bundle,
		StateDir: stateDir,
		PIDFile:  filepath.Join(stateDir, "init.pid"),
	}, nil
}

// Create 创建容器，暂不执行用户程序
// 创建容器后即可获取PID和Cgroup路径
// 维护自己的读写管道
func (c *Container) Create(
	ctx context.Context,
	stdout, stderr *outputPipe,
) error {
	defer stdout.writer.Close()
	defer stderr.writer.Close()

	cmd := c.command(
		ctx,
		"create",
		"--pid-file", c.PIDFile,
		"--bundle", c.Bundle,
		c.ID,
	)

	cmd.Stdout = stdout.writer
	cmd.Stderr = stderr.writer

	// 这一步执行完后容器的Init进程就已经创建且被agentflow收养
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("创建容器失败: %w", err)
	}

	// 读取容器Init进程PID
	data, err := os.ReadFile(c.PIDFile)
	if err != nil {
		return fmt.Errorf("读取容器PID失败: %w", err)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return fmt.Errorf("无效的容器PID: %q", data)
	}

	c.PID = pid

	// 容器创建完成后立即开始等待进程退出
	c.exited = make(chan struct{})
	// 将等待容器推出的协程创建提前至Create中
	go func() {
		c.result.exit, c.result.err = waitProcess(c.PID)
		close(c.exited)
	}()

	return nil
}

// Start 通知容器执行用户程序
func (c *Container) Start(ctx context.Context) error {
	// 命令：runc --systemd-cgroup --root "$stateDir" \
	//      start "$containerID"
	output, err := c.command(
		ctx,
		"start",
		c.ID,
	).CombinedOutput()

	if err != nil {
		return fmt.Errorf(
			"启动容器失败: %w\n%s",
			err, output,
		)
	}

	return nil
}

// Kill 强制结束容器
func (c *Container) Kill() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	//  runc --systemd-cgroup \
	//  --root "$stateDir" \
	//  kill "$containerID" KILL
	output, err := c.command(
		ctx,
		"kill",
		c.ID,
		"KILL",
	).CombinedOutput()

	if err != nil {
		return fmt.Errorf(
			"终止容器失败: %w\n%s",
			err, output,
		)
	}

	return nil
}

// Wait 等待容器进程执行完成或出错并回收
// agentflow主线程监听超时或中断信号
func (c *Container) Wait(
	ctx context.Context,
) (ProcessExit, error) {

	select {
	case <-c.exited:
		return c.result.exit, c.result.err

	case <-ctx.Done():
		if err := c.Kill(); err != nil {
			select {
			case <-c.exited:
				return c.result.exit, c.result.err
			default:
				return ProcessExit{}, err
			}
		}

		// 等待进程完成回收
		reapCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := c.waitForExit(reapCtx); err != nil {
			return ProcessExit{}, fmt.Errorf(
				"终止后进程回收异常: %v", err,
			)
		}

		if c.result.err != nil {
			return ProcessExit{}, c.result.err
		}

		return c.result.exit, ctx.Err()
	}
}

// CgroupPath 获取容器所属的Cgroup路径
func (c *Container) CgroupPath() (string, error) {
	return getCgroupPath(c.PID)
}

// Cleanup 容器清理
// 使用独立的超时上下文，任务超时或取消后仍能清理容器。
func (c *Container) Cleanup() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		12*time.Second,
	)
	defer cancel()

	// 命令：runc --systemd-cgroup --root "$stateDir"
	//      delete --force $containerID"
	output, err := c.command(
		ctx,
		"delete",
		"--force",
		c.ID,
	).CombinedOutput()

	if err != nil {
		return fmt.Errorf(
			"清理容器失败（%s）：%w\n%s",
			c.StateDir, err, output,
		)
	}

	// 确保已创建的容器进程完成回收
	if c.exited != nil {
		if err := c.waitForExit(ctx); err != nil {
			return err
		}
	}

	if err := os.Remove(c.PIDFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除PID文件失败：%w", err)
	}

	if err := os.Remove(c.StateDir); err != nil {
		return fmt.Errorf("删除状态目录失败：%w", err)
	}

	return nil
}

// waitForExit 等待容器进程完成回收
func (c *Container) waitForExit(ctx context.Context) error {
	select {
	case <-c.exited:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("等待容器进程回收失败: %w", ctx.Err())
	}
}
