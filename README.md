# AgentFlow

AgentFlow 是一个基于 Go、Linux 和 OCI Runtime 构建的轻量级沙箱运行时，
旨在为 AI Agent 提供可控、隔离、可回收的代码执行环境。

## 当前版本

v0.1.0 — 基础沙箱运行时

## 已实现功能

### 容器生命周期管理

- 基于 runc 创建和运行 OCI 容器
- 支持 Rootless 模式
- 独立的运行时状态目录
- 支持任务超时和主动取消
- 容器退出后的资源清理

### 沙箱隔离与权限控制

- 基于 JSON 的沙箱策略配置
- Workspace 目录挂载
- 只读（ro）和读写（rw）权限控制
- 独立网络和宿主网络模式
- 基于 Linux Namespace 的环境隔离

### 执行结果管理

- 标准输出和标准错误捕获
- 单路输出限制为 64 KiB
- 输出截断标记
- 容器启动失败识别
- JSON 格式的结构化执行结果

## 技术栈

- Go
- Linux
- OCI Runtime Specification
- runc
- Linux Namespaces
- BusyBox
- Python / Bash

## 项目结构

```text
AgentFlow/
├── main.go                  # CLI 入口
├── go.mod                   # Go 模块配置
├── policy.json              # 沙箱策略
├── internal/
│   ├── runner/
│   │   ├── run.go           # 容器执行与生命周期管理
│   │   └── output.go        # 输出捕获与截断
│   ├── policy/
│   │   └── policy.go        # 策略解析
│   └── oci/
│       ├── workspace.go     # 工作目录挂载配置
│       └── network.go       # 网络隔离配置
└── script/                  # 实验及测试脚本
```

## 策略配置

```json
{
    "workspace_mode": "ro",
    "network": "isolated"
}
```

| 配置项 | 可选值 | 说明 |
|---|---|---|
| workspace_mode | ro / rw | 工作目录访问权限 |
| network | host / isolated | 网络命名空间模式 |

## 编译

```bash
go build -o agentflow .
```

## 基本使用

准备好 OCI Bundle 和工作目录后，生成容器配置：

```bash
./agentflow prepare ./bundle/config.json ./workspace \
    --policy policy.json > ./bundle/config.next.json

mv ./bundle/config.next.json ./bundle/config.json
```

执行容器任务：

```bash
./agentflow run --bundle ./bundle --timeout 5s
```

## 执行结果示例

```json
{
    "cli_exit_code": 0,
    "timed_out": false,
    "cancelled": false,
    "workload_started": true,
    "stdout": "hello AgentFlow\n",
    "stderr": "",
    "stdout_truncated": false,
    "stderr_truncated": false
}
```

## 当前限制

当前版本处于原型开发阶段，依赖预先准备的可信 OCI Bundle。
CPU、内存、进程数量等资源限制以及系统调用过滤仍待实现。

## 开发路线

- [x] v0.1.0 基础沙箱运行时
- [ ] v0.2.0 Cgroups v2 资源限制
- [ ] v0.3.0 Seccomp 与权限安全加固
- [ ] v0.4.0 OCI Bundle 自动化生成
- [ ] v0.5.0 Agent 多步骤任务管理
- [ ] v0.6.0 Go SDK 与 HTTP API
- [ ] v0.7.0 性能测试与优化
- [ ] v1.0.0 完整项目交付