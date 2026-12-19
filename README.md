# AgentFlow

基于Go、OCI和runc实现的轻量级AI Agent沙箱运行时。

AgentFlow面向AI Agent执行Shell命令、运行代码、操作文件等场景，通过Linux内核提供的隔离机制和资源控制机制，为任务提供可配置、可限制、可观测的执行环境。

项目使用声明式安全策略描述任务的执行权限，通过OCI Runtime Specification生成容器运行配置，使用runc管理容器生命周期，并以结构化JSON返回执行结果和资源使用情况。

## 核心特性

- **进程隔离**：基于Linux Namespace和OCI容器提供独立的进程执行环境。
- **文件系统控制**：支持Workspace挂载、只读访问、读写访问、敏感路径遮蔽和指定目录只读。
- **网络隔离**：支持独立网络命名空间和宿主机网络模式。
- **资源限制**：基于Cgroup v2限制CPU、内存和任务数量。
- **资源监控**：采集CPU使用时间、CPU节流时间、内存峰值、OOM事件和进程限制事件。
- **系统调用过滤**：基于Seccomp限制指定系统调用。
- **权限控制**：清空Linux Capabilities，启用NoNewPrivileges和只读根文件系统。
- **生命周期管理**：支持执行超时、主动取消、容器清理和临时状态管理。
- **输出控制**：分别捕获标准输出和标准错误，限制输出缓冲区大小。
- **声明式策略**：通过JSON文件统一管理沙箱执行策略。
- **结构化结果**：以JSON格式返回执行状态、输出内容和资源统计信息。
- **Rootless运行**：支持普通用户通过runc和systemd运行容器。

## 项目背景

AI Agent在执行任务时，通常需要调用外部工具完成以下操作。

- 执行模型生成的Shell命令
- 运行Python、Go等程序
- 读取和修改项目文件
- 安装依赖和执行构建任务
- 调用网络服务

直接在宿主机执行这些操作可能产生多种问题。

| 问题 | AgentFlow的处理方式 |
|---|---|
| 任务陷入死循环 | 执行超时与CPU配额 |
| 程序持续申请内存 | 内存上限与OOM事件监控 |
| 大量创建子进程 | PIDs限制 |
| 修改宿主机敏感文件 | Workspace控制与路径保护 |
| 读取项目中的敏感信息 | MaskedPaths |
| 访问宿主机网络服务 | Network Namespace |
| 调用高风险系统调用 | Seccomp过滤 |
| 程序尝试提升权限 | Capabilities与NoNewPrivileges |
| 持续产生大量输出 | 有限输出缓冲区 |
| 任务异常终止 | 容器强制清理 |

AgentFlow将这些控制能力整合到统一的任务执行流程中，使调用方能够通过策略文件管理任务权限，并根据执行结果进行后续处理。

## 技术栈

| 技术 | 用途 |
|---|---|
| Go | 核心运行时与CLI开发 |
| OCI Runtime Specification | 容器运行配置标准 |
| runc | 容器创建与生命周期管理 |
| Linux Namespace | 进程、网络、挂载等资源隔离 |
| Cgroup v2 | 资源限制与使用情况统计 |
| systemd | Rootless环境下的Cgroup管理 |
| Seccomp | 系统调用过滤 |
| Linux Capabilities | 进程权限控制 |
| BusyBox | 轻量级实验Rootfs |
| Python | 集成测试与实验数据处理 |
| Bash | 自动化测试与环境构建 |

## 系统架构

```mermaid
flowchart TD
    A[User / AI Agent] --> B[AgentFlow CLI]

    B --> C[Policy Manager]
    D[policy.json] --> C

    C --> E[OCI Config Builder]
    F[Original OCI Config] --> E

    E --> G[OCI Bundle]

    G --> H[Runtime Runner]

    H --> I[runc]
    H --> J[Resource Monitor]
    H --> K[Output Capture]
    H --> L[Timeout and Cancellation]

    I --> M[Linux Kernel]

    M --> N[Namespaces]
    M --> O[Cgroup v2]
    M --> P[Seccomp]
    M --> Q[Capabilities]
    M --> R[Mounts]

    O --> J

    I --> S[Execution Result]
    J --> S
    K --> S
    L --> S

    S --> T[JSON Output]
```

### 核心模块

| 模块 | 职责 |
|---|---|
| CLI | 解析用户命令和参数，调用对应功能 |
| Policy | 读取、校验和合并执行策略 |
| OCI | 将执行策略转换为OCI运行配置 |
| Runner | 管理容器执行、超时、取消和清理 |
| Resource Monitor | 采集容器资源使用情况 |
| Output Capture | 捕获并限制任务输出 |
| ExitCode | 统一管理CLI退出码 |

## 工作流程

AgentFlow将一次任务执行分为配置准备和容器执行两个阶段。

### 1. Prepare

读取已有的OCI配置文件和用户策略，生成新的容器运行配置。

```text
OCI Config + Workspace + Policy
               │
               ▼
        Read and Validate
               │
               ▼
        Apply Workspace
               │
               ▼
         Apply Network
               │
               ▼
        Apply Resources
               │
               ▼
         Apply Security
               │
               ▼
       Updated OCI Config
```

### 2. Run

运行准备好的OCI Bundle，监控任务状态并收集执行结果。

```text
            OCI Bundle
                │
                ▼
      Create Runtime State
                │
                ▼
           Start runc
                │
       ┌────────┼────────┐
       ▼        ▼        ▼
    Resource  Output   Context
    Monitor   Capture  Control
       │        │        │
       └────────┼────────┘
                ▼
         Wait for Exit
                │
                ▼
        Cleanup Container
                │
                ▼
          JSON Result
```

## 环境要求

- Linux或WSL2
- Go 1.27.4
- runc
- Cgroup v2
- systemd
- dbus-user-session
- BusyBox Static
- Python 3
- Bash

当前开发环境使用Ubuntu 22.04和WSL2。

### 安装运行依赖

```bash
sudo apt update

sudo apt install -y \
    runc \
    busybox-static \
    dbus-user-session \
    python3
```

### 检查运行环境

```bash
go version

runc --version

stat -fc %T /sys/fs/cgroup

ps -p 1 -o pid,comm

systemctl --user is-system-running
```

Cgroup文件系统类型应为`cgroup2fs`，PID 1应为`systemd`。

### 检查Cgroup控制器

```bash
cg="/sys/fs/cgroup/user.slice/user-$(id -u).slice/user@$(id -u).service"

cat "$cg/cgroup.controllers"

cat "$cg/cgroup.subtree_control"
```

资源限制功能需要`cpu`、`memory`和`pids`控制器。

如果当前用户未获得相应控制器的管理权限，可以通过systemd配置资源控制器委托。

```bash
sudo mkdir -p /etc/systemd/system/user@.service.d

sudo tee /etc/systemd/system/user@.service.d/delegate.conf <<'EOF'
[Service]
Delegate=cpu memory pids
EOF

sudo systemctl daemon-reload
```

重新启动用户会话，使配置生效。

WSL2用户可以在Windows PowerShell中执行以下命令后重新进入WSL。

```powershell
wsl --shutdown
```

## 快速开始

### 1. 编译项目

在项目根目录执行以下命令。

```bash
go build -o agentflow .
```

查看帮助信息。

```bash
./agentflow --help
```

### 2. 创建OCI Bundle

创建临时实验目录，并使用BusyBox构建最小Rootfs。

```bash
mkdir -p "$PWD/tmp"

demo=$(mktemp -d "$PWD/tmp/agentflow-demo.XXXXXX")

bundle="$demo/bundle"
workspace="$demo/workspace"

mkdir -p "$bundle/rootfs/bin"
mkdir -p "$bundle/rootfs/work"
mkdir -p "$workspace"

cp /bin/busybox "$bundle/rootfs/bin/"

echo "Hello AgentFlow" > "$workspace/input.txt"
```

使用runc生成基础OCI配置。

```bash
runc spec --rootless --bundle "$bundle"
```

设置容器执行命令。

```bash
python3 - "$bundle/config.json" <<'PY'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
config = json.loads(path.read_text())

config["process"]["terminal"] = False
config["process"]["cwd"] = "/work"

config["process"]["args"] = [
    "/bin/busybox",
    "cat",
    "/work/input.txt"
]

config["mounts"] = [
    mount for mount in config["mounts"]
    if mount["destination"] in ("/proc", "/dev")
]

path.write_text(json.dumps(config, indent=2))
PY
```

此时目录结构如下。

```text
agentflow-demo/
├── bundle/
│   ├── config.json
│   └── rootfs/
│       ├── bin/
│       │   └── busybox
│       └── work/
└── workspace/
    └── input.txt
```

### 3. 配置执行策略

创建策略文件。

```bash
cat > "$demo/policy.json" <<'EOF'
{
  "workspace_mode": "ro",
  "network": "isolated",
  "resources": {
    "cpu_millis": 200,
    "memory_mb": 128,
    "pids_limit": 32
  }
}
EOF
```

该策略将Workspace设置为只读，启用网络隔离，并将CPU限制为0.2个逻辑核心、内存限制为128MiB、任务数量限制为32。

### 4. 生成OCI配置

```bash
./agentflow prepare \
    "$bundle/config.json" \
    "$workspace" \
    --policy "$demo/policy.json" \
    > "$bundle/config.next.json" &&
mv "$bundle/config.next.json" "$bundle/config.json"
```

`prepare`将生成的OCI配置写入标准输出。

使用临时文件保存结果，可以避免Shell重定向提前清空原始配置文件。

### 5. 执行任务

```bash
./agentflow run \
    --bundle "$bundle" \
    --timeout 5s
```

示例输出如下。

```json
{
  "cancelled": false,
  "cli_exit_code": 0,
  "resources": null,
  "stderr": "",
  "stderr_truncated": false,
  "stdout": "Hello AgentFlow\n",
  "stdout_truncated": false,
  "timed_out": false,
  "workload_started": true
}
```

短时间任务可能在资源采样前结束，此时`resources`为`null`。

## CLI使用说明

### prepare

根据Workspace和执行策略生成OCI配置。

```bash
./agentflow prepare <config.json> <workspace> <ro|rw>
```

也可以通过策略文件进行配置。

```bash
./agentflow prepare <config.json> <workspace> --policy <policy.json>
```

| 参数 | 说明 |
|---|---|
| `config.json` | 原始OCI配置文件 |
| `workspace` | 宿主机工作目录 |
| `ro` | Workspace只读挂载 |
| `rw` | Workspace读写挂载 |
| `--policy` | 指定策略文件 |

### run

执行已经准备好的OCI Bundle。

```bash
./agentflow run --bundle <bundle> --timeout <duration>
```

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--bundle` | OCI Bundle目录 | 必填 |
| `--timeout` | 任务执行超时时间 | `2s` |

超时时间使用Go的Duration格式。

```text
500ms
2s
30s
1m
1m30s
```

`run`直接使用Bundle中的`config.json`，执行前需要通过`prepare`应用策略。

## 执行策略

AgentFlow使用JSON文件统一描述任务的文件系统权限、网络权限、资源配额和安全规则。

完整策略示例如下。

```json
{
  "workspace_mode": "rw",
  "network": "isolated",
  "resources": {
    "cpu_millis": 200,
    "memory_mb": 128,
    "pids_limit": 32
  },
  "security": {
    "deny_syscalls": [
      "mkdir",
      "mkdirat"
    ],
    "masked_paths": [
      "/work/.env",
      "/work/.git"
    ],
    "readonly_paths": [
      "/work/config"
    ]
  }
}
```

### Workspace

| 配置 | 含义 |
|---|---|
| `ro` | 允许读取文件，禁止写入 |
| `rw` | 允许读取、创建和修改文件 |

AgentFlow通过Bind Mount将宿主机工作目录挂载到容器内的`/work`。

```text
Host                                  Container
─────────────────────────────────────────────────
workspace/                            /work/
├── src/                 ────────►    ├── src/
├── config/                           ├── config/
├── output/                           ├── output/
├── .env                              ├── .env
└── .git/                             └── .git/
```

Workspace的整体权限可以配合路径保护规则使用，实现更细粒度的访问控制。

### Network

| 配置 | 含义 |
|---|---|
| `isolated` | 创建独立的Network Namespace |
| `host` | 共享宿主机Network Namespace |

默认使用`isolated`模式。

在独立网络命名空间中运行时，容器拥有独立的网络协议栈、网络接口和路由表。当前实现不为其额外配置外部网络连接。

### Resources

| 字段 | 类型 | 单位 | 说明 |
|---|---|---|---|
| `cpu_millis` | int64 | mCPU | CPU配额 |
| `memory_mb` | int64 | MiB | 内存上限 |
| `pids_limit` | int64 | 个 | 任务数量上限 |

资源配置为0时，保留对应的原始OCI资源配置。

#### CPU限制

CPU配额使用毫核表示。

| CPU配置 | 对应计算能力 |
|---|---|
| 100 | 0.1核 |
| 200 | 0.2核 |
| 500 | 0.5核 |
| 1000 | 1核 |
| 2000 | 2核 |

AgentFlow使用100000微秒作为CPU调度周期。

```text
Period = 100000μs

Quota = CPU Millis × Period / 1000
```

当`cpu_millis`设置为200时，生成的OCI配置如下。

```json
{
  "cpu": {
    "period": 100000,
    "quota": 20000
  }
}
```

对应的Cgroup v2配置如下。

```text
cpu.max

20000 100000
```

该Cgroup中的所有任务在每100毫秒周期内共享20毫秒的CPU执行时间。配额耗尽后，内核对其进行节流，等待下一周期恢复配额。

#### 内存限制

```json
{
  "memory_mb": 128
}
```

对应的OCI配置如下。

```json
{
  "memory": {
    "limit": 134217728
  }
}
```

通过Cgroup v2的`memory.max`限制内存使用，并通过`memory.events`监控OOM事件。

#### PIDs限制

```json
{
  "pids_limit": 32
}
```

对应的OCI配置如下。

```json
{
  "pids": {
    "limit": 32
  }
}
```

通过`pids.max`限制Cgroup中的任务数量，包括进程和线程。

达到上限后，新的任务创建请求可能返回`EAGAIN`，已有任务仍可继续运行。

### Security

安全策略由默认安全规则和用户自定义规则组成。

AgentFlow在生成OCI配置时统一合并规则并去除重复项。

#### 默认安全规则

| 安全机制 | 默认行为 |
|---|---|
| Rootfs | 只读 |
| Capabilities | 清空全部能力集合 |
| NoNewPrivileges | 启用 |
| Seccomp | 启用默认系统调用过滤 |
| MaskedPaths | 遮蔽敏感系统路径 |
| ReadonlyPaths | 限制敏感系统路径写入 |

#### Seccomp

AgentFlow使用Seccomp过滤系统调用，默认采用允许执行、指定调用拒绝的策略。

默认禁止以下系统调用。

| 系统调用 | 功能 |
|---|---|
| `mount` | 挂载文件系统 |
| `umount2` | 卸载文件系统 |
| `pivot_root` | 切换根文件系统 |
| `ptrace` | 跟踪和控制其他进程 |
| `bpf` | 操作内核BPF对象 |

用户可以通过`deny_syscalls`追加过滤规则。

```json
{
  "security": {
    "deny_syscalls": [
      "mkdir",
      "mkdirat"
    ]
  }
}
```

命中禁止规则的系统调用将返回`EPERM`。

对应的OCI Seccomp规则使用以下配置。

```json
{
  "defaultAction": "SCMP_ACT_ALLOW",
  "syscalls": [
    {
      "names": [
        "mount",
        "umount2",
        "pivot_root",
        "ptrace",
        "bpf",
        "mkdir",
        "mkdirat"
      ],
      "action": "SCMP_ACT_ERRNO",
      "errnoRet": 1
    }
  ]
}
```

#### MaskedPaths

用于遮蔽容器内指定路径的原始内容。

```json
{
  "security": {
    "masked_paths": [
      "/work/.env",
      "/work/.git"
    ]
  }
}
```

适用于保护环境变量文件、Git元数据等敏感内容。

#### ReadonlyPaths

用于限制指定目录或文件的写入权限。

```json
{
  "security": {
    "readonly_paths": [
      "/work/config"
    ]
  }
}
```

即使Workspace整体为读写模式，指定路径仍然保持只读。

#### 路径权限示例

当Workspace设置为`rw`，并应用上述路径保护规则时，各目录的访问权限如下。

| 路径 | 读取原始内容 | 写入 |
|---|---|---|
| `/work/src` | 允许 | 允许 |
| `/work/output` | 允许 | 允许 |
| `/work/config` | 允许 | 禁止 |
| `/work/.env` | 遮蔽 | 无法修改原文件 |
| `/work/.git` | 遮蔽 | 无法修改原目录内容 |

## 资源监控

AgentFlow通过容器初始进程的PID定位所属Cgroup，并使用独立Goroutine采集资源统计信息。

```text
Container PID
      │
      ▼
/proc/<pid>/cgroup
      │
      ▼
/sys/fs/cgroup/<path>
      │
      ├── cpu.stat
      ├── memory.peak
      ├── memory.events
      └── pids.events
```

当前资源监控使用100ms周期采样，并在任务结束时尝试进行最后一次采样。

### 监控指标

| JSON字段 | 数据来源 | 含义 |
|---|---|---|
| `cpu_usage_usec` | `cpu.stat` | CPU累计使用时间，单位为微秒 |
| `cpu_throttled_usec` | `cpu.stat` | CPU累计节流时间，单位为微秒 |
| `memory_peak_bytes` | `memory.peak` | 内存使用峰值，单位为字节 |
| `oom_kills` | `memory.events` | OOM Kill次数 |
| `pids_limit_hits` | `pids.events` | PIDs上限触发次数 |

示例结果如下。

```json
{
  "resources": {
    "cpu_usage_usec": 1021696,
    "cpu_throttled_usec": 4049278,
    "memory_peak_bytes": 5218304,
    "oom_kills": 0,
    "pids_limit_hits": 0
  }
}
```

资源指标可以帮助调用方判断任务运行期间是否出现CPU节流、内存不足或任务数量超限等情况。

## 执行结果

AgentFlow使用结构化JSON返回执行信息，便于上层程序解析和处理。

### 正常执行

```json
{
  "cancelled": false,
  "cli_exit_code": 0,
  "resources": {
    "cpu_usage_usec": 17217,
    "cpu_throttled_usec": 0,
    "memory_peak_bytes": 4706304,
    "oom_kills": 0,
    "pids_limit_hits": 0
  },
  "stderr": "",
  "stderr_truncated": false,
  "stdout": "hello AgentFlow\n",
  "stdout_truncated": false,
  "timed_out": false,
  "workload_started": true
}
```

### 内存超限

```json
{
  "cancelled": false,
  "cli_exit_code": 137,
  "resources": {
    "cpu_usage_usec": 63082,
    "cpu_throttled_usec": 0,
    "memory_peak_bytes": 134217728,
    "oom_kills": 1,
    "pids_limit_hits": 0
  },
  "stderr": "Killed\n",
  "stderr_truncated": false,
  "stdout": "allocating memory\nmemory worker exit code: 137\n",
  "stdout_truncated": false,
  "timed_out": false,
  "workload_started": true
}
```

### 执行超时

```json
{
  "cancelled": false,
  "cli_exit_code": 124,
  "resources": {
    "cpu_usage_usec": 7132,
    "cpu_throttled_usec": 0,
    "memory_peak_bytes": 4661248,
    "oom_kills": 0,
    "pids_limit_hits": 0
  },
  "stderr": "",
  "stderr_truncated": false,
  "stdout": "",
  "stdout_truncated": false,
  "timed_out": true,
  "workload_started": true
}
```

### 字段说明

| 字段 | 类型 | 含义 |
|---|---|---|
| `cli_exit_code` | int | AgentFlow退出码 |
| `workload_started` | bool | 是否检测到容器初始进程PID文件 |
| `timed_out` | bool | 是否执行超时 |
| `cancelled` | bool | 是否被主动取消 |
| `stdout` | string | 标准输出 |
| `stderr` | string | 标准错误 |
| `stdout_truncated` | bool | 标准输出是否被截断 |
| `stderr_truncated` | bool | 标准错误是否被截断 |
| `resources` | object/null | 资源统计信息 |
| `cleanup_error` | string | 清理失败时的错误信息 |

## 退出码

AgentFlow通过`internal/exitcode`统一管理CLI退出码。

| 退出码 | 含义 |
|---|---|
| 0 | 执行成功 |
| 1 | 一般执行失败 |
| 2 | CLI参数错误 |
| 124 | 执行超时 |
| 125 | 运行时初始化、容器启动或清理失败 |
| 130 | 用户主动中断 |
| 其他 | 容器任务返回的退出码 |

容器任务自身也可能返回相同的退出码，调用方可以结合`timed_out`、`cancelled`、`workload_started`和资源统计信息判断具体原因。

## 生命周期管理

### 独立运行状态

每次执行任务时，AgentFlow都会创建独立的临时状态目录，并使用目录名称作为容器ID。

```text
/tmp/
├── agentflow-runc-123456/
│   └── init.pid
├── agentflow-runc-234567/
│   └── init.pid
└── agentflow-runc-345678/
    └── init.pid
```

不同任务使用独立的runc状态目录，避免容器ID和运行状态之间发生冲突。

### 超时控制

通过Go Context管理任务的执行时间。

```go
ctx, cancel := context.WithTimeout(signalCtx, timeout)
```

当任务超过指定时间后，AgentFlow终止runc执行流程，并进入容器清理阶段。

### 主动取消

通过`signal.NotifyContext`监听中断信号。

用户可以使用`Ctrl+C`取消正在执行的任务。

### 容器清理

任务正常结束、执行失败、超时或被取消后，AgentFlow统一执行容器清理流程。

```text
Task Finished
      │
      ▼
Stop Resource Monitor
      │
      ▼
runc delete --force
      │
      ▼
Remove PID File
      │
      ▼
Remove Runtime State
```

清理过程使用独立的Context和超时时间，避免任务Context取消后清理操作无法继续执行。

清理失败时，执行结果中会包含`cleanup_error`。

## 输出控制

AgentFlow通过自定义`CappedOutput`实现`io.Writer`接口，分别捕获任务的标准输出和标准错误。

| 输出类型 | 缓冲区上限 |
|---|---|
| stdout | 64KiB |
| stderr | 64KiB |

当输出超过缓冲区上限时，AgentFlow保留前64KiB内容，继续接收并丢弃超出部分，同时设置相应的截断标记。

```json
{
  "stdout_truncated": true,
  "stderr_truncated": false
}
```

该机制用于控制输出缓冲区的内存占用，避免任务持续输出大量数据导致运行时内存不断增长。

## 项目结构

```text
AgentFlow/
├── main.go                     # CLI入口
├── go.mod                      # Go模块配置
├── policy.json                 # 示例执行策略
├── README.md                   # 项目说明
│
├── internal/
│   ├── exitcode/
│   │   └── exitcode.go         # 统一退出码
│   │
│   ├── policy/
│   │   ├── policy.go           # 策略解析与校验
│   │   └── security.go         # 默认安全策略与规则合并
│   │
│   ├── oci/
│   │   ├── prepare.go          # OCI配置生成入口
│   │   ├── workspace.go        # Workspace挂载
│   │   ├── network.go          # 网络隔离
│   │   ├── resources.go        # 资源限制
│   │   ├── security.go         # 基础安全配置
│   │   ├── seccomp.go          # 系统调用过滤
│   │   └── paths.go            # 路径保护
│   │
│   └── runner/
│       ├── run.go              # 容器执行与生命周期管理
│       ├── exit.go             # 退出状态解析
│       ├── stats.go            # 资源统计
│       └── ...                 # 输出缓冲区等实现
│
├── tests/
│   ├── run_all.sh              # 统一测试入口
│   ├── cli_test.py             # CLI测试
│   └── runtime_test.py         # 运行时集成测试
│
├── script/
│   ├── v0.1/                   # 基础运行时实验
│   ├── v0.2/                   # 资源控制实验
│   └── v0.3/                   # 安全策略实验
│
└── doc/
    ├── ChangeLog.md            # 版本更新记录
    └── RoadMap.md              # 项目开发计划
```

## 测试

### 编译检查

```bash
go build -o agentflow .

go vet ./...
```

### 运行集成测试

```bash
bash tests/run_all.sh
```

### 测试内容

| 测试类别 | 验证内容 |
|---|---|
| CLI | 参数解析、帮助信息、错误码 |
| 基础执行 | 正常退出、非零退出、启动失败 |
| 生命周期 | 执行超时、容器清理、清理失败 |
| 网络隔离 | Network Namespace与HTTP访问 |
| CPU限制 | CPU配额与节流统计 |
| 内存限制 | 内存上限与OOM Kill |
| PIDs限制 | 任务创建限制与事件统计 |
| 安全配置 | Capabilities、NoNewPrivileges、只读Rootfs |
| Seccomp | 系统调用过滤与规则合并 |
| 路径保护 | 文件遮蔽、目录遮蔽和只读路径 |

## 实验结果

以下数据来自WSL2环境下的实际运行实验。

### 网络隔离

宿主机在`127.0.0.1:8765`启动HTTP服务，容器通过BusyBox wget访问该服务。

| 运行环境 | Network Namespace | HTTP访问 |
|---|---|---|
| WSL宿主机 | `4026531833` | 成功 |
| Host模式 | `4026531833` | 成功 |
| Isolated模式 | `4026532227` | 连接被拒绝 |

### 资源限制

| 测试项目 | 配置 | 实验结果 |
|---|---|---|
| CPU | 200mCPU | 运行5秒，累计使用CPU约1.022秒 |
| CPU节流 | 200mCPU | 累计节流约4.049秒 |
| 内存 | 128MiB | 内存峰值128MiB |
| OOM | 超额申请内存 | 触发1次OOM Kill |
| PIDs | 32 | 触发1次任务数量限制 |
| Timeout | 2秒 | 超时终止并返回124 |

### Seccomp

在自定义策略中禁止`mkdir`和`mkdirat`系统调用。

| 操作 | 未禁止目录创建 | 禁止目录创建 |
|---|---|---|
| 读取文件 | 成功 | 成功 |
| 创建普通文件 | 成功 | 成功 |
| 创建目录 | 成功 | EPERM |

### 路径保护

在读写Workspace中应用MaskedPaths和ReadonlyPaths。

| 操作 | 默认Workspace | 启用路径保护 |
|---|---|---|
| 读取`.env`原始内容 | 成功 | 已遮蔽 |
| 读取`.git`原始内容 | 成功 | 已遮蔽 |
| 读取配置文件 | 成功 | 成功 |
| 修改配置文件 | 成功 | EROFS |
| 创建配置文件 | 成功 | EROFS |
| 修改源码 | 成功 | 成功 |
| 写入输出目录 | 成功 | 成功 |

## 设计特点

### 声明式策略管理

将文件访问权限、网络模式、资源配额和安全规则集中到策略文件中管理。

调用方可以为不同类型的Agent任务配置不同的执行权限，无需直接修改复杂的OCI配置。

### 策略与运行时分离

策略解析、OCI配置生成和容器执行分别由独立模块负责。

```text
Policy → OCI Config → Runtime
```

各模块通过明确的数据结构和配置文件进行交互，降低安全策略与底层运行时之间的耦合。

### 任务级资源观测

每次任务执行都对应独立的容器和Cgroup。

AgentFlow将资源使用情况与执行结果关联，使调用方能够区分程序执行失败、执行超时、资源耗尽等情况。

### 多层权限控制

AgentFlow组合使用多种Linux内核机制控制任务的执行权限。

| 控制层 | 实现机制 |
|---|---|
| 资源可见性 | Namespace |
| 资源使用量 | Cgroup v2 |
| 文件访问 | Bind Mount、MaskedPaths、ReadonlyPaths |
| 系统调用 | Seccomp |
| 进程特权 | Capabilities、NoNewPrivileges |
| 执行时间 | Context |
| 输出大小 | CappedOutput |

当前实现采用共享宿主机内核的容器隔离模型，使用可信OCI基础配置和Rootfs。安全策略在`prepare`阶段应用。

## 项目文档

| 文档 | 内容 |
|---|---|
| [ChangeLog](doc/ChangeLog.md) | 版本更新记录 |
| [RoadMap](doc/RoadMap.md) | 项目规划与开发路线 |

## 参考资料

- [OCI Runtime Specification](https://github.com/opencontainers/runtime-spec)
- [runc](https://github.com/opencontainers/runc)
- [Linux Cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html)
- [Linux Namespaces](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- [Linux Capabilities](https://man7.org/linux/man-pages/man7/capabilities.7.html)
- [Linux Seccomp](https://man7.org/linux/man-pages/man2/seccomp.2.html)
- [systemd Resource Control](https://www.freedesktop.org/software/systemd/man/latest/systemd.resource-control.html)
- [Go Context](https://pkg.go.dev/context)
- [Go os/exec](https://pkg.go.dev/os/exec)