package bundle

import (
	"fmt"
	"os"
	"path/filepath"
)

type Bundle struct {
	dir        string
	Rootfs     string
	ConfigPath string

	SharedRootfs bool
}

// New 创建临时Bundle
func New(bundleRoot string) (*Bundle, error) {
	if bundleRoot == "" {
		bundleRoot = os.TempDir()
	}

	if err := os.MkdirAll(bundleRoot, 0755); err != nil {
		return nil, fmt.Errorf("创建Bundle根目录失败: %w", err)
	}

	dir, err := os.MkdirTemp(
		bundleRoot,
		"agentflow-bundle-",
	)
	if err != nil {
		return nil, fmt.Errorf("创建Bundle目录失败: %w", err)
	}

	return &Bundle{
		dir:        dir,
		Rootfs:     filepath.Join(dir, "rootfs"),
		ConfigPath: filepath.Join(dir, "config.json"),
	}, nil
}

// Dir 获取bundle路径
func (b *Bundle) Dir() string {
	return b.dir
}

// Cleanup 删除AgentFlow自动创建的Bundle
func (b *Bundle) Cleanup() error {
	return os.RemoveAll(b.dir)
}
