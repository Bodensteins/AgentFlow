#!/usr/bin/env bash
set -euo pipefail

# ========================================
# 1. 编译 AgentFlow
# ========================================

go build -o agentflow .

mkdir -p tmp

lab=$(mktemp -d "$PWD/tmp/security-test.XXXXXX")

bundle="$lab/bundle"
workspace="$lab/workspace"
runs="$lab/runs"

mkdir -p "$bundle/rootfs/bin"
mkdir -p "$workspace"
mkdir -p "$runs"

echo "实验目录: $lab"

# ========================================
# 2. 创建 OCI Bundle
# ========================================

cp /bin/busybox "$bundle/rootfs/bin/"

echo "Hello AgentFlow" > "$workspace/input.txt"

runc spec --rootless --bundle "$bundle"

# ========================================
# 3. 集成测试
# ========================================

python3 - "$PWD/agentflow" "$bundle" "$workspace" "$runs" "$lab" <<'PY'
import json
import os
import subprocess
import sys
from pathlib import Path

binary = Path(sys.argv[1])
bundle = Path(sys.argv[2])
workspace = Path(sys.argv[3])
runs = Path(sys.argv[4])
lab = Path(sys.argv[5])

config_path = bundle / "config.json"
base_path = lab / "base.json"

# ========================================
# 准备原始 OCI 配置
# ========================================

config = json.loads(config_path.read_text())

config["process"]["terminal"] = False

# 设置与预期不同的初始配置，验证 AgentFlow 是否覆盖
config["process"]["noNewPrivileges"] = False
config["root"]["readonly"] = False

config["process"]["capabilities"] = {
    "bounding": ["CAP_CHOWN"],
    "effective": ["CAP_CHOWN"],
    "permitted": ["CAP_CHOWN"]
}

base_path.write_text(json.dumps(config, indent=2))


# ========================================
# 生成安全配置
# ========================================

def prepare(mode):
    policy = {
        "workspace_mode": mode,
        "network": "isolated",
        "resources": {
            "cpu_millis": 500,
            "memory_mb": 128,
            "pids_limit": 32
        }
    }

    policy_path = lab / "policy.json"
    policy_path.write_text(json.dumps(policy, indent=2))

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
        text=True,
        check=True
    )

    return json.loads(proc.stdout)


# ========================================
# 检查 OCI 安全配置
# ========================================

def check_config(config):
    process = config["process"]
    capabilities = process["capabilities"]

    for name in (
        "bounding",
        "effective",
        "permitted",
        "inheritable",
        "ambient"
    ):
        assert capabilities[name] == [], \
            f"{name} 权限未清空"

    assert process["noNewPrivileges"] is True
    assert config["root"]["readonly"] is True

    print("[PASS] OCI 安全配置生成")


# ========================================
# 容器内部测试程序
# ========================================

command = r'''
echo "=== Process Security ==="

/bin/busybox grep -E '^(Cap|NoNewPrivs)' /proc/1/status

echo "=== Rootfs Mount ==="

/bin/busybox awk '$5 == "/" {
    print "root_options:", $6
}' /proc/self/mountinfo

echo "=== Rootfs Write ==="

if /bin/busybox touch /agentflow-test.txt 2>/dev/null; then
    echo "root_write: success"
else
    echo "root_write: denied"
fi

echo "=== Workspace Read ==="

/bin/busybox cat /work/input.txt

echo "=== Workspace Write ==="

if /bin/busybox touch /work/output.txt 2>/dev/null; then
    echo "workspace_write: success"
else
    echo "workspace_write: denied"
fi
'''


# ========================================
# 执行容器
# ========================================

def run_case(mode):
    print("\n" + "=" * 60)
    print("Workspace Mode:", mode)
    print("=" * 60)

    config = prepare(mode)

    check_config(config)

    config["process"]["args"] = [
        "/bin/busybox",
        "sh",
        "-c",
        command
    ]

    config_path.write_text(json.dumps(config, indent=2))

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
        print(proc.stderr)

    result = json.loads(proc.stdout)

    print(json.dumps(result, indent=4, ensure_ascii=False))

    assert proc.returncode == 0, result
    assert result["cli_exit_code"] == 0
    assert result["workload_started"]
    assert not result["timed_out"]

    stdout = result["stdout"]

    print("\n容器内部检测结果:")
    print(stdout)

    fields = {}

    for line in stdout.splitlines():
        if ":" in line:
            key, value = line.split(":", 1)
            fields[key.strip()] = value.strip()

    # 检查 Capabilities
    for name in (
        "CapInh",
        "CapPrm",
        "CapEff",
        "CapBnd",
        "CapAmb"
    ):
        assert int(fields[name], 16) == 0, \
            f"{name} 权限未清空"

    print("[PASS] Capabilities")

    # 检查 NoNewPrivileges
    assert fields["NoNewPrivs"] == "1"

    print("[PASS] NoNewPrivileges")

    # 检查根文件系统
    assert "ro" in fields["root_options"].split(",")
    assert fields["root_write"] == "denied"
    assert not (bundle / "rootfs/agentflow-test.txt").exists()

    print("[PASS] Rootfs Readonly")

    # 检查 Workspace
    assert "Hello AgentFlow" in stdout

    output = workspace / "output.txt"

    if mode == "ro":
        assert fields["workspace_write"] == "denied"
        assert not output.exists()

    if mode == "rw":
        assert fields["workspace_write"] == "success"
        assert output.exists()

    print(f"[PASS] Workspace {mode}")

    # 检查状态目录
    assert not list(runs.iterdir())

    print("[PASS] Cleanup")


# ========================================
# 执行测试
# ========================================

run_case("ro")
run_case("rw")

print("\n" + "=" * 60)
print("AgentFlow Security Tests Passed")
print("=" * 60)

PY