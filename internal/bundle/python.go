package bundle

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CreatePythonTemplate 创建Python运行环境模板
func CreatePythonTemplate(rootfs string) error {
	// 创建基础BusyBox环境
	if err := CreateBusyBoxTemplate(rootfs); err != nil {
		return err
	}

	b := &Bundle{
		Rootfs: rootfs,
	}

	// 添加Python运行环境
	if err := b.BuildPythonRootfs(); err != nil {
		os.RemoveAll(rootfs)
		return err
	}

	return nil
}

// BuildPythonRootfs 在已有的BusyBox环境上添加Python运行环境
func (b *Bundle) BuildPythonRootfs() error {
	python := "/usr/bin/python3"

	// 获取Python标准库路径
	stdlib, err := getPythonStdlib()
	if err != nil {
		return err
	}

	// 扫描Python扩展模块
	extensions, err := filepath.Glob(
		filepath.Join(stdlib, "lib-dynload", "*.so"),
	)
	if err != nil {
		return err
	}

	// 收集需要分析的ELF文件
	targets := append([]string{python}, extensions...)

	// 收集动态库并去重
	libraries := make(map[string]struct{})

	for _, target := range targets {
		deps, err := getDynamicLibraries(target)
		if err != nil {
			return err
		}

		for _, dep := range deps {
			libraries[dep] = struct{}{}
		}
	}

	// 同时复制Python解释器
	libraries[python] = struct{}{}

	// 复制解释器和动态库
	for src := range libraries {
		dst := filepath.Join(b.Rootfs, src)

		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}

		if err := copyFile(src, dst, 0755); err != nil {
			return fmt.Errorf("复制%s失败: %w", src, err)
		}
	}

	// 复制Python标准库
	dst := filepath.Join(b.Rootfs, stdlib)

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	output, err := exec.Command(
		"cp", "-a", stdlib, dst,
	).CombinedOutput()

	if err != nil {
		return fmt.Errorf(
			"复制Python标准库失败: %w, %s",
			err, output,
		)
	}

	// 创建python3符号链接
	return os.Symlink(
		"../usr/bin/python3",
		filepath.Join(b.Rootfs, "bin", "python3"),
	)
}

// 获取Python标准库路径
func getPythonStdlib() (string, error) {
	output, err := exec.Command(
		"/usr/bin/python3",
		"-I",
		"-c",
		"import sysconfig; print(sysconfig.get_path('stdlib'))",
	).Output()

	if err != nil {
		return "", fmt.Errorf("获取Python标准库路径失败: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}

// 获取动态库依赖
func getDynamicLibraries(path string) ([]string, error) {
	// ldd会借助动态链接器解析整个动态依赖树，包括直接依赖和间接依赖
	cmd := exec.Command("ldd", path)
	cmd.Env = append(os.Environ(), "LC_ALL=C")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf(
			"获取%s的动态库依赖失败: %w, %s",
			path, err, output,
		)
	}

	var libraries []string

	lines := strings.SplitSeq(string(output), "\n")

	for line := range lines {
		fields := strings.Fields(line)

		if len(fields) == 0 {
			continue
		}

		if strings.Contains(line, "=> not found") {
			return nil, fmt.Errorf(
				"宿主机缺少动态库: %s",
				strings.TrimSpace(line),
			)
		}

		if len(fields) >= 3 && fields[1] == "=>" {
			if filepath.IsAbs(fields[2]) {
				libraries = append(libraries, fields[2])
			}
		} else if filepath.IsAbs(fields[0]) {
			libraries = append(libraries, fields[0])
		}
	}

	return libraries, nil
}
