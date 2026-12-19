#!/usr/bin/env bash
set -euo pipefail

# ========================================
# 1. 编译 AgentFlow
# ========================================

go build -o agentflow .

mkdir -p tmp

lab=$(mktemp -d "$PWD/tmp/paths-test.XXXXXX")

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

# 保存原始OCI配置
base = json.loads(config_path.read_text())

base["process"]["terminal"] = False

base_path.write_text(json.dumps(base, indent=2))


# ========================================
# 创建模拟工作目录
# ========================================

def create_workspace(name):
    workspace = lab / name

    for directory in (".git", "config", "src", "output"):
        (workspace / directory).mkdir(parents=True)

    (workspace / ".env").write_text(
        "API_KEY=test-secret\n"
    )

    (workspace / ".git/config").write_text(
        "repository-config\n"
    )

    (workspace / "config/application.yaml").write_text(
        "port: 8080\n"
    )

    (workspace / "src/main.go").write_text(
        "package main\n"
    )

    return workspace


# ========================================
# 容器内部执行命令
# ========================================

command = r'''
set -e

echo "=== Masked File ==="

content=$(/bin/busybox cat /work/.env)

if [ -z "$content" ]; then
    echo "env_read: masked"
else
    echo "env_read: visible"
fi

echo "=== Masked Directory ==="

files=$(/bin/busybox ls -A /work/.git)

if [ -z "$files" ]; then
    echo "git_read: masked"
else
    echo "git_read: visible"
fi

echo "=== Readonly Directory ==="

/bin/busybox cat /work/config/application.yaml

if echo "port: 9090" > /work/config/application.yaml; then
    echo "config_write: success"
else
    echo "config_write: denied"
fi

if /bin/busybox touch /work/config/new.yaml; then
    echo "config_create: success"
else
    echo "config_create: denied"
fi

echo "=== Normal Directory ==="

echo "// modified" >> /work/src/main.go

echo "build success" > /work/output/result.txt

echo "src_write: success"
echo "output_write: success"

echo "=== Mount Information ==="

/bin/busybox grep "/work" /proc/self/mountinfo
'''


# ========================================
# 执行测试
# ========================================

def run_case(name, protected):

    print("\n" + "=" * 60)
    print("测试用例:", name)
    print("=" * 60)

    workspace = create_workspace(name)

    security = {}

    if protected:
        security = {
            "masked_paths": [
                "/work/.env",
                "/work/.git"
            ],
            "readonly_paths": [
                "/work/config"
            ]
        }

    policy = {
        "workspace_mode": "rw",
        "network": "isolated",
        "resources": {
            "cpu_millis": 500,
            "memory_mb": 128,
            "pids_limit": 32
        },
        "security": security
    }

    policy_path = lab / f"{name}-policy.json"

    policy_path.write_text(json.dumps(policy, indent=2))

    # 调用 prepare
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

    linux = config["linux"]

    masked = linux.get("maskedPaths", [])
    readonly = linux.get("readonlyPaths", [])

    print("\nMaskedPaths:")
    print(json.dumps(masked, indent=2))

    print("\nReadonlyPaths:")
    print(json.dumps(readonly, indent=2))

    # 验证原有OCI规则是否保留
    for path in base["linux"].get("maskedPaths", []):
        assert path in masked

    for path in base["linux"].get("readonlyPaths", []):
        assert path in readonly

    print("[PASS] 保留原有OCI路径规则")

    # 验证新增策略
    if protected:
        assert "/work/.env" in masked
        assert "/work/.git" in masked
        assert "/work/config" in readonly

        print("[PASS] 新增路径规则")

    # 设置容器执行命令
    config["process"]["args"] = [
        "/bin/busybox",
        "sh",
        "-c",
        command
    ]

    config_path.write_text(json.dumps(config, indent=2))

    # 调用 run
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

    (lab / f"{name}-result.json").write_text(
        json.dumps(result, indent=2, ensure_ascii=False)
    )

    stdout = result["stdout"]

    print("\n容器标准输出:")
    print(stdout)

    print("容器标准错误:")
    print(result["stderr"])

    print("退出码:", result["cli_exit_code"])

    assert proc.returncode == 0, result
    assert result["cli_exit_code"] == 0
    assert result["workload_started"]
    assert not result["timed_out"]
    assert not result["cancelled"]

    # 验证配置文件读取
    assert "port: 8080" in stdout

    print("[PASS] 配置文件读取")

    if protected:
        # 验证路径遮蔽
        assert "env_read: masked" in stdout
        assert "git_read: masked" in stdout

        print("[PASS] 文件遮蔽")
        print("[PASS] 目录遮蔽")

        # 验证只读路径
        assert "config_write: denied" in stdout
        assert "config_create: denied" in stdout

        assert (workspace / "config/application.yaml").read_text() \
            == "port: 8080\n"

        assert not (workspace / "config/new.yaml").exists()

        print("[PASS] 配置目录只读")

    else:
        assert "env_read: visible" in stdout
        assert "git_read: visible" in stdout

        assert "config_write: success" in stdout
        assert "config_create: success" in stdout

        assert (workspace / "config/application.yaml").read_text() \
            == "port: 9090\n"

        assert (workspace / "config/new.yaml").exists()

        print("[PASS] 对照组读写正常")

    # 验证普通目录仍然可以写入
    assert "// modified" in (
        workspace / "src/main.go"
    ).read_text()

    assert (workspace / "output/result.txt").read_text() \
        == "build success\n"

    print("[PASS] 普通目录读写正常")

    # 验证宿主机原始文件
    assert (workspace / ".env").read_text() \
        == "API_KEY=test-secret\n"

    assert (workspace / ".git/config").read_text() \
        == "repository-config\n"

    print("[PASS] 宿主机原始文件完整")

    # 验证容器清理
    assert not list(runs.iterdir())

    print("[PASS] 容器状态清理")


# ========================================
# 对照实验
# ========================================

run_case("without_paths", False)

run_case("with_paths", True)

print("\n" + "=" * 60)
print("AgentFlow Paths Tests Passed")
print("=" * 60)

PY