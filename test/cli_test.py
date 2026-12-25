"""检查CLI参数、帮助信息和清理失败时的JSON输出。"""
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory

from common import INVALID_ARGS, RUNTIME_ERROR, SUCCESS, cli

for args in (["--help"], ["prepare", "--help"], ["run", "--help"]):
    proc = cli(*args)
    help_text = proc.stdout + proc.stderr
    assert "prepare" in help_text and "--policy" in help_text
    assert "run --bundle" in help_text and "--timeout" in help_text
print("[PASS] CLI帮助信息")

for args in ([], ["unknown-command"], ["run"], ["prepare"]):
    proc = cli(*args, expected=INVALID_ARGS)
    assert proc.stderr and not proc.stdout, proc
print("[PASS] CLI非法参数")

# 用FIFO模拟runc create/start，令delete失败，验证任务输出和退出码仍然保留。
with TemporaryDirectory(prefix="agentflow-cli-") as tmp:
    lab = Path(tmp)
    (lab / "config.json").write_text("{}")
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
            exit 0 ;;
        start)
            echo start > "$TMPDIR/start.fifo"
            exit 0 ;;
        delete)
            echo "simulated cleanup failure" >&2
            exit 1 ;;
    esac
    shift
done
exit 2
""")
    fake.chmod(0o700)
    env = dict(os.environ, PATH=tmp, TMPDIR=tmp)
    proc = cli("run", "--bundle", lab, "--timeout", "5s", env=env, expected=RUNTIME_ERROR)
    assert proc.stdout, proc.stderr
    result = json.loads(proc.stdout)
    assert result["cli_exit_code"] == RUNTIME_ERROR and result["workload_started"], result
    assert result["workload_exit_code"] == SUCCESS, result
    assert result["status"] == "runtime_error" and result["failure_reason"] == "cleanup_error", result
    assert result["stdout"] == "task output\n" and result["stderr"] == "task stderr\n", result
    assert "simulated cleanup failure" in result["cleanup_error"], result
    print("[PASS] 清理失败时保留任务结果")
