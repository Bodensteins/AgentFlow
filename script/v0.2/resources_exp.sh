#!/usr/bin/env bash
set -euo pipefail

# 1. 编译 AgentFlow
go build -o agentflow .

# 2. 创建实验目录
mkdir -p tmp

lab=$(mktemp -d "$PWD/tmp/cpu-demo.XXXXXX")

bundle="$lab/bundle"
workspace="$lab/workspace"
runs="$lab/runs"

mkdir -p "$bundle/rootfs/bin"
mkdir -p "$workspace"
mkdir -p "$runs"

# 3. 创建 OCI Bundle
cp /bin/busybox "$bundle/rootfs/bin/"

runc spec --rootless --bundle "$bundle"

# 4. 使用 AgentFlow 生成 OCI 配置
./agentflow prepare \
    "$bundle/config.json" \
    "$workspace" \
    --policy policy.json \
    > "$bundle/config.next.json"

# 5. 设置容器内部执行的程序
python3 - "$bundle/config.next.json" <<'PY'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
config = json.loads(path.read_text())

config["process"]["terminal"] = False
config["process"]["capabilities"] = {}

config["process"]["args"] = [
    "/bin/busybox",
    "sh",
    "-c",
    'while :; do :; done & worker=$!; /bin/busybox sleep 5; kill -9 "$worker"'
]

print("OCI Resources:")
print(json.dumps(config["linux"]["resources"], indent=2))

path.write_text(json.dumps(config, indent=2))
PY

mv "$bundle/config.next.json" "$bundle/config.json"

# 6. 使用 AgentFlow 启动容器
TMPDIR="$runs" ./agentflow run \
    --bundle "$bundle" \
    --timeout 10s \
    > "$lab/result.json" &

agentflow_pid=$!

echo "AgentFlow PID: $agentflow_pid"

# 7. 等待容器 PID 文件生成
for i in {1..50}; do
    pid_file=$(find "$runs" -name "init.pid" -type f -size +0c -print -quit)

    if [[ -n "$pid_file" ]]; then
        break
    fi

    sleep 0.1
done

if [[ -z "$pid_file" ]]; then
    echo "未找到容器 PID 文件"
    wait "$agentflow_pid" || true
    cat "$lab/result.json"
    exit 1
fi

# 8. 获取容器实际所属的 Cgroup
pid=$(cat "$pid_file")

echo "容器进程 PID: $pid"

cg_path=$(cut -d: -f3 "/proc/$pid/cgroup")
cg="/sys/fs/cgroup$cg_path"

echo "容器 Cgroup: $cg"

# 9. 查看配额
echo "========== 资源限制 =========="

cpu_max=$(cat "$cg/cpu.max")
memory_max=$(cat "$cg/memory.max")
pids_max=$(cat "$cg/pids.max")

echo "CPU 配额: $cpu_max"
echo "内存上限: $memory_max Bytes"
echo "进程数量上限: $pids_max"

# 10. 查看统计信息
sleep 3

echo "CPU 统计信息:"
cat "$cg/cpu.stat"

throttled=$(awk '$1 == "nr_throttled" {print $2}' "$cg/cpu.stat")

echo "========== 资源使用情况 =========="

echo "当前内存占用:"
cat "$cg/memory.current"

echo "内存峰值:"
cat "$cg/memory.peak"

echo "内存事件:"
cat "$cg/memory.events"

echo "当前任务数量:"
cat "$cg/pids.current"

echo "进程限制事件:"
cat "$cg/pids.events"

# 11. 等待 AgentFlow 执行结束
exit_code=0
wait "$agentflow_pid" || exit_code=$?

echo "AgentFlow 执行结果:"
cat "$lab/result.json"

echo "AgentFlow 退出码: $exit_code"

# 12. 验证资源限制
if [[ "$cpu_max" == "20000 100000" &&
      "$memory_max" == "134217728" &&
      "$pids_max" == "32" &&
      "$throttled" -gt 0 &&
      "$exit_code" -eq 0 ]]; then

    echo "资源限制配置验证通过"
else
    echo "资源限制配置验证失败"
    exit 1
fi

# 13. 检查运行状态目录是否清理
echo "运行状态目录:"
ls -A "$runs"