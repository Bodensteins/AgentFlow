# RoadMap

## 开发目标

AgentFlow面向AI Agent的任务执行场景，重点解决运行环境隔离、资源预算、短生命周期任务执行、多步骤任务协作和执行结果反馈等问题。

## 版本规划

| 版本 | 开发目标 | 状态 |
|---|---|---|
| v0.1.0 | 基础沙箱运行时 | 已完成 |
| v0.2.0 | 资源限制与资源统计 | 已完成 |
| v0.3.0 | 安全策略与权限控制 | 计划中 |
| v0.4.0 | 生命周期管理与资源监控优化 | 计划中 |
| v0.5.0 | Bundle自动生成与管理 | 计划中 |
| v0.6.0 | Agent多步骤任务执行 | 计划中 |
| v0.7.0 | 服务化与并发调度 | 计划中 |
| v0.8.0 | 性能测试与运行时优化 | 计划中 |
| v0.9.0 | 运行时可观测性优化 | 可选 |
| v1.0.0 | 稳定版本 | 计划中 |

---

## v0.3.0 - Security Policy

### 开发目标

控制容器内部进程的权限、系统调用及文件系统访问行为。

### 开发内容

- [ ] Linux Capabilities管理。
- [ ] Seccomp系统调用过滤。
- [ ] NoNewPrivileges配置。
- [ ] Rootfs只读策略。
- [ ] MaskedPaths敏感路径屏蔽。
- [ ] ReadonlyPaths只读路径配置。
- [ ] 扩展Security Policy。
- [ ] 安全策略集成测试。

### 核心技术

- Linux System Call
- Linux Capabilities
- Seccomp
- User Namespace
- OCI Linux Security Configuration

---

## v0.4.0 - Runtime Lifecycle & Resource Monitoring

### 开发目标

提高短生命周期任务的资源统计准确性，降低高并发场景下的监控开销。

### 待解决问题

- 100ms周期采样可能遗漏短生命周期任务。
- 容器退出与Cgroup回收之间存在时序竞争。
- OOM事件可能发生在最后一次成功采集之后。
- 高频文件读取增加系统调用及内存分配开销。
- 资源统计缺少完整性标识。

### 开发内容

- [ ] 重构容器生命周期管理模块。
- [ ] 拆分runc create、start、delete执行流程。
- [ ] 研究独立的Cgroup生命周期管理。
- [ ] 实现容器退出时的最终资源统计。
- [ ] 引入Cgroup事件监听机制。
- [ ] 使用inotify与epoll实现事件驱动采集。
- [ ] 支持按需实时资源采样。
- [ ] 增加资源统计完整性标记。
- [ ] 完善任务失败原因识别。
- [ ] 对比新旧监控方案的性能及准确性。

### 性能验证

| 指标 | 优化目标 |
|---|---|
| 短任务统计成功率 | 减少资源数据缺失 |
| OOM事件识别率 | 提高内存超限识别准确性 |
| CPU统计误差 | 提高资源统计精度 |
| 系统调用次数 | 降低采集开销 |
| 内存分配次数 | 降低GC压力 |
| P99执行延迟 | 降低监控对任务执行的影响 |

---

## v0.5.0 - Bundle Management

### 开发目标

实现执行环境的自动构建与管理，使调用方能够直接提交执行命令和策略。

### 开发内容

- [ ] 自动创建OCI Bundle。
- [ ] 自动生成OCI config.json。
- [ ] Rootfs模板管理。
- [ ] 执行命令与参数配置。
- [ ] 环境变量管理。
- [ ] 工作目录管理。
- [ ] Bundle生命周期管理。
- [ ] Bundle模板复用。
- [ ] 执行环境自动清理。
- [ ] OCI配置校验。

### 核心技术

- OCI Runtime Specification
- OCI Image Specification
- Rootfs
- OverlayFS
- Copy-on-Write

---

## v0.6.0 - Agent Task & Step

### 开发目标

支持AI Agent多步骤任务执行，实现任务级状态共享与步骤级环境隔离。

### 核心模型

| 模型 | 职责 |
|---|---|
| Task | 管理完整的Agent任务 |
| Step | 管理单个执行步骤 |
| Workspace | 共享任务文件及中间结果 |
| Policy | 控制步骤执行权限 |
| Budget | 管理任务资源预算 |
| Result | 记录结构化执行结果 |

### 开发内容

- [ ] Task生命周期管理。
- [ ] Step独立执行环境。
- [ ] Task级Workspace持久化。
- [ ] Step级动态权限配置。
- [ ] Task级资源预算管理。
- [ ] Step执行结果记录。
- [ ] 任务取消与失败处理。
- [ ] 任务执行历史。
- [ ] 结构化失败原因反馈。

### 设计方向

采用任务级持久化Workspace与步骤级短生命周期容器相结合的执行模型。

同一Task中的不同Step共享必要的文件和中间结果，每个Step独立配置网络权限、文件权限和资源预算，并在执行结束后释放容器。

---

## v0.7.0 - Service & Scheduling

### 开发目标

提供可供外部AI Agent调用的服务接口，支持并发任务执行与调度。

### 开发内容

- [ ] HTTP API。
- [ ] Go SDK。
- [ ] 任务提交与状态查询。
- [ ] 异步任务执行。
- [ ] 并发任务管理。
- [ ] Worker Pool。
- [ ] 任务队列。
- [ ] 全局资源预算管理。
- [ ] 执行结果持久化。
- [ ] 服务优雅关闭。

### 核心技术

- Go Concurrency
- HTTP / RPC
- Context Propagation
- Worker Pool
- Scheduling
- Database
- Backpressure

---

## v0.8.0 - Performance Optimization

### 开发目标

通过基准测试定位性能瓶颈，优化容器启动、任务执行及资源管理流程。

### 开发内容

- [ ] 容器冷启动延迟测试。
- [ ] 短生命周期任务吞吐量测试。
- [ ] 并发任务压力测试。
- [ ] 资源统计额外开销测试。
- [ ] CPU Profiling。
- [ ] Memory Profiling。
- [ ] Goroutine泄漏检查。
- [ ] Cgroup及临时目录残留检查。
- [ ] Rootfs复用方案评估。
- [ ] 性能优化前后对比实验。

### 核心指标

- P50 / P95 / P99 Latency
- Throughput
- CPU Usage
- Memory Usage
- Allocation Count
- Sandbox Startup Time
- Sandbox Cleanup Time

---

## v0.9.0 - Advanced Observability

### 开发目标

研究基于eBPF的内核级运行行为观测方案。

### 开发内容

- [ ] eBPF与Go集成。
- [ ] 进程创建及退出事件采集。
- [ ] 系统调用行为统计。
- [ ] 网络连接行为统计。
- [ ] 文件访问行为统计。
- [ ] 基于Cgroup的事件归属分析。
- [ ] 内核版本与权限兼容性评估。
- [ ] 运行时性能开销评估。

---

## v1.0.0 - Stable Runtime

### 开发目标

形成具备完整任务执行、策略管理、资源调度和结果反馈能力的AI Agent沙箱运行时。

### 开发内容

- [ ] 稳定的CLI与API。
- [ ] 完整的策略配置体系。
- [ ] 完整的任务生命周期管理。
- [ ] 自动化集成测试。
- [ ] AI Agent集成示例。
- [ ] 性能基准报告。
- [ ] 安全设计与威胁模型。
- [ ] 系统架构设计文档。
- [ ] 项目总结报告。