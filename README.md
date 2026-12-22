# AgentFlow

AgentFlow是一个用Go实现的轻量级AI Agent沙箱运行时。它基于OCI和runc执行命令，让调用方为每次任务指定可访问的文件、网络环境、资源配额和执行时限，并通过JSON获取执行结果。

**v0.4.0** · Linux / WSL2 · Rootless runc · Cgroup v2

[快速开始](#quick-start) · [命令行](#cli) · [执行策略](#policy) · [资源监控](#monitoring) · [执行结果](#results) · [运行原理](#runtime) · [测试](#tests)

## 适用场景

例如，代码审查Agent需要读取仓库、运行检查命令并返回结果。调用方可以将项目目录只读挂载到`/work`，遮蔽`.env`和`.git`，启用网络隔离，再为任务分配0.2核CPU、128MiB内存和5秒执行时间。

如果任务需要修改代码，可以将工作目录切换为读写模式，同时保持`/work/config`只读。写入挂载目录的内容会保留在宿主机上。

| 能力 | 实现方式 |
|---|---|
| 执行环境 | 使用已有OCI Bundle，通过rootless runc创建和运行容器 |
| 文件访问 | 只读根文件系统、Workspace绑定挂载、路径遮蔽和局部只读 |
| 网络访问 | 独立Network Namespace或共享宿主机网络 |
| 进程权限 | 清空Capabilities、启用NoNewPrivileges、通过Seccomp过滤系统调用 |
| 资源管理 | 通过Cgroup v2限制CPU、内存和任务数量，记录资源使用与限制事件 |
| 生命周期 | 分阶段创建、启动、等待、终止和清理容器，支持超时和Ctrl+C取消 |
| 输出管理 | 独立采集stdout和stderr，每路最多保留64KiB |
| 结果反馈 | 区分CLI退出码、任务退出码、终止信号和失败原因 |

<a id="quick-start"></a>

## 快速开始

以下命令在项目根目录的同一个Bash会话中执行。示例使用静态链接的BusyBox构建最小根文件系统，让容器读取宿主机工作目录中的`input.txt`。

### 1. 准备环境

开发环境使用WSL2、Ubuntu 22.04、Go 1.27.4和runc 1.3.4。Go工具链版本以[go.mod](go.mod)为准。运行环境需要启用systemd和Cgroup v2，普通用户能够访问systemd用户会话。

在Ubuntu中安装运行和测试依赖。Go需要单独安装。

```bash
sudo apt update
sudo apt install -y runc busybox-static dbus-user-session python3
```

检查运行环境。

```bash
go version
runc --version
ps -p 1 -o comm=
stat -fc %T /sys/fs/cgroup
systemctl --user is-system-running

unit="user@$(id -u).service"
cg="/sys/fs/cgroup$(systemctl show "$unit" -p ControlGroup --value)"
cat "$cg/cgroup.controllers"
cat "$cg/cgroup.subtree_control"
```

PID 1应为`systemd`，Cgroup文件系统类型应为`cgroup2fs`。使用完整资源限制时，检查用户会话能否向子Cgroup下放`cpu`、`memory`和`pids`控制器。

<details>
<summary>WSL2下缺少控制器或用户会话时的排查方法</summary>

如果PID 1不是systemd，在WSL发行版的`/etc/wsl.conf`中启用systemd，保留已有配置。

```ini
[boot]
systemd=true
```

如果`systemctl --user`无法连接用户总线，确认已安装`dbus-user-session`，并检查`/run/user/$(id -u)/bus`是否存在。

如果当前用户缺少所需的控制器委托，可以为该用户的systemd服务添加配置。

```bash
sudo systemctl edit "user@$(id -u).service"
```

在编辑器中加入以下内容。

```ini
[Service]
Delegate=cpu memory pids
```

保存工作后，在Windows PowerShell中执行`wsl --shutdown`，重新进入WSL并检查控制器。该命令会停止当前所有运行中的WSL发行版。

</details>

### 2. 编译AgentFlow

```bash
go build -o agentflow .
./agentflow --help
```

### 3. 构建最小OCI Bundle

OCI Bundle由描述进程和隔离配置的`config.json`以及容器根文件系统`rootfs/`组成。示例将原始配置保存在Bundle外，方便调整策略后重新生成配置。

```bash
mkdir -p "$PWD/tmp"
demo=$(mktemp -d "$PWD/tmp/agentflow-demo.XXXXXX")
bundle="$demo/bundle"
workspace="$demo/workspace"

mkdir -p "$bundle/rootfs/bin" "$bundle/rootfs/work" "$workspace"
cp /bin/busybox "$bundle/rootfs/bin/busybox"
printf 'Hello AgentFlow\n' > "$workspace/input.txt"

runc spec --rootless --bundle "$bundle"
```

设置执行命令和工作目录，关闭交互终端，仅保留示例需要的基础挂载。

```bash
python3 - "$bundle/config.json" "$demo/base.json" <<'PY'
import json
import sys
from pathlib import Path

source, target = map(Path, sys.argv[1:])
config = json.loads(source.read_text())

config["process"]["terminal"] = False
config["process"]["cwd"] = "/work"
config["process"]["args"] = [
    "/bin/busybox", "cat", "/work/input.txt"
]
config["mounts"] = [
    mount for mount in config["mounts"]
    if mount["destination"] in ("/proc", "/dev")
]

target.write_text(json.dumps(config, indent=2))
PY
```

### 4. 编写策略并生成运行配置

```bash
cat > "$demo/policy.json" <<'JSON'
{
  "workspace_mode": "ro",
  "network": "isolated",
  "resources": {
    "cpu_millis": 200,
    "memory_mb": 128,
    "pids_limit": 32,
    "sampling_mode": "periodic"
  }
}
JSON
```

`prepare`将生成的OCI配置写入标准输出。先写入临时文件，生成成功后再替换Bundle中的`config.json`。

```bash
./agentflow prepare "$demo/base.json" "$workspace" \
    --policy "$demo/policy.json" > "$bundle/config.next.json" &&
    mv "$bundle/config.next.json" "$bundle/config.json"
```

### 5. 执行任务

```bash
./agentflow run --bundle "$bundle" --timeout 5s
```

成功时，JSON中的关键字段如下。

```json
{
  "status": "success",
  "cli_exit_code": 0,
  "workload_exit_code": 0,
  "workload_started": true,
  "stdout": "Hello AgentFlow\n",
  "stderr": "",
  "sampling_mode": "periodic"
}
```

修改`$demo/base.json`中的`process.args`可以更换执行命令。修改命令或策略后，重新执行第4步中的`prepare`命令，再执行`run`。任务结束后可继续使用该Bundle和Workspace。

<a id="cli"></a>

## 命令行

### prepare

```bash
./agentflow prepare <config.json> <workspace> <ro|rw>
./agentflow prepare <config.json> <workspace> --policy <policy.json>
```

| 参数 | 说明 |
|---|---|
| `config.json` | 原始OCI配置文件，包含待执行命令和根文件系统配置 |
| `workspace` | 需要挂载到容器内`/work`的宿主机目录 |
| `ro` / `rw` | 简写模式，指定只读或读写权限，使用默认网络和安全策略 |
| `--policy` | 从JSON文件读取完整策略 |

保留原始OCI配置用于重复生成。不要把输入文件同时用作Shell的`>`重定向目标，Shell会在程序读取前清空文件。

### run

```bash
./agentflow run --bundle <bundle> [--timeout <duration>]
```

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--bundle` | 包含`config.json`和根文件系统的目录 | 必填 |
| `--timeout` | 正数时长，支持`500ms`、`5s`、`1m30s`等Go Duration格式 | `2s` |

`run`直接读取Bundle中的`config.json`。它不会重新读取`policy.json`或自动执行`prepare`。请使用可信的OCI基础配置和Rootfs。容器与宿主机共享Linux内核。

<a id="policy"></a>

## 执行策略

项目根目录提供[示例策略](policy.json)。以下示例允许修改源码、保护配置目录并禁止创建目录。

```json
{
  "workspace_mode": "rw",
  "network": "isolated",
  "resources": {
    "cpu_millis": 200,
    "memory_mb": 128,
    "pids_limit": 32,
    "sampling_mode": "periodic"
  },
  "security": {
    "deny_syscalls": ["mkdir", "mkdirat"],
    "masked_paths": ["/work/.env", "/work/.git"],
    "readonly_paths": ["/work/config"]
  }
}
```

### 文件与网络

| 字段 | 可选值 | 行为 |
|---|---|---|
| `workspace_mode` | `ro` | 只读挂载工作目录 |
| `workspace_mode` | `rw` | 允许在宿主机权限范围内创建、修改和删除文件 |
| `network` | `isolated`（默认） | 创建独立网络命名空间，当前不额外配置外部网络连接 |
| `network` | `host` | 共享宿主机网络命名空间，可通过回环地址访问宿主机本地服务 |

在WSL2中，`host`指运行AgentFlow的Linux环境。可以使用[网络集成测试](test/runtime_test.py)检查两种模式下的网络命名空间和HTTP访问行为。

### 资源配置

| `resources`字段 | 单位 | 含义 |
|---|---|---|
| `cpu_millis` | mCPU | 1000表示一个逻辑核心的配额，非零配置最小为10 |
| `memory_mb` | MiB | Cgroup内存上限 |
| `pids_limit` | 个 | Cgroup中的任务数量上限，包括进程和线程 |
| `sampling_mode` | — | `periodic`或`final`，默认`periodic` |

三个数值字段省略或为0时，保留原始OCI配置中的相应设置。

AgentFlow使用100000微秒的CPU周期。示例中的200mCPU对应`cpu.max`的`20000 100000`，表示同一Cgroup中的任务每100ms共享20ms的CPU时间。128MiB对应`memory.max`的134217728字节，32对应`pids.max`的任务上限。

### 安全策略

`prepare`设置只读根文件系统，清空进程的Capabilities并启用NoNewPrivileges。挂载到`/work`的Workspace可以单独设置为读写模式。

| `security`字段 | 默认规则 | 作用 |
|---|---|---|
| `deny_syscalls` | `mount`、`umount2`、`pivot_root`、`ptrace`、`bpf` | 通过Seccomp拒绝指定系统调用，返回`EPERM` |
| `masked_paths` | `/proc/kcore`、`/proc/keys`、`/sys/firmware` | 遮蔽指定文件或目录的原始内容 |
| `readonly_paths` | `/proc/sys`、`/proc/sysrq-trigger` | 允许读取，限制写入 |

自定义规则与默认规则合并并去重。路径使用容器内的绝对路径，保留原始OCI配置中的路径保护规则。若基础配置已包含独立的Seccomp配置，`prepare`会报告冲突。

示例中的`mkdir`和`mkdirat`属于额外限制。如果构建工具需要创建目录，可以移除这两个自定义条目。更多设计说明见[安全策略](doc/design/SecurityPolicy.md)。

<a id="monitoring"></a>

## 资源监控

AgentFlow在容器创建后、用户程序启动前，通过初始进程的宿主机PID读取`/proc/<pid>/cgroup`，定位对应的Cgroup v2目录。

| 采样模式 | 采集过程 | 适用场景 |
|---|---|---|
| `periodic`（默认） | 启动时采样一次，每100ms采样，监控结束时再读一次。返回最近一次成功的快照 | 需要在退出采样失败时保留已有统计 |
| `final` | 任务结束后、清理容器前同步读取一次 | 希望减少运行期间文件读取的任务 |

`prepare`将采样模式写入OCI注解`dev.agentflow.sampling-mode`。已有Bundle中的显式设置继续生效。缺少注解时使用默认模式。

容器退出后，systemd可能在资源读取完成前回收对应的Cgroup。此时`final`模式可能返回`"resources": null`。`periodic`模式可以保留较早的快照，但可能遗漏最后一次成功采样之后发生的事件。

### 资源指标

| JSON字段 | 数据来源 | 含义 |
|---|---|---|
| `cpu_usage_usec` | `cpu.stat` → `usage_usec` | 累计CPU使用时间，单位为微秒 |
| `cpu_throttled_usec` | `cpu.stat` → `throttled_usec` | 累计CPU节流时间，单位为微秒 |
| `memory_peak_bytes` | `memory.peak` | 内存峰值，单位为字节 |
| `oom_kills` | `memory.events` → `oom_kill` | Cgroup中的OOM Kill次数 |
| `pids_limit_hits` | `pids.events` → `max` | 任务数量限制触发次数 |
| `sample_stage` | AgentFlow | 最后一次成功采样的阶段 |

`sampling_mode`表示选择的策略，`resources.sample_stage`表示返回的快照来自哪个阶段。`initial`表示初始采样，`periodic`表示周期采样，`on_stop`表示结束采样。两种模式都可能返回`on_stop`。

<a id="results"></a>

## 执行结果

调用方可以先读取`status`决定任务流程，再根据`failure_reason`、`signal`和资源事件分析失败原因。

### 正常执行

```json
{
  "status": "success",
  "cli_exit_code": 0,
  "workload_exit_code": 0,
  "workload_started": true,
  "timed_out": false,
  "cancelled": false,
  "sampling_mode": "periodic",
  "resources": {
    "cpu_usage_usec": 11395,
    "cpu_throttled_usec": 0,
    "memory_peak_bytes": 5185536,
    "oom_kills": 0,
    "pids_limit_hits": 0,
    "sample_stage": "on_stop"
  },
  "stdout": "hello AgentFlow\n",
  "stderr": "",
  "stdout_truncated": false,
  "stderr_truncated": false
}
```

### 典型场景

| 场景 | `status` | `failure_reason` | CLI退出码 | 任务退出码 |
|---|---|---|---:|---:|
| 正常完成 | `success` | — | 0 | 0 |
| 程序执行`exit 9` | `failed` | `nonzero_exit` | 9 | 9 |
| 进程被SIGTERM终止 | `failed` | `signal` | 143 | 143 |
| 初始进程收到SIGKILL且Cgroup记录了OOM Kill | `failed` | `possible_oom` | 137 | 137 |
| 执行超时，进程被SIGKILL终止 | `timed_out` | `timeout` | 124 | 137 |
| 用户取消，进程被SIGKILL终止 | `cancelled` | `cancelled` | 130 | 137 |
| 容器启动失败 | `runtime_error` | `startup_error` | 125 | `null` |
| 运行时等待失败，未获得退出状态 | `runtime_error` | `execution_error` | 125 | `null` |
| 任务成功但清理失败 | `runtime_error` | `cleanup_error` | 125 | 0 |

**如何判断退出码137？** 如果初始进程被SIGKILL终止，结果中会出现`"signal": "SIGKILL"`。如果内存申请子进程被杀，外层Shell读取其退出码后主动执行`exit 137`，AgentFlow会记录`nonzero_exit`。这两种情况都要结合`oom_kills`判断，单凭137无法确定OOM。

### 字段说明

| 字段 | 含义 |
|---|---|
| `status` | 整体执行状态 |
| `failure_reason` | 失败、取消或超时的原因，成功时省略 |
| `cli_exit_code` | AgentFlow返回给调用方的退出码 |
| `workload_exit_code` | 容器初始进程的退出码。由信号终止时为128加信号编号，未取得退出状态时为`null` |
| `signal` | 进程被信号终止时的信号名 |
| `workload_started` | `runc start`是否成功 |
| `timed_out` / `cancelled` | 是否触发超时或主动取消 |
| `stdout` / `stderr` | 分别捕获的标准输出和标准错误 |
| `stdout_truncated` / `stderr_truncated` | 对应输出是否超过缓冲区限制 |
| `sampling_mode` | 本次任务使用的采样模式 |
| `resources` | 资源快照，没有可用数据时为`null` |
| `resource_error` | 获取Cgroup路径或执行最终采样时报告的错误 |
| `cleanup_error` | 容器或运行状态清理失败时的错误信息 |

### CLI退出码

AgentFlow使用`0`表示成功、`1`表示一般失败、`2`表示参数错误、`124`表示超时、`125`表示运行时错误、`130`表示主动取消。任务自行退出时，CLI通常透传任务退出码。

参数解析或运行时初始化失败时，CLI可能仅向stderr输出错误。程序调用AgentFlow时，应检查stdout是否包含JSON，再解析结果。

<a id="runtime"></a>

## 运行原理

```mermaid
flowchart TD
    A["原始OCI配置 + Workspace + Policy"] --> B["agentflow prepare"]
    B --> C["OCI Bundle"]
    C --> D["agentflow run"]
    D --> E["启用Subreaper，建立输出管道"]
    E --> F["runc create"]
    F --> G["获取PID和Cgroup路径"]
    G --> H["runc start"]
    H --> I["等待任务结束"]
    I -->|正常退出| J["wait4回收进程"]
    I -->|超时或取消| K["runc kill"]
    K --> J
    J --> L["汇总资源统计"]
    L --> M["runc delete --force"]
    M --> N["等待管道读取完成，输出JSON"]
```

### 进程管理

- **创建** 每次执行创建独立的临时状态目录，并使用目录名作为容器ID。`runc create`完成后，初始进程已存在，用户命令尚未执行。
- **等待** AgentFlow启用Subreaper收养容器初始进程，通过`wait4`读取退出状态。任务结束后，调用方能区分程序主动退出和被信号终止。
- **超时与取消** Go Context管理执行时限和Ctrl+C通知。等待期间触发取消时，AgentFlow调用`runc kill`终止容器并等待进程回收。
- **清理** 使用独立Context执行`runc delete --force`，随后删除PID文件和临时状态目录。清理失败时保留已经获取的任务结果。

### 输出管道

AgentFlow在容器创建前分别为stdout和stderr建立匿名管道。创建完成后关闭自身持有的写端，两个Goroutine通过`io.Copy`持续读取容器输出，写入各自的`CappedOutput`。

每路保留前64KiB。超过上限后继续读取并丢弃多余字节，避免容器因管道写满而阻塞。任务结束后，AgentFlow等待输出复制完成再读取缓冲区并编码JSON。

## 项目结构

```text
AgentFlow/
├── main.go                         # CLI入口
├── go.mod
├── go.sum
├── policy.json                     # 示例策略
├── README.md
├── internal/
│   ├── exitcode/                   # CLI退出码
│   ├── policy/                     # 策略解析与默认安全规则
│   ├── oci/                        # Workspace、网络、资源和安全配置
│   └── runner/
│       ├── run.go                  # 任务执行流程
│       ├── container.go            # 容器生命周期
│       ├── reaper_linux.go         # 进程收养与回收
│       ├── reaper_linux_test.go    # Subreaper测试
│       ├── output.go               # 输出缓冲区
│       ├── output_pipe.go          # 管道管理
│       ├── stats.go                # 资源采样
│       ├── exit.go                 # 退出码解析
│       └── status.go               # 状态与失败原因
├── test/
│   ├── run_all.sh                  # 集成测试入口
│   ├── cli_test.py                 # 参数和清理异常
│   ├── runtime_test.py             # 运行时与网络隔离
│   ├── smoke.py                    # 基础任务与退出状态
│   ├── resources_test.sh           # 资源限制
│   ├── security_test.sh            # 基础安全策略
│   ├── seccomp_test.sh             # 系统调用过滤
│   └── paths_test.sh               # 路径保护
└── doc/
    ├── ChangeLog.md                # 版本更新记录
    ├── RoadMap.md                  # 开发路线
    └── design/                     # 技术设计
```

<a id="tests"></a>

## 测试

在项目根目录执行静态检查和Go测试。

```bash
go vet ./...
go test ./...
```

运行完整集成测试。入口脚本会重新编译`agentflow`。

```bash
bash test/run_all.sh
```

也可以单独运行某组测试。Python测试使用项目根目录中的`agentflow`二进制文件，修改Go代码后请先重新编译。

```bash
go build -o agentflow .
python3 test/cli_test.py
python3 test/runtime_test.py
bash test/resources_test.sh
bash test/security_test.sh
bash test/seccomp_test.sh
bash test/paths_test.sh
```

| 测试组 | 主要检查项 |
|---|---|
| CLI | 帮助信息、非法参数、清理失败时保留任务结果 |
| 运行时 | 正常退出、非零退出、启动失败、超时、网络命名空间与HTTP访问 |
| 资源限制 | CPU节流、内存峰值、OOM Kill、PIDs限制及超时采样 |
| 安全策略 | Capabilities、NoNewPrivileges、只读根文件系统、Seccomp及路径权限 |

## 项目文档

- [ChangeLog](doc/ChangeLog.md)记录各版本的功能与实现变化。
- [RoadMap](doc/RoadMap.md)列出后续开发计划和待解决问题。
- [Security Policy](doc/design/SecurityPolicy.md)介绍安全策略及其OCI映射。

## 参考资料

- [OCI Runtime Specification](https://github.com/opencontainers/runtime-spec)
- [runc](https://github.com/opencontainers/runc)
- [Linux Cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html)
- [Linux Namespaces](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- [Linux Subreaper](https://man7.org/linux/man-pages/man2/PR_SET_CHILD_SUBREAPER.2const.html)
- [Linux wait4](https://man7.org/linux/man-pages/man2/wait4.2.html)
- [Linux Seccomp](https://man7.org/linux/man-pages/man2/seccomp.2.html)
- [Go os/exec](https://pkg.go.dev/os/exec)
