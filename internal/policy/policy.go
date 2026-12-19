package policy

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Config struct {
	WorkspaceMode string    `json:"workspace_mode"`
	Network       string    `json:"network"`
	Resources     Resources `json:"resources"`
	Security      Security  `json:"security"`
}

type Resources struct {
	CPUMillis int64 `json:"cpu_millis"`
	MemoryMB  int64 `json:"memory_mb"`
	PidsLimit int64 `json:"pids_limit"`
}

type Security struct {
	DenySyscalls  []string `json:"deny_syscalls"`
	MaskedPaths   []string `json:"masked_paths"`
	ReadonlyPaths []string `json:"readonly_paths"`
}

// 读取policy.json
func Read(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		// Config{}创建一个字段全部为零值的结构体
		return Config{}, err
	}
	defer file.Close()

	// 默认配置
	cfg := Config{
		Network: "isolated",
	}

	// 读取policy.json中的配置
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, err
	}

	// 检查是否有多个json对象
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return Config{}, fmt.Errorf("策略文件应只包含一个 JSON 对象")
	}

	return cfg, nil
}
