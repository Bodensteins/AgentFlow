# AgentFlow

A lightweight, policy-driven sandbox runtime for AI agents.

AgentFlow是一个基于Go和Linux容器技术构建的轻量级AI Agent沙箱运行时，提供环境隔离、资源限制、执行控制和资源监控能力。

项目采用OCI标准，通过runc执行容器任务，结合Linux Namespace、Cgroups v2和systemd实现运行环境与资源管理，通过JSON策略文件统一配置任务执行行为。

## 核心特性

### 环境隔离

- 基于Linux Namespace实现进程、网络及文件系统视图隔离。
- 支持Rootless容器执行。
- 支持Workspace目录挂载及只读、读写权限控制。
- 支持独立网络命名空间和Host网络模式。
- 为每次执行创建独立的容器ID和运行状态目录。

### 资源管理

- 基于Cgroups v2实现容器资源限制。
- 支持毫核级CPU时间配额。
- 支持内存使用上限。
- 支持进程及线程数量限制。
- 基于systemd实现普通用户的Cgroup资源管理。

### 执行控制

- 支持自定义执行超时时间。
- 支持主动取消任务。
- 自动管理容器生命周期及资源清理。
- 分别捕获标准输出和标准错误。
- 支持输出大小限制及截断标记。
- 返回结构化JSON执行结果。

### 资源监控

- 基于Goroutine实现并发资源采集。
- 统计CPU使用时间和节流时间。
- 统计内存使用峰值。
- 记录OOM Kill事件。
- 记录进程数量限制触发次数。

## 系统架构

```text
                  AgentFlow CLI
                        │
           ┌────────────┴────────────┐
           │                         │
        prepare                     run
           │                         │
     Policy Parser              Task Runner
           │                         │
     OCI Generator          ┌────────┴────────┐
           │                │                 │
       OCI Bundle ───────► runc        Resource Monitor
                            │                 │
                         systemd              │
                            │                 │
             ┌──────────────┴─────────────────┘
             │
        Linux Kernel
             │
      ┌──────┴───────┐
      │              │
  Namespace      Cgroups v2
   环境隔离        资源管理
```

AgentFlow将任务执行划分为两个阶段。

- **Prepare**：解析执行策略，生成包含工作目录挂载、网络隔离和资源限制的OCI配置。
- **Run**：执行容器任务，负责超时控制、信号处理、输出捕获、资源采集和容器清理。

## 技术栈

| 技术 | 用途 |
|---|---|
| Go | 核心运行时与CLI开发 |
| OCI Runtime Specification | 容器运行配置标准 |
| runc | 底层容器运行时 |
| Linux Namespace | 运行环境隔离 |
| Cgroups v2 | 资源限制与统计 |
| systemd | 控制组管理与权限委托 |
| D-Bus | 用户级systemd通信 |
| Bash | 实验环境与自动化脚本 |
| Python | 集成测试与结果验证 |

## 项目结构

```text
AgentFlow/
├── main.go
├── go.mod
├── policy.json
├── README.md
├── internal/
│   ├── policy/
│   │   └── policy.go
│   ├── oci/
│   │   ├── workspace.go
│   │   ├── network.go
│   │   └── resources.go
│   └── runner/
│       ├── run.go
│       ├── output.go
│       └── stats.go
├── script/
├── tests/
└── doc/
    ├── ChangeLog.md
    └── RoadMap.md
```

| 模块 | 职责 |
|---|---|
| main.go | CLI参数解析与命令分发 |
| internal/policy | 策略定义与解析 |
| internal/oci | OCI配置生成 |
| internal/runner | 容器执行与资源监控 |
| script | 分版本实验脚本与集成用例 |
| tests | 统一测试入口、CLI和运行时测试 |
| doc | 项目文档与实验报告 |

## 环境要求

项目当前开发环境：

- Ubuntu 22.04 / WSL2
- Go 1.27.4
- runc 1.3.4
- Cgroups v2
- systemd
- dbus-user-session
- BusyBox Static
- Python 3

Rootless资源管理需要用户级systemd正常运行，并获得CPU、Memory和PIDs控制器的委托。

检查Cgroups版本：

```bash
stat -fc %T /sys/fs/cgroup
```

预期输出：

```text
cgroup2fs
```

检查用户级控制器：

```bash
cg="/sys/fs/cgroup/user.slice/user-$(id -u).slice/user@$(id -u).service"

cat "$cg/cgroup.controllers"
```

输出应包含：

```text
cpu memory pids
```

## 快速开始

### 1. 编译项目

```bash
go build -o agentflow .
```

### 2. 创建OCI Bundle

```bash
mkdir -p tmp

lab=$(mktemp -d "$PWD/tmp/agentflow-demo.XXXXXX")

bundle="$lab/bundle"
workspace="$lab/workspace"

mkdir -p "$bundle/rootfs/bin"
mkdir -p "$workspace"

cp /bin/busybox "$bundle/rootfs/bin/"

echo "Hello AgentFlow" > "$workspace/input.txt"

runc spec --rootless --bundle "$bundle"
```

### 3. 设置容器执行命令

```bash
python3 - "$bundle/config.json" <<'PY'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
config = json.loads(path.read_text())

config["process"]["terminal"] = False
config["process"]["capabilities"] = {}

config["process"]["args"] = [
    "/bin/busybox",
    "cat",
    "/work/input.txt"
]

path.write_text(json.dumps(config, indent=2))
PY
```

### 4. 配置执行策略

编辑项目根目录下的`policy.json`。

```json
{
    "workspace_mode": "ro",
    "network": "isolated",
    "resources": {
        "cpu_millis": 200,
        "memory_mb": 128,
        "pids_limit": 32
    }
}
```

### 5. 生成OCI配置

```bash
./agentflow prepare \
    "$bundle/config.json" \
    "$workspace" \
    --policy policy.json \
    > "$bundle/config.next.json" &&
mv "$bundle/config.next.json" "$bundle/config.json"
```

### 6. 执行任务

```bash
./agentflow run --bundle "$bundle" --timeout 5s
```

执行成功后，返回的JSON中应包含：

```json
{
    "cli_exit_code": 0,
    "workload_started": true,
    "stdout": "Hello AgentFlow\n",
    "stderr": "",
    "timed_out": false,
    "cancelled": false
}
```

## CLI

### prepare

通过策略文件生成OCI配置。

```bash
./agentflow prepare <config.json> <workspace> --policy <policy.json>
```

直接指定Workspace权限。

```bash
./agentflow prepare <config.json> <workspace> ro

./agentflow prepare <config.json> <workspace> rw
```

生成的OCI配置通过标准输出返回。

### run

执行指定的OCI Bundle。

```bash
./agentflow run --bundle <bundle> --timeout <duration>
```

| 参数 | 说明 |
|---|---|
| --bundle | OCI Bundle目录 |
| --timeout | 最大执行时间，支持ms、s、m等单位 |

## 策略配置

### Workspace

| 配置值 | 说明 |
|---|---|
| ro | 只读挂载 |
| rw | 读写挂载 |

Workspace统一挂载至容器内部的`/work`目录。

### Network

| 配置值 | 说明 |
|---|---|
| isolated | 创建独立网络命名空间 |
| host | 共享宿主机网络命名空间 |

默认使用`isolated`模式。

### Resources

| 字段 | 单位 | 说明 |
|---|---|---|
| cpu_millis | 毫核 | CPU时间配额 |
| memory_mb | MiB | 内存使用上限 |
| pids_limit | 个 | 任务数量上限 |

CPU配额对应关系：

| cpu_millis | CPU配额 |
|---:|---:|
| 100 | 0.1核 |
| 200 | 0.2核 |
| 500 | 0.5核 |
| 1000 | 1核 |
| 2000 | 2核 |

资源配置为0时不额外设置对应限制，CPU最小非零配置为10毫核。

## 执行结果

AgentFlow通过JSON返回任务执行状态、程序输出和资源统计。

```json
{
    "cancelled": false,
    "cli_exit_code": 0,
    "resources": {
        "cpu_usage_usec": 1021696,
        "cpu_throttled_usec": 4049278,
        "memory_peak_bytes": 5218304,
        "oom_kills": 0,
        "pids_limit_hits": 0
    },
    "stderr": "",
    "stderr_truncated": false,
    "stdout": "",
    "stdout_truncated": false,
    "timed_out": false,
    "workload_started": true
}
```

### 执行状态

| 字段 | 说明 |
|---|---|
| cli_exit_code | AgentFlow退出码 |
| workload_started | 容器初始化进程启动标记 |
| cleanup_error | 清理失败时返回错误详情，退出码为125，保留任务输出和资源统计 |
| timed_out | 是否超时 |
| cancelled | 是否主动取消 |
| stdout | 标准输出 |
| stderr | 标准错误 |
| stdout_truncated | 标准输出是否截断 |
| stderr_truncated | 标准错误是否截断 |

标准输出和标准错误分别限制为64KiB。

### 资源统计

| 字段 | 说明 |
|---|---|
| cpu_usage_usec | CPU累计使用时间，微秒 |
| cpu_throttled_usec | CPU累计节流时间，微秒 |
| memory_peak_bytes | 内存使用峰值，字节 |
| oom_kills | OOM Kill次数 |
| pids_limit_hits | 任务数量限制触发次数 |

当前资源采集周期为100ms，未成功采集时`resources`为`null`。

### 退出码

| 退出码 | 说明 |
|---:|---|
| 0 | 正常执行完成 |
| 124 | 执行超时 |
| 125 | 运行时错误 |
| 130 | 主动取消 |
| 其他 | 容器程序退出码或执行错误 |

## 集成测试

```bash
bash test/run_all.sh
```

统一入口依次检查CLI、清理失败时的JSON、基础执行、网络隔离、资源限制和安全策略。脚本会创建临时Bundle并启动本地HTTP服务，任一套测试失败即返回非零退出码。

## 项目文档

- [版本更新记录](doc/ChangeLog.md)
- [项目开发路线](doc/RoadMap.md)