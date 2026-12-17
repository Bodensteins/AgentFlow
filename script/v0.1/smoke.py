import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

cases = [
    ("success", ["/bin/busybox", "echo", "hello"], "5s", 0, True),
    ("nonzero", ["/bin/busybox", "sh", "-c", "exit 1"], "5s", 1, True),
    ("startup error", ["/missing-binary"], "5s", 125, False),
    ("timeout", ["/bin/busybox", "sleep", "60"], "2s", 124, None),
]

with tempfile.TemporaryDirectory(prefix="agentflow-smoke-") as temp:
    lab = Path(temp)
    bundle = lab / "bundle"
    shutil.copytree(Path(sys.argv[1]), bundle)
    runs = lab / "runs"
    runs.mkdir()
    config_path = bundle / "config.json"
    config = json.loads(config_path.read_text())

    # 用agentflow循环运行cases中的命令和限制
    for label, args, limit, code, started in cases:
        config["process"]["args"] = args
        config_path.write_text(json.dumps(config))
        proc = subprocess.run(
            ["./agentflow", "run", "--bundle", str(bundle), "--timeout", limit],
            capture_output=True, text=True, timeout=25,
            env={**os.environ, "TMPDIR": str(runs)},
        )
        result = json.loads(proc.stdout)

        # 检查agentflow保存的信息和操作系统直接传回来的是否一致
        assert proc.returncode == result["cli_exit_code"] == code, label
        assert result["timed_out"] == (label == "timeout"), label
        if started is not None:
            assert result["workload_started"] == started, label
        assert not list(runs.iterdir()), (label, "运行状态目录有残留")
        print(label, "OK", flush=True)