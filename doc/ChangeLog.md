# ChangeLog

## v0.6.0 多步骤任务执行

### 任务调度

- 新增`agentflow task run`，从JSON读取任务并校验步骤名称、命令、工作目录和超时时间。
- 每步在独立容器中顺序执行，支持切换模板、工作目录和环境变量，通过共享Workspace传递文件。
- 支持任务与步骤两级超时、Ctrl+C取消和失败即停。通过`timeout_scope`区分超时来源。

### 结果与运行时

- 返回任务ID、任务与步骤耗时、失败步骤、跳过数量以及各步骤的输出和退出码。
- 汇总CPU用时、节流时间、内存峰值和资源限制事件，记录采样覆盖的步骤数。
- 提取`sandbox.Execute`复用单次执行流程。Runner返回结构化结果，CLI负责JSON输出。
- 将取消信号传递到OCI配置生成阶段，限制终止容器后等待进程回收的时间。

### 测试

- 新增跨容器文件共享、失败中止、两级超时和主动取消测试。
- 复用Bundle和模板测试代码，合并安全策略与运行时用例。统一通过`bash test/run_all.sh`运行Go测试和集成测试。

---

## v0.5.0 执行环境与模板管理

### 新增功能

- 新增exec命令，支持直接执行沙箱任务。
- 自动构建OCI Bundle并生成运行时配置。
- 支持自定义工作目录、环境变量和执行超时时间。
- 支持指定Bundle存储目录及保留运行配置。
- 支持自定义Rootfs与共享只读Rootfs。
- 为每个沙箱提供独立的tmpfs临时文件系统。
- 新增模板创建、查询、删除命令。
- 支持BusyBox与Python运行环境模板。
- 支持Python标准库路径自动发现。
- 支持ELF动态库依赖分析、扩展模块扫描与依赖去重。

### 架构调整

- 新增bundle包，统一管理Bundle构建与清理。
- 新增cli包，拆分命令解析与业务逻辑。
- 复用OCI配置生成与安全策略应用逻辑。
- 统一CLI退出码管理。

### 测试

- 新增exec集成测试。
- 验证Bundle生命周期管理。
- 验证工作目录与环境变量配置。
- 验证Rootfs复用与tmpfs隔离。
- 验证Python运行环境及扩展模块依赖。
- 验证模板生命周期管理。

## v0.4.0 - Runtime Lifecycle & Resource Monitoring

### 新增功能

#### 容器生命周期管理

- 拆分runc create、start、kill和delete执行流程。
- 新增Container结构体，统一管理容器运行状态。
- 支持在用户程序启动前获取容器PID及Cgroup路径。
- 通过Subreaper机制收养容器初始进程。
- 使用wait4系统调用获取进程退出状态并完成进程回收。
- 支持独立控制容器启动、等待、终止和清理。

#### 输出管道管理

- 使用os.Pipe创建独立的标准输出和标准错误管道。
- 使用Goroutine和io.Copy异步采集容器输出。
- 独立管理文件描述符和管道生命周期。
- 保留64KiB输出限制及截断标记。

#### 资源监控

- 新增sampling_mode资源采样配置。
- 支持periodic周期采样和final最终采样。
- 默认使用100ms周期采样。
- 支持通过OCI Annotations传递采样模式。
- 新增sample_stage字段，标记最后一次成功采样的阶段。
- 新增resource_error字段，记录资源采集错误。

#### 执行结果

- 新增status字段，统一描述任务执行状态。
- 新增failure_reason字段，识别任务失败原因。
- 新增workload_exit_code字段，区分容器进程退出码与CLI退出码。
- 新增signal字段，记录导致进程终止的信号。
- 支持识别非零退出、信号终止、疑似OOM、超时、主动取消及运行时错误。

### 工程重构

- 将容器管理、进程回收、输出管道和状态解析拆分为独立模块。
- 统一封装runc命令构建逻辑。
- 分离任务执行与资源监控的Context生命周期。
- 统一管理集成测试脚本，解除对历史实验脚本的依赖。

### 自动化测试

- 新增Subreaper进程收养与回收测试。
- 适配拆分后的runc生命周期。
- 增加任务执行状态和失败原因断言。
- 验证容器清理失败时的执行结果保留机制。

### 已知问题

final采样模式存在容器退出与Cgroup回收之间的时序竞争，可能导致资源统计数据缺失。当前默认采用periodic模式，后续在v0.8集中优化。

---

## v0.3.0 - Security Policy

### 新增功能

#### 进程权限管理

- 清空Linux Capabilities的Bounding、Effective、Permitted、Inheritable和Ambient集合。
- 启用NoNewPrivileges。
- 启用只读根文件系统。
- 支持独立挂载的可读写Workspace。

#### 系统调用过滤

- 集成Seccomp Filter机制。
- 支持通过Policy配置禁止的系统调用。
- 支持SCMP_ACT_ERRNO错误返回策略。
- 内置默认系统调用限制。
- 支持默认规则与用户规则合并及去重。

#### 文件系统权限管理

- 支持MaskedPaths文件内容遮蔽。
- 支持MaskedPaths目录内容遮蔽。
- 支持ReadonlyPaths路径只读配置。
- 支持在可读写Workspace中配置局部只读目录。
- 保留OCI模板中已有的路径保护规则。

#### 安全策略管理

- 引入基础安全策略、默认安全策略和用户追加策略。
- 新增DefaultSecurity默认策略生成函数。
- 新增Effective安全策略合并方法。
- 分离策略定义与OCI配置生成逻辑。

### 工程重构

- 将OCI配置生成主流程独立至prepare.go。
- 将Workspace挂载逻辑独立至workspace.go。
- 统一OCI安全配置入口。
- 新增exitcode包，集中管理CLI退出码。
- 独立任务退出码判断逻辑
- 优化CLI帮助信息和非法参数处理。
- 独立容器清理函数
- 增加cleanup_error结构化错误信息。

### 自动化测试

- 新增Capabilities及NoNewPrivileges验证。
- 新增Rootfs只读与Workspace权限验证。
- 新增Seccomp系统调用过滤对照实验。
- 新增MaskedPaths与ReadonlyPaths对照实验。
- 新增默认安全策略与用户策略合并验证。
- 新增CLI参数及清理异常测试。
- 新增统一集成测试入口。

---

## v0.2.0 - Resource Management

### 新增功能

#### 资源管理

- 引入Cgroups v2资源控制机制。
- 支持CPU毫核级配额配置。
- 支持内存使用上限配置。
- 支持进程及线程数量限制。
- 集成Rootless runc与systemd。
- 支持用户级Cgroup控制器委托。

#### 资源监控

- 新增ResourceStats资源统计结构。
- 支持CPU使用时间及节流时间统计。
- 支持内存使用峰值统计。
- 支持OOM Kill事件统计。
- 支持PIDs限制触发次数统计。
- 基于Goroutine、Context、Ticker和Channel实现并发资源采集。

### 工程改进

- 扩展Policy配置结构，增加Resources字段。
- 将PrepareWorkspace重构为统一的Prepare接口。
- 独立OCI资源配置模块
- 使用动态容器ID，避免并发任务的名称冲突。
- 使用systemd Cgroup Manager管理容器资源。
- 在JSON执行结果中增加resources字段。

### 测试

- 新增CPU配额验证实验。
- 新增OCI资源配置验证。
- 新增内存超限与OOM Kill测试。
- 新增进程数量超限测试。
- 新增资源管理集成测试。

---

## v0.1.0 - Basic Sandbox Runtime

### 新增功能

#### 容器执行

- 基于Go实现CLI。
- 集成runc与OCI Bundle。
- 支持Rootless容器运行。
- 创建独立的运行状态目录。
- 实现容器生命周期管理与自动清理。

#### 执行控制

- 基于Context实现执行超时控制。
- 基于signal.NotifyContext实现主动取消。
- 捕获容器程序退出码。
- 区分容器启动失败与程序运行失败。

#### 输出管理

- 分别捕获标准输出和标准错误。
- 基于io.Writer实现输出大小限制。
- 支持输出截断标记。
- 支持JSON结构化执行结果。

#### 文件系统管理

- 支持Workspace Bind Mount。
- 支持只读和读写权限配置。
- 支持将工作目录挂载至容器内部的/work目录。

#### 网络管理

- 支持独立Network Namespace。
- 支持Host网络模式。
- 默认使用独立网络命名空间。

#### 策略管理

- 支持JSON策略文件。
- 支持配置字段检查。
- 支持基于策略生成OCI配置。

### 工程结构

- 将CLI、Policy、OCI和Runner拆分为独立模块。
- 新增基础Smoke Test。
- 新增输出限制、Workspace及网络隔离实验。