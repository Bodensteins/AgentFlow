"""检查CLI参数、帮助信息和清理失败时的JSON输出。"""
import json
import os
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory


def cli(*args, **kwargs):
    return subprocess.run(
        ["./agentflow", *args], text=True, capture_output=True, timeout=20, **kwargs
    )


for args in (["--help"], ["prepare", "--help"], ["run", "--help"]):
    proc = cli(*args)
    help_text = proc.stdout + proc.stderr
    assert proc.returncode == 0, proc
    assert "prepare" in help_text and "--policy" in help_text, help_text
    assert "run --bundle" in help_text and "--timeout" in help_text, help_text

for args in ([], ["unknown-command"], ["run"], ["prepare"]):
    proc = cli(*args)
    assert proc.returncode == 2 and proc.stderr and not proc.stdout, proc

print("[PASS] CLI参数和帮助信息")

# 只对子进程替换runc，模拟任务成功但delete失败，不创建真实容器。
with TemporaryDirectory(prefix="agentflow-cli-") as tmp:
    fake = Path(tmp) / "runc"
    fake.write_text("""#!/bin/sh
while [ "$#" -gt 0 ]; do
    case "$1" in
        --pid-file)
            echo "$$" > "$2"
            echo "task output"
            echo "task stderr" >&2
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
    env = dict(os.environ, PATH=tmp, TMPDIR=tmp)
    proc = cli("run", "--bundle", tmp, env=env)
    result = json.loads(proc.stdout)
    assert proc.returncode == result["cli_exit_code"] == 125, result
    assert result["workload_started"], result
    assert result["stdout"] == "task output\n", result
    assert result["stderr"] == "task stderr\n", result
    assert "simulated cleanup failure" in result["cleanup_error"], result

print("[PASS] 清理失败时保留任务结果并返回125")
