# ChangeLog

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
- 独立OCI资源配置模块。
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