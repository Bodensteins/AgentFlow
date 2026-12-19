# AgentFlow安全策略设计

适用版本：v0.3.0

## 1. 设计背景

AI Agent执行代码生成、项目构建及文件处理任务时，不同任务对系统权限、文件访问和网络环境具有不同需求。

例如，代码审查任务通常只需要读取源代码，代码生成任务需要修改Workspace中的部分文件，构建任务还可能需要创建目录和生成可执行文件。

AgentFlow通过统一的安全策略管理机制，将这些需求转换为OCI运行配置。

## 2. 设计目标

- 提供统一的声明式安全策略。
- 为所有经过Prepare生成的配置应用基础安全规则。
- 支持用户根据任务需求追加限制。
- 避免不同任务之间共享可变策略数据。
- 保留OCI模板已有的路径保护规则。
- 分离策略定义与运行时配置生成。

## 3. 分层策略模型

```text
┌─────────────────────────────────────┐
│             User Policy             │
│         用户自定义追加规则            │
├─────────────────────────────────────┤
│           Default Policy            │
│       系统调用及敏感路径限制          │
├─────────────────────────────────────┤
│           Baseline Policy           │
│  Capabilities / NoNewPrivileges     │
│          Readonly Rootfs            │
└─────────────────────────────────────┘
```

### 3.1 Baseline Policy

基础安全策略由AgentFlow统一生成。

| 配置 | 行为 |
|---|---|
| Capabilities | 清空全部权限集合 |
| NoNewPrivileges | true |
| Rootfs Readonly | true |

### 3.2 Default Policy

默认安全策略由DefaultSecurity函数生成。

默认禁止的系统调用：

| 系统调用 | 功能 |
|---|---|
| mount | 挂载文件系统 |
| umount2 | 卸载文件系统 |
| pivot_root | 切换根文件系统 |
| ptrace | 进程跟踪与控制 |
| bpf | BPF相关操作 |

默认路径配置：

| 路径 | 策略 |
|---|---|
| /proc/kcore | Masked |
| /proc/keys | Masked |
| /sys/firmware | Masked |
| /proc/sys | Readonly |
| /proc/sysrq-trigger | Readonly |

### 3.3 User Policy

用户通过policy.json追加任务相关的安全规则。

```json
{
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

## 4. 策略合并

默认规则与用户规则采用集合并集语义。

```text
EffectivePolicy = DefaultPolicy ∪ UserPolicy
```

例如：

```text
DefaultPolicy
├── mount
├── umount2
├── pivot_root
├── ptrace
└── bpf

UserPolicy
├── mount
├── mkdir
└── mkdirat

EffectivePolicy
├── mount
├── umount2
├── pivot_root
├── ptrace
├── bpf
├── mkdir
└── mkdirat
```

合并规则具有以下特点：

- 用户未配置安全规则时保留默认限制。
- 用户可以追加新的限制。
- 自动去除重复规则。
- 用户追加配置不会直接修改默认配置。

对于OCI模板已经存在的MaskedPaths和ReadonlyPaths，
在原始配置基础上追加新规则。

对于已经包含独立Seccomp配置的OCI模板，
当前采用显式冲突报错，避免直接覆盖已有过滤规则。

## 5. 模块设计

```text
internal/policy/
├── policy.go
└── security.go

internal/oci/
├── prepare.go
├── security.go
├── seccomp.go
└── paths.go
```

### Policy模块

负责安全策略的数据结构定义、默认策略生成及规则合并。

### OCI模块

负责将最终安全策略转换为OCI配置。

```text
policy.Read()
      ↓
oci.Prepare()
      ↓
applySecurity()
      ├── applyBaselineSecurity()
      ├── Security.Effective()
      ├── applySeccomp()
      └── applyPaths()
```

## 6. 技术选型

### 6.1 Capabilities

通过清空容器进程的权限集合，减少任务执行期间拥有的Linux特权。

### 6.2 NoNewPrivileges

限制进程通过execve执行新程序时获得额外权限。
该属性可以由子进程继承。

### 6.3 Seccomp

使用OCI Seccomp配置描述系统调用过滤规则，
由runc和libseccomp完成过滤器加载。

当前采用默认允许、指定系统调用拒绝的策略，
拒绝的系统调用返回EPERM。

### 6.4 文件系统访问控制

采用只读Rootfs与独立Workspace挂载相结合的方式，
通过MaskedPaths和ReadonlyPaths控制指定路径。

| 保护对象 | 实现方式 |
|---|---|
| 根文件系统 | 只读挂载 |
| Workspace | Bind Mount |
| 敏感文件 | /dev/null绑定挂载 |
| 敏感目录 | 只读tmpfs覆盖 |
| 只读目录 | 独立只读挂载 |

## 7. 设计决策

### 默认策略与用户策略分离

默认规则由运行时维护，业务相关限制由用户策略提供。
避免每个任务重复声明相同的基础限制。

### 采用追加式策略合并

防止用户遗漏配置导致默认限制丢失，
同时保证不同任务能够增加独立的安全规则。

### 策略与OCI配置分离

Policy模块负责定义执行规则，OCI模块负责完成底层配置转换，
便于后续扩展其他运行时实现。

### 独立构造策略对象

每次生成新的默认策略对象，并在合并切片时使用slices.Clone，
避免底层数组共享导致不同任务之间的策略污染。
