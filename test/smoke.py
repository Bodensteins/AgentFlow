import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path


cases = [
    (
        "success",
        ["/bin/busybox", "echo", "hello"],
        "5s",
        0,
        0,
        "success",
        None,
    ),
    (
        "nonzero",
        ["/bin/busybox", "sh", "-c", "exit 9"],
        "5s",
        9,
        9,
        "failed",
        "nonzero_exit",
    ),
    (
        "startup error",
        ["/missing-binary"],
        "5s",
        125,
        None,
        "runtime_error",
        "startup_error",
    ),
    (
        "timeout",
        ["/bin/busybox", "sleep", "60"],
        "2s",
        124,
        137,
        "timed_out",
        "timeout",
    ),
]


with tempfile.TemporaryDirectory(prefix="agentflow-smoke-") as temp:

    lab = Path(temp)

    bundle = lab / "bundle"

    shutil.copytree(Path(sys.argv[1]), bundle)

    runs = lab / "runs"
    runs.mkdir()

    config_path = bundle / "config.json"

    config = json.loads(config_path.read_text())

    for label, args, limit, cli_code, workload_code, status, reason in cases:

        config["process"]["args"] = args

        config_path.write_text(json.dumps(config))

        proc = subprocess.run(
            [
                "./agentflow",
                "run",
                "--bundle", str(bundle),
                "--timeout", limit,
            ],
            capture_output=True,
            text=True,
            timeout=25,
            env={**os.environ, "TMPDIR": str(runs)},
        )

        assert proc.stdout, (label, proc.stderr)

        result = json.loads(proc.stdout)

        # 退出码
        assert proc.returncode == cli_code, result
        assert result["cli_exit_code"] == cli_code, result
        assert result["workload_exit_code"] == workload_code, result

        # 执行状态
        assert result["status"] == status, result
        assert result.get("failure_reason") == reason, result

        # 生命周期
        assert result["timed_out"] == (label == "timeout"), result
        assert result["workload_started"] == (label != "startup error"), result
        assert not result["cancelled"], result

        # 清理检查
        assert "cleanup_error" not in result, result
        assert not list(runs.iterdir()), (label, "运行状态目录有残留")

        # 特定用例
        if label == "success":
            assert result["stdout"] == "hello\n", result

        if label == "timeout":
            assert result["signal"] == "SIGKILL", result

        print(
            f"[PASS] {label:<15} "
            f"status={status:<15} "
            f"cli={cli_code} "
            f"workload={workload_code}",
            flush=True,
        )