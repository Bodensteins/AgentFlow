# RoadMap

## 开发目标

AgentFlow面向AI Agent的任务执行场景，重点解决运行环境隔离、资源预算、短生命周期任务执行、多步骤任务协作和执行结果反馈等问题。

## 版本规划

| 版本 | 开发目标 | 状态 |
|---|---|---|
| v0.1.0 | 基础沙箱运行时 | 已完成 |
| v0.2.0 | 资源限制与资源统计 | 已完成 |
| v0.3.0 | 安全策略与权限控制 | 已完成 |
| v0.4.0 | 生命周期管理与资源监控优化 | 已完成 |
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

- [x] Linux Capabilities管理。
- [x] Seccomp系统调用过滤。
- [x] NoNewPrivileges配置。
- [x] Rootfs只读策略。
- [x] MaskedPaths敏感路径屏蔽。
- [x] ReadonlyPaths只读路径配置。
- [x] 扩展Security Policy。
- [x] 安全策略集成测试。

### 核心技术

- Linux System Call
- Linux Capabilities
- Seccomp
- User Namespace
- OCI Linux Security Configuration

---

## v0.4.0 - Runtime Lifecycle & Resource Monitoring

### 开发目标

实现容器生命周期的独立管理，优化资源采集流程和任务执行结果反馈。

### 开发内容

- [x] 重构容器生命周期管理模块。
- [x] 拆分runc create、start、kill和delete执行流程。
- [x] 实现Subreaper进程收养机制。
- [x] 实现wait4进程等待与回收。
- [x] 实现独立的标准输出和标准错误管道。
- [x] 提前获取容器PID及Cgroup路径。
- [x] 支持周期采样和最终采样。
- [x] 增加资源采样阶段标记。
- [x] 分离CLI退出码与容器进程退出码。
- [x] 完善任务执行状态与失败原因识别。
- [x] 适配生命周期集成测试。

### 核心技术

- Linux Process Management
- Subreaper
- wait4
- Linux Signal
- File Descriptor
- Pipe与FIFO
- Go Context
- Goroutine与Channel
- Cgroup v2

### 后续优化

资源采集准确性、独立Cgroup生命周期管理和事件驱动监控将在v0.8阶段进一步研究。

---

## v0.5.0 - Bundle Management

### 开发目标

实现执行环境的自动构建与管理，使调用方能够直接提交执行命令和策略。

### 开发内容

## v0.5 执行环境与模板管理（已完成）

- [x] exec执行入口
- [x] 自动构建OCI Bundle
- [x] 自动生成OCI配置
- [x] 工作目录与环境变量管理
- [x] Bundle生命周期管理
- [x] 独立tmpfs
- [x] 共享只读Rootfs
- [x] BusyBox运行环境
- [x] Python运行环境
- [x] 动态库依赖自动发现
- [x] 模板创建、查询与删除
- [x] CLI模块重构
- [x] 集成测试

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

### 任务模型

- [ ] Task与Step数据模型
- [ ] 任务唯一标识
- [ ] JSON任务定义
- [ ] 多步骤顺序执行
- [ ] 步骤间工作目录共享

### 生命周期管理

- [ ] 任务状态机
- [ ] 步骤执行状态管理
- [ ] 任务级超时控制
- [ ] 失败处理与提前终止
- [ ] 任务取消与资源清理

### 执行结果

- [ ] 步骤级执行结果
- [ ] 任务级执行结果聚合
- [ ] 任务资源消耗统计
- [ ] 结构化JSON输出

### CLI

- [ ] agentflow task run
- [ ] 任务配置解析
- [ ] 集成测试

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
- [ ] 优化最终资源采样与Cgroup回收之间的时序竞争。
- [ ] 研究独立的Cgroup生命周期管理。
- [ ] 评估基于inotify和epoll的事件驱动资源监控。
- [ ] 对比周期采样和最终采样的性能与准确性。
- [ ] 研究wait4资源统计与Cgroup资源统计的结合方式。

### 待解决问题

#### 最终采样模式下的Cgroup回收竞争

**发现版本** v0.4.0

**问题状态** 待解决

**问题描述**

使用final采样模式时，容器进程退出后读取Cgroup统计文件可能失败。

实际出现的错误：

`memory.peak: no such device`

任务能够正常执行并返回正确退出码，但resources字段为null。

**原因分析**

当前使用systemd管理容器Cgroup。容器进程退出后，systemd可能在AgentFlow完成资源采集之前回收对应的Scope及Cgroup。

提前获取Cgroup路径解决了进程退出后无法查询PID信息的问题，仍然需要进一步管理Cgroup本身的生命周期。

**当前处理方式**

默认使用periodic周期采样模式，在最终采样失败时保留最近一次成功采集的资源数据。

**优化目标**

- 提高短生命周期任务资源统计成功率。
- 减少任务退出阶段的资源事件遗漏。
- 降低周期采样产生的系统调用和内存分配开销。
- 确保资源采集完成后正确释放Cgroup。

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