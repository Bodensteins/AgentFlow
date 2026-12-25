package bundle

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var templateNames = []string{
	"busybox",
	"python",
}

// TemplateInfo 模板信息
type TemplateInfo struct {
	Name      string
	Rootfs    string
	SizeBytes int64
}

// CreateBusyBoxTemplate 创建可复用的BusyBox根文件系统
func CreateBusyBoxTemplate(rootfs string) error {
	if err := os.MkdirAll(filepath.Dir(rootfs), 0755); err != nil {
		return err
	}

	if err := os.Mkdir(rootfs, 0755); err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("rootfs目录已存在: %s", rootfs)
		}
		return err
	}

	b := &Bundle{
		Rootfs: rootfs,
	}

	if err := b.BuildBusyBoxRootfs(); err != nil {
		os.RemoveAll(rootfs)
		return err
	}

	return nil
}

// TemplateDir 获取模板存储根目录
func TemplateDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "agentflow-templates"), nil
}

// TemplateRootfs 获取指定模板的Rootfs路径
func TemplateRootfs(name string) (string, error) {
	if !slices.Contains(templateNames, name) {
		return "", fmt.Errorf("不支持的模板类型: %s", name)
	}

	dir, err := TemplateDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, name, "rootfs"), nil
}

// templateSize 获取模板实际磁盘占用
func templateSize(rootfs string) (int64, error) {
	output, err := exec.Command(
		"du", "-s", "-B1", "--", rootfs,
	).Output()

	if err != nil {
		return 0, err
	}

	size, _, _ := strings.Cut(string(output), "\t")

	return strconv.ParseInt(size, 10, 64)
}

// ListTemplates 获取已创建的模板
func ListTemplates() ([]TemplateInfo, error) {
	var templates []TemplateInfo

	for _, name := range templateNames {
		rootfs, err := TemplateRootfs(name)
		if err != nil {
			return nil, err
		}

		info, err := os.Stat(rootfs)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}

		if !info.IsDir() {
			continue
		}

		size, err := templateSize(rootfs)
		if err != nil {
			return nil, err
		}

		templates = append(templates, TemplateInfo{
			Name:      name,
			Rootfs:    rootfs,
			SizeBytes: size,
		})
	}

	return templates, nil
}

// RemoveTemplate 删除指定模板的Rootfs
func RemoveTemplate(name string) error {
	rootfs, err := TemplateRootfs(name)
	if err != nil {
		return err
	}

	parent, err := os.Lstat(filepath.Dir(rootfs))
	if os.IsNotExist(err) {
		return fmt.Errorf("模板不存在: %s", name)
	}
	if err != nil {
		return err
	}
	if !parent.IsDir() {
		return fmt.Errorf("模板目录无效: %s", name)
	}

	if _, err := os.Lstat(rootfs); os.IsNotExist(err) {
		return fmt.Errorf("模板不存在: %s", name)
	} else if err != nil {
		return err
	}

	return os.RemoveAll(rootfs)
}
