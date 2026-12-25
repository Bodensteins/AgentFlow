package bundle

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"

	"example.com/agentflow/internal/oci"
	"example.com/agentflow/internal/policy"
)

// ProcessOptions 容器进程执行参数
type ProcessOptions struct {
	Args []string
	Cwd  string
	Env  map[string]string
}

// generateSpec 生成Rootless OCI基础配置
func (b *Bundle) generateSpec(ctx context.Context) error {
	cmd := exec.CommandContext(
		ctx,
		"runc",
		"spec",
		"--rootless",
		"--bundle", b.dir,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return fmt.Errorf(
			"生成OCI基础配置失败: %w\n%s",
			err, output,
		)
	}

	return nil
}

// configureProcess 配置容器执行程序
func configureProcess(
	config map[string]any,
	opts ProcessOptions,
) error {
	process, ok := config["process"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少process配置")
	}

	if len(opts.Args) == 0 {
		return fmt.Errorf("执行命令不能为空")
	}

	process["terminal"] = false
	process["cwd"] = opts.Cwd
	process["args"] = opts.Args

	// 默认环境变量
	env := map[string]string{
		"PATH":   "/bin",
		"HOME":   "/tmp",
		"TMPDIR": "/tmp",
	}

	// 合并用户环境变量
	maps.Copy(env, opts.Env)

	// 转换为OCI需要的字符串数组
	envList := make([]string, 0, len(env))

	for key, value := range env {
		envList = append(envList, key+"="+value)
	}

	// 保证生成配置的顺序稳定
	slices.Sort(envList)

	process["env"] = envList

	return nil
}

// configureMounts 配置容器基础挂载点
func configureMounts(config map[string]any) error {
	mounts, ok := config["mounts"].([]any)
	if !ok {
		return fmt.Errorf("缺少mounts配置")
	}

	var filtered []any

	for _, item := range mounts {
		mount, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("无效的挂载配置")
		}

		switch mount["destination"] {
		case "/proc", "/dev":
			filtered = append(filtered, mount)
		}
	}

	// 为只读Rootfs提供可写临时目录
	tmpMount := map[string]any{
		"destination": "/tmp",
		"type":        "tmpfs",
		"source":      "tmpfs",
		"options": []string{
			"nosuid",
			"nodev",
			"mode=1777",
			"size=64m",
		},
	}

	config["mounts"] = append(filtered, tmpMount)

	return nil
}

// BuildConfig 自动生成OCI运行配置
func (b *Bundle) BuildConfig(
	ctx context.Context,
	workspace string,
	opts ProcessOptions,
	cfg policy.Config,
) error {
	// 1. 生成Rootless基础配置
	if err := b.generateSpec(ctx); err != nil {
		return err
	}

	// 2. 读取基础配置
	config, err := oci.ReadConfig(b.ConfigPath)
	if err != nil {
		return err
	}

	if b.SharedRootfs {
		root, ok := config["root"].(map[string]any)
		if !ok {
			return fmt.Errorf("OCI root配置格式错误")
		}

		root["path"] = b.Rootfs
	}

	// 3. 设置执行命令与环境变量
	if err := configureProcess(config, opts); err != nil {
		return err
	}

	// 4. 设置基础挂载点
	if err := configureMounts(config); err != nil {
		return err
	}

	// 5. 应用AgentFlow策略
	if err := oci.ApplyPolicy(
		config,
		workspace,
		cfg,
	); err != nil {
		return err
	}

	// 6. 序列化OCI配置
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	// 7. 写入config.json
	return os.WriteFile(b.ConfigPath, data, 0644)
}
