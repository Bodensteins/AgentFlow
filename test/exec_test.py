import json
import os
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
BINARY = ROOT / "agentflow"

SUCCESS = 0
INVALID_ARGS = 2


def run(*args, env, expected=SUCCESS):
    proc = subprocess.run(
        [str(BINARY), *args],
        capture_output=True,
        text=True,
        env=env,
        timeout=60,
    )

    assert proc.returncode == expected, (
        args, proc.returncode, proc.stdout, proc.stderr
    )

    return proc


def execute(workspace, env, *args):
    proc = run(
        "exec",
        "--workspace", str(workspace),
        *args,
        env=env,
    )

    result = json.loads(proc.stdout)

    assert result["status"] == "success", result
    assert result["workload_exit_code"] == SUCCESS, result

    return result


def main():
    with tempfile.TemporaryDirectory(
            prefix="agentflow-exec-test-"
    ) as temp:
        lab = Path(temp)

        workspace = lab / "workspace"
        workspace.mkdir()

        bundles = lab / "bundles"
        bundles.mkdir()

        home = lab / "home"
        home.mkdir()

        env = {
            **os.environ,
            "HOME": str(home),
        }

        print("========== AgentFlow v0.5 ==========")

        # 1. 基础执行与Bundle自动清理
        result = execute(
            workspace, env,
            "--bundle-root", str(bundles),
            "--", "echo", "Hello AgentFlow",
        )

        assert result["stdout"] == "Hello AgentFlow\n"
        assert not list(bundles.iterdir())

        print("[PASS] 基础执行与Bundle清理")

        # 2. 工作目录与环境变量
        (workspace / "src").mkdir()

        result = execute(
            workspace, env,
            "--cwd", "/work/src",
            "--env", "MODE=development",
            "--env", "LANGUAGE=python",
            "--", "/bin/sh", "-c",
            'pwd && echo "$MODE" && echo "$LANGUAGE"',
        )

        assert result["stdout"] == (
            "/work/src\ndevelopment\npython\n"
        )

        print("[PASS] 工作目录与环境变量")

        # 3. 保留Bundle
        execute(
            workspace, env,
            "--bundle-root", str(bundles),
            "--keep-bundle",
            "--", "echo", "keep",
        )

        saved = list(bundles.iterdir())

        assert len(saved) == 1
        assert (saved[0] / "config.json").is_file()
        assert (saved[0] / "rootfs").is_dir()

        print("[PASS] Bundle保留")

        # 4. 创建BusyBox模板
        run("template", "create", "busybox", env=env)

        rootfs = (
                home
                / "agentflow-templates"
                / "busybox"
                / "rootfs"
        )

        assert (rootfs / "bin/busybox").is_file()

        proc = run("template", "list", env=env)

        assert "busybox" in proc.stdout

        print("[PASS] 模板创建与查询")

        # 5. 共享Rootfs与独立tmpfs
        result = execute(
            workspace, env,
            "--template", "busybox",
            "--", "/bin/sh", "-c",
            "ls -i /bin/busybox && echo hello > /tmp/test.txt",
        )

        inode = int(result["stdout"].split()[0])

        assert inode == (rootfs / "bin/busybox").stat().st_ino

        execute(
            workspace, env,
            "--rootfs", str(rootfs),
            "--", "/bin/sh", "-c",
            "test ! -e /tmp/test.txt",
        )

        assert rootfs.is_dir()

        print("[PASS] Rootfs复用与tmpfs隔离")

        # 6. Python模板与扩展模块
        run("template", "create", "python", env=env)

        code = """
import ssl
import sqlite3
import ctypes
import bz2
import lzma

db = sqlite3.connect(":memory:")
print(db.execute("SELECT 1 + 2").fetchone()[0])
db.close()
"""

        result = execute(
            workspace, env,
            "--template", "python",
            "--timeout", "5s",
            "--", "python3", "-c", code,
        )

        assert result["stdout"] == "3\n"

        print("[PASS] Python运行环境与动态库依赖")

        # 7. 参数互斥
        run(
            "exec",
            "--workspace", str(workspace),
            "--template", "busybox",
            "--rootfs", str(rootfs),
            "--", "echo", "test",
            env=env,
            expected=INVALID_ARGS,
        )

        print("[PASS] 参数互斥")

        # 8. 删除模板
        run("template", "remove", "busybox", env=env)
        run("template", "remove", "python", env=env)

        assert not rootfs.exists()

        proc = run("template", "list", env=env)

        assert "暂无模板" in proc.stdout

        print("[PASS] 模板删除")

        print("========== All Tests Passed ==========")


if __name__ == "__main__":
    main()