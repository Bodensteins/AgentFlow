#!/usr/bin/env bash
set -euo pipefail

# ========================================
# 1. 编译 AgentFlow
# ========================================

go build -o agentflow .

mkdir -p tmp

lab=$(mktemp -d "$PWD/tmp/seccomp-test.XXXXXX")

bundle="$lab/bundle"
runs="$lab/runs"

mkdir -p "$bundle/rootfs/bin"
mkdir -p "$runs"

echo "实验目录: $lab"

# ========================================
# 2. 创建 OCI Bundle
# ========================================

cp /bin/busybox "$bundle/rootfs/bin/"

runc spec --rootless --bundle "$bundle"

# ========================================
# 3. 集成测试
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

config_path = bundle / "config.json"
base_path = lab / "base.json"

# 保存原始 OCI 配置
config = json.loads(config_path.read_text())

config["process"]["terminal"] = False

base_path.write_text(json.dumps(config, indent=2))


# ========================================
# 容器内部执行命令
# ========================================

command = r'''
set -e

echo "=== Kernel Security Status ==="

/bin/busybox grep -E '^(NoNewPrivs|Seccomp)' /proc/1/status

echo "=== Read File ==="

/bin/busybox cat /work/input.txt

echo "=== Create File ==="

echo "file created" > /work/output.txt

echo "=== Create Directory ==="

exec /bin/busybox mkdir /work/testdir
'''


# ========================================
# 执行测试用例
# ========================================

def run_case(name, denied):

    print("\n" + "=" * 60)
    print("测试用例:", name)
    print("禁止系统调用:", denied)
    print("=" * 60)

    workspace = lab / name
    workspace.mkdir()

    (workspace / "input.txt").write_text("Hello AgentFlow\n")

    policy = {
        "workspace_mode": "rw",
        "network": "isolated",
        "resources": {
            "cpu_millis": 500,
            "memory_mb": 128,
            "pids_limit": 32
        },
        "security": {
            "deny_syscalls": denied
        }
    }

    policy_path = workspace / "policy.json"

    policy_path.write_text(json.dumps(policy, indent=2))

    # 生成 OCI 配置
    proc = subprocess.run(
        [
            str(binary),
            "prepare",
            str(base_path),
            str(workspace),
            "--policy",
            str(policy_path)
        ],
        capture_output=True,
        text=True
    )

    if proc.returncode != 0:
        raise RuntimeError(proc.stderr)

    config = json.loads(proc.stdout)

    seccomp = config["linux"].get("seccomp")

    print("\nOCI Seccomp配置:")
    print(json.dumps(seccomp, indent=4))

    default_denied = {
        "mount",
        "umount2",
        "pivot_root",
        "ptrace",
        "bpf"
    }

    assert seccomp["defaultAction"] == "SCMP_ACT_ALLOW"

    rule = seccomp["syscalls"][0]

    expected = default_denied | set(denied)

    assert set(rule["names"]) == expected
    assert len(rule["names"]) == len(expected)
    assert rule["action"] == "SCMP_ACT_ERRNO"
    assert rule["errnoRet"] == 1

    print("[PASS] 默认安全策略")
    print("[PASS] 用户策略合并")

    config["process"]["args"] = [
        "/bin/busybox",
        "sh",
        "-c",
        command
    ]

    config_path.write_text(json.dumps(config, indent=2))

    # 执行容器
    proc = subprocess.run(
        [
            str(binary),
            "run",
            "--bundle", str(bundle),
            "--timeout", "5s"
        ],
        capture_output=True,
        text=True,
        timeout=20,
        env={
            **os.environ,
            "TMPDIR": str(runs)
        }
    )

    if proc.stderr:
        print("AgentFlow stderr:", proc.stderr)

    result = json.loads(proc.stdout)

    print("\n容器标准输出:")
    print(result["stdout"])

    print("容器标准错误:")
    print(result["stderr"])

    print("退出码:", result["cli_exit_code"])

    (lab / f"{name}.json").write_text(
        json.dumps(result, indent=4, ensure_ascii=False)
    )

    # 基础验证
    assert result["workload_started"]
    assert not result["timed_out"]
    assert not result["cancelled"]
    assert proc.returncode == result["cli_exit_code"]

    # 验证读取文件
    assert "Hello AgentFlow" in result["stdout"]

    print("[PASS] 文件读取")

    # 验证创建普通文件
    output = workspace / "output.txt"

    assert output.exists()
    assert output.read_text() == "file created\n"

    print("[PASS] 普通文件创建")

    # 解析内核安全状态
    fields = {}

    for line in result["stdout"].splitlines():
        if ":" in line:
            key, value = line.split(":", 1)
            fields[key.strip()] = value.strip()

    assert fields["NoNewPrivs"] == "1"
    assert fields["Seccomp"] == "2"

    # 验证目录创建权限
    testdir = workspace / "testdir"

    if denied:
        assert fields["Seccomp"] == "2"
        assert result["cli_exit_code"] != 0
        assert "Operation not permitted" in result["stderr"]
        assert not testdir.exists()

        print("[PASS] Seccomp Filter Mode")
        print("[PASS] 目录创建被拒绝")

    else:
        assert result["cli_exit_code"] == 0
        assert testdir.is_dir()

        print("[PASS] 目录创建成功")

    # 验证环境清理
    assert not list(runs.iterdir())

    print("[PASS] 容器清理")


# ========================================
# 对照组
# ========================================

run_case("default_security", [])


# ========================================
# 实验组
# ========================================

run_case(
    "custom_security",
    ["mkdir", "mkdirat", "mount"]
)


print("\n" + "=" * 60)
print("AgentFlow Seccomp Tests Passed")
print("=" * 60)

PY