package bundle

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// copyFile 将源文件复制到目标路径
func copyFile(src, dst string, perm os.FileMode) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	target, err := os.OpenFile(
		dst,
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		perm,
	)
	if err != nil {
		return err
	}

	_, err = io.Copy(target, source)
	if err != nil {
		target.Close()
		return err
	}

	return target.Close()
}

// BuildBusyBoxRootfs 构建最小BusyBox根文件系统
func (b *Bundle) BuildBusyBoxRootfs() error {
	// 创建基础目录
	dirs := []string{
		"bin",
		"dev",
		"proc",
		"tmp",
		"work",
	}

	for _, dir := range dirs {
		path := filepath.Join(b.Rootfs, dir)

		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf(
				"创建Rootfs目录失败: %w",
				err,
			)
		}
	}

	// 复制BusyBox可执行文件
	busybox := filepath.Join(b.Rootfs, "bin", "busybox")

	if err := copyFile("/bin/busybox", busybox, 0755); err != nil {
		return fmt.Errorf("复制BusyBox失败: %w", err)
	}

	// 创建常用命令的软链接
	commands := []string{
		"sh",
		"ls",
		"cat",
		"echo",
		"pwd",
		"sleep",
		"mkdir",
		"touch",
		"rm",
		"cp",
		"mv",
		"head",
		"grep",
		"wget",
		"env",
		"ps",
	}

	for _, name := range commands {
		link := filepath.Join(b.Rootfs, "bin", name)

		if err := os.Symlink("busybox", link); err != nil {
			return fmt.Errorf("创建命令软链接失败: %w", err)
		}
	}

	return nil
}

// PrepareRootfs 选择临时构建或复用已有Rootfs
func (b *Bundle) PrepareRootfs(rootfs string) error {
	// 未指定模板，构建默认BusyBox环境
	if rootfs == "" {
		return b.BuildBusyBoxRootfs()
	}

	// 将模板路径转换为绝对路径
	absPath, err := filepath.Abs(rootfs)
	if err != nil {
		return err
	}

	// 检查模板目录
	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("读取Rootfs模板失败: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("rootfs必须是目录: %s", absPath)
	}

	b.Rootfs = absPath
	b.SharedRootfs = true

	return nil
}
