# AgentFlow

AgentFlow是用Go编写的AI Agent沙箱运行时，基于rootless runc运行Shell命令和Python脚本。`exec`执行单条命令，`task run`按顺序执行多个步骤。每个步骤使用独立容器，通过共享工作目录传递文件。

**v0.6.0** · Linux / WSL2 · [更新记录](doc/ChangeLog.md) · [开发路线](doc/RoadMap.md) · [安全策略](doc/design/SecurityPolicy.md)

## 快速开始

需要Go（版本见[go.mod](go.mod)）、systemd用户会话和Cgroup v2。使用资源限制时，用户会话需获得`cpu`、`memory`、`pids`控制器的委托。

在Ubuntu（含WSL2）中安装依赖后，从项目根目录构建并执行第一条命令。

```bash
sudo apt install -y runc busybox-static dbus-user-session python3
go build -o agentflow .
./agentflow exec --workspace "$PWD" -- echo "Hello AgentFlow"
```

`--`之后是容器内执行的命令。默认使用临时BusyBox环境，将工作目录只读挂载到`/work`，隔离网络，超时时间为2秒。

成功时返回的JSON包含以下字段。

```json
{
  "status": "success",
  "cli_exit_code": 0,
  "workload_exit_code": 0,
  "stdout": "Hello AgentFlow\n",
  "stderr": ""
}
```

## 运行环境

### 使用Python模板

首次使用时创建模板，后续任务可直接通过`--template python`复用。

```bash
./agentflow template create python
./agentflow template list

./agentflow exec --workspace "$PWD" --template python --timeout 5s \
    -- python3 -c 'import sqlite3; print(sqlite3.sqlite_version)'
```

创建Python模板时，AgentFlow复制宿主机的`/usr/bin/python3`和标准库，用`ldd`收集解释器及`lib-dynload/*.so`的共享库依赖。模板保存在`~/agentflow-templates/<名称>/rootfs`。

| 命令 | 用途 |
|---|---|
| `agentflow template create <busybox\|python>` | 创建模板 |
| `agentflow template list` | 查看名称、磁盘占用和Rootfs路径 |
| `agentflow template remove <名称>` | 删除指定模板的Rootfs |

### 配置单次执行

```bash
./agentflow exec --workspace "$PWD" --cwd /work/internal \
    --env MODE=development -- /bin/sh -c 'pwd && echo "$MODE"'
```

| `exec`选项 | 说明 |
|---|---|
| `--workspace` | 必填，挂载到容器内`/work`的宿主机目录 |
| `--template` / `--rootfs` | 使用已有模板或自定义根文件系统目录。两项互斥，均可省略 |
| `--cwd` / `--env` | 容器内工作目录，默认`/work`。可多次传入`--env KEY=VALUE` |
| `--policy` / `--timeout` | 指定策略文件和执行时限，时限支持`500ms`、`5s`等格式 |
| `--bundle-root` / `--keep-bundle` | 前者指定临时Bundle的父目录，后者保留Bundle并将路径打印到stderr |

每次执行生成独立的OCI配置，根文件系统只读，`/tmp`使用独立的64MiB tmpfs。任务结束后默认清理临时Bundle，保留共享模板和宿主机工作目录。

## 多步骤任务

下面的任务先用BusyBox写入数字，再用上面创建的Python模板读取并计算。两个步骤共用可写的`/work`，各自的`/tmp`互相隔离。

```bash
demo=$(mktemp -d)
mkdir "$demo/work"
echo '{"workspace_mode":"rw","network":"isolated"}' > "$demo/policy.json"
cat > "$demo/task.json" <<'JSON'
{
  "name": "double",
  "timeout": "15s",
  "steps": [
    {"name": "prepare", "args": ["sh", "-c", "echo 100 > input.txt"]},
    {"name": "compute", "template": "python", "timeout": "5s",
     "args": ["python3", "-c", "print(2 * int(open('input.txt').read()))"]}
  ]
}
JSON

./agentflow task run --file "$demo/task.json" \
    --workspace "$demo/work" --policy "$demo/policy.json"
```

成功时，`steps[1].result.stdout`为`"200\n"`。任务和步骤都需要`name`，同一任务内的步骤名必须唯一。每步用`args`指定命令，可选`template`、`cwd`和`env`。省略模板时使用临时BusyBox环境。

- 任务默认超时30秒，单步默认超时2秒。任一时限耗尽都会停止任务，`timeout_scope`标明`task`或`step`。
- 所有步骤共用一份策略，CPU、内存和任务数量上限分别应用于每个容器。省略`--policy`时工作目录只读，网络隔离。
- 步骤失败、超时或取消后，后续步骤标记为`skipped`。已经写入工作目录的文件会保留。

## 执行策略

通过`--policy`显式加载[示例策略](policy.json)。该文件允许写入工作目录，修改会保留在宿主机上。

```bash
./agentflow exec --workspace "$PWD" --policy policy.json --timeout 5s -- ls /work
```

| 策略字段 | 作用 |
|---|---|
| `workspace_mode` | `ro`只读，`rw`读写 |
| `network` | `isolated`使用独立网络命名空间，`host`共享宿主机网络 |
| `resources.cpu_millis` | CPU配额，200表示每100ms可使用20ms的CPU时间 |
| `resources.memory_mb` / `resources.pids_limit` | 内存上限（MiB）和任务数量上限（含线程） |
| `resources.sampling_mode` | 默认`periodic`每100ms采样并在结束时补采，`final`仅在结束时采样 |
| `security.deny_syscalls` | 在默认Seccomp规则上追加禁止的系统调用 |
| `security.masked_paths` / `security.readonly_paths` | 遮蔽指定路径或限制写入，使用容器内绝对路径 |

AgentFlow清空进程Capabilities并启用NoNewPrivileges。示例策略还会遮蔽`/work/.env`和`/work/.git`，将`/work/config`设为只读。

## 执行结果

执行结果以JSON写入stdout。参数解析或初始化失败时，错误信息可能只写入stderr。

### 单次执行（`exec`和`run`）

| 字段 | 说明 |
|---|---|
| `status` | `success`、`failed`、`timed_out`、`cancelled`或`runtime_error` |
| `cli_exit_code` / `workload_exit_code` | AgentFlow和容器初始进程各自的退出码 |
| `failure_reason` / `signal` | 失败原因和终止信号 |
| `stdout` / `stderr` | 每路保留前64KiB，截断时对应的`*_truncated`为`true` |
| `resources` | CPU用时与节流时间（微秒）、内存峰值（字节）、OOM Kill次数、PIDs限制触发次数和采样阶段 |
| `resource_error` / `cleanup_error` | 资源采集或运行时清理错误 |

任务自行退出时，CLI透传任务退出码。参数错误返回`2`，超时返回`124`，运行时错误返回`125`，Ctrl+C取消返回`130`。例如，超时后进程被SIGKILL终止时，CLI返回`124`，任务退出码为`137`。

若systemd提前回收Cgroup，`final`可能返回`"resources": null`。`periodic`保留最近一次成功采样的结果。

### 多步骤执行（`task run`）

- `task_id`标识本次执行，`duration_ms`记录总耗时。`steps`按配置顺序列出步骤状态、耗时和执行结果。
- `total_steps`、`completed_steps`和`skipped_steps`分别统计总数、成功数和跳过数。`failed_step`标明导致任务中止的步骤。
- `resources.sampled_steps`统计有资源数据的步骤数。CPU用时、节流时间和限制事件按步骤求和，内存取各步骤峰值的最大值。失败步骤也参与统计。

任务成功返回`0`，步骤失败返回`1`，超时返回`124`，取消返回`130`。例如，某一步执行`exit 9`，任务返回`1`，该步骤的`result.workload_exit_code`保留`9`。

## 使用已有OCI Bundle

`prepare`将工作目录和策略写入OCI配置并输出到stdout。`run`直接执行已有Bundle中的配置。

```bash
./agentflow prepare base.json "$PWD" --policy policy.json > bundle/config.next.json &&
    mv bundle/config.next.json bundle/config.json &&
    ./agentflow run --bundle ./bundle --timeout 5s
```

以上命令假设已有基础配置`base.json`和对应的`bundle/rootfs`。仅指定工作目录权限时，可以用`ro`或`rw`替代`--policy policy.json`。

## 测试

```bash
go vet ./...
bash test/run_all.sh
```
