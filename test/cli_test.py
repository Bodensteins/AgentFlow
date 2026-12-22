"""检查CLI参数、帮助信息和清理失败时的JSON输出。"""

import json
import os
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory


def cli(*args, **kwargs):
    return subprocess.run(
        ["./agentflow", *args],
        text=True,
        capture_output=True,
        timeout=20,
        **kwargs,
    )


# 1. 帮助信息
for args in (["--help"], ["prepare", "--help"], ["run", "--help"]):
    proc = cli(*args)

    help_text = proc.stdout + proc.stderr

    assert proc.returncode == 0, proc
    assert "prepare" in help_text and "--policy" in help_text
    assert "run --bundle" in help_text and "--timeout" in help_text

print("[PASS] CLI帮助信息")


# 2. 非法参数
for args in ([], ["unknown-command"], ["run"], ["prepare"]):
    proc = cli(*args)

    assert proc.returncode == 2, proc
    assert proc.stderr, proc
    assert not proc.stdout, proc

print("[PASS] CLI非法参数")


# 3. 模拟容器清理失败
with TemporaryDirectory(prefix="agentflow-cli-") as tmp:

    lab = Path(tmp)

    # 提供采样模式读取所需的OCI配置
    (lab / "config.json").write_text("{}")

    # 创建启动同步管道
    os.mkfifo(lab / "start.fifo")

    fake = lab / "runc"

    fake.write_text("""#!/bin/sh

while [ "$#" -gt 0 ]; do
    case "$1" in

        --pid-file)
            (
                read -r value < "$TMPDIR/start.fifo"
                echo "task output"
                echo "task stderr" >&2
                exit 0
            ) &

            echo "$!" > "$2"
            exit 0
            ;;

        start)
            echo "start" > "$TMPDIR/start.fifo"
            exit 0
            ;;

        delete)
            echo "simulated cleanup failure" >&2
            exit 1
            ;;

    esac

    shift
done

exit 2
""")

    fake.chmod(0o700)

    env = dict(
        os.environ,
        PATH=tmp,
        TMPDIR=tmp,
    )

    proc = cli(
        "run",
        "--bundle", tmp,
        "--timeout", "5s",
        env=env,
    )

    assert proc.stdout, proc.stderr

    result = json.loads(proc.stdout)

    print(json.dumps(result, indent=2))

    assert proc.returncode == 125, result
    assert result["cli_exit_code"] == 125, result
    assert result["workload_exit_code"] == 0, result
    assert result["workload_started"], result

    assert result["status"] == "runtime_error", result
    assert result["failure_reason"] == "cleanup_error", result

    assert result["stdout"] == "task output\n", result
    assert result["stderr"] == "task stderr\n", result

    assert "simulated cleanup failure" in result["cleanup_error"]

print("[PASS] 清理失败时保留任务结果并返回125")