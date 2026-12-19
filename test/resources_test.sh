#!/usr/bin/env bash
set -euo pipefail

# ========================================
# 1. 编译 AgentFlow
# ========================================

go build -o agentflow .

mkdir -p tmp

lab=$(mktemp -d "$PWD/tmp/resources-test.XXXXXX")

bundle="$lab/bundle"
workspace="$lab/workspace"
runs="$lab/runs"
policy="$lab/policy.json"

mkdir -p "$bundle/rootfs/bin"
mkdir -p "$workspace"
mkdir -p "$runs"

echo "实验目录: $lab"

# ========================================
# 2. 创建 OCI Bundle
# ========================================

cp /bin/busybox "$bundle/rootfs/bin/"

runc spec --rootless --bundle "$bundle"

# ========================================
# 3. 创建独立测试策略
# ========================================

cat > "$policy" <<'JSON'
{
    "workspace_mode": "ro",
    "network": "isolated",
    "resources": {
        "cpu_millis": 200,
        "memory_mb": 128,
        "pids_limit": 32
    }
}
JSON

# ========================================
# 4. 使用 AgentFlow 生成 OCI 配置
# ========================================

./agentflow prepare \
    "$bundle/config.json" \
    "$workspace" \
    --policy "$policy" \
    > "$lab/base.json"

# ========================================
# 5. 执行测试
# ========================================

python3 - "$PWD/agentflow" "$bundle" "$runs" "$lab" <<'PY'
import json
import os
import subprocess
import sys
from pathlib import Path

binary = Path(sys.argv[1])
bundle = Path(sys.argv[2])
runs = Path(sys.argv[3])
lab = Path(sys.argv[4])

passed = 0
failed = 0


# ========================================
# 生成每个测试用例的 OCI 配置
# ========================================

def configure(args, disable_swap=False):
    config = json.loads((lab / "base.json").read_text())

    config["process"]["terminal"] = False
    config["process"]["capabilities"] = {}
    config["process"]["args"] = args

    if disable_swap:
        memory = config["linux"]["resources"]["memory"]
        memory["swap"] = memory["limit"]

    (bundle / "config.json").write_text(
        json.dumps(config, indent=2)
    )


# ========================================
# 运行 AgentFlow
# ========================================

def run_case(name, args, timeout="10s", disable_swap=False):
    print("\n" + "=" * 60, flush=True)
    print("测试用例:", name, flush=True)
    print("=" * 60, flush=True)

    configure(args, disable_swap)

    proc = subprocess.run(
        [
            str(binary),
            "run",
            "--bundle", str(bundle),
            "--timeout", timeout,
        ],
        capture_output=True,
        text=True,
        timeout=30,
        env={
            **os.environ,
            "TMPDIR": str(runs),
        },
    )

    if proc.stderr:
        print("AgentFlow stderr:", proc.stderr)

    if not proc.stdout.strip():
        raise RuntimeError("AgentFlow 未返回 JSON")

    result = json.loads(proc.stdout)

    print(json.dumps(result, indent=4, ensure_ascii=False))

    (lab / f"{name}.json").write_text(
        json.dumps(result, indent=4, ensure_ascii=False)
    )

    assert proc.returncode == result["cli_exit_code"], \
        "进程退出码与 JSON 不一致"

    assert result["workload_started"], \
        "容器未成功启动"

    assert not result["cancelled"], \
        "任务意外取消"

    assert not list(runs.iterdir()), \
        "容器运行状态目录存在残留文件"

    return result


# ========================================
# 测试 1：正常执行
# ========================================

def test_normal():
    result = run_case(
        "normal",
        [
            "/bin/busybox",
            "sh",
            "-c",
            "echo hello AgentFlow; /bin/busybox sleep 1",
        ],
    )

    assert result["cli_exit_code"] == 0
    assert result["stdout"] == "hello AgentFlow\n"
    assert not result["timed_out"]

    stats = result["resources"]

    assert stats is not None, "未采集到资源数据"
    assert stats["memory_peak_bytes"] > 0
    assert stats["oom_kills"] == 0
    assert stats["pids_limit_hits"] == 0


# ========================================
# 测试 2：CPU 限制
# ========================================

def test_cpu():
    result = run_case(
        "cpu_limit",
        [
            "/bin/busybox",
            "sh",
            "-c",
            '''
            while :; do :; done &
            worker=$!

            /bin/busybox sleep 5

            kill -9 "$worker"
            exit 0
            ''',
        ],
    )

    assert result["cli_exit_code"] == 0
    assert not result["timed_out"]

    stats = result["resources"]

    assert stats is not None, "未采集到资源数据"

    cpu_usage = stats["cpu_usage_usec"]
    throttled = stats["cpu_throttled_usec"]

    print(f"CPU 使用时间: {cpu_usage / 1000000:.3f}s")
    print(f"CPU 节流时间: {throttled / 1000000:.3f}s")

    assert throttled > 0, "没有发生 CPU 节流"

    assert 500000 < cpu_usage < 1500000, \
        "CPU 使用时间明显偏离 20% 配额预期"


# ========================================
# 测试 3：内存超限
# ========================================

def test_memory():
    result = run_case(
        "memory_limit",
        [
            "/bin/busybox",
            "sh",
            "-c",
            '''
            echo "allocating memory"

            /bin/busybox dd if=/dev/zero of=/dev/null bs=192M count=1

            code=$?

            echo "memory worker exit code: $code"

            /bin/busybox sleep 1

            exit "$code"
            ''',
        ],
        disable_swap=True,
    )

    assert not result["timed_out"]

    stats = result["resources"]

    assert stats is not None, "未采集到资源数据"

    peak = stats["memory_peak_bytes"]
    oom = stats["oom_kills"]

    print(f"内存峰值: {peak / 1024 / 1024:.2f} MiB")
    print(f"OOM Kill 次数: {oom}")

    assert result["cli_exit_code"] != 0, \
        "内存超限程序意外正常退出"

    assert oom > 0, "未检测到 OOM Kill"


# ========================================
# 测试 4：进程数量超限
# ========================================

def test_pids():
    result = run_case(
        "pids_limit",
        [
            "/bin/busybox",
            "sh",
            "-c",
            '''
            echo "creating processes"

            /bin/busybox sleep 4 &
            guard=$!

            (
                i=0

                while [ "$i" -lt 40 ]; do
                    /bin/busybox sleep 2 &
                    i=$((i + 1))
                done

                wait
            )

            wait "$guard"

            exit 0
            ''',
        ],
    )

    assert not result["timed_out"]

    stats = result["resources"]

    assert stats is not None, "未采集到资源数据"

    hits = stats["pids_limit_hits"]

    print(f"PIDs 限制触发次数: {hits}")

    assert hits > 0, "未触发进程数量限制"


# ========================================
# 测试 5：超时控制
# ========================================

def test_timeout():
    result = run_case(
        "timeout",
        [
            "/bin/busybox",
            "sleep",
            "10",
        ],
        timeout="2s",
    )

    assert result["cli_exit_code"] == 124
    assert result["timed_out"]
    assert not result["cancelled"]

    stats = result["resources"]

    assert stats is not None, "超时任务未采集到资源数据"


# ========================================
# 统一运行测试
# ========================================

tests = [
    ("正常执行", test_normal),
    ("CPU 限制", test_cpu),
    ("内存限制", test_memory),
    ("进程数量限制", test_pids),
    ("超时控制", test_timeout),
]

for name, test in tests:
    try:
        test()
        print(f"[PASS] {name}", flush=True)
        passed += 1

    except Exception as err:
        print(f"[FAIL] {name}: {err!r}", flush=True)
        failed += 1


# ========================================
# 测试结果汇总
# ========================================

print("\n" + "=" * 60)
print("AgentFlow v0.2 资源限制集成测试")
print("=" * 60)

print(f"测试总数: {len(tests)}")
print(f"通过数量: {passed}")
print(f"失败数量: {failed}")
print(f"测试结果目录: {lab}")

sys.exit(1 if failed else 0)

PY