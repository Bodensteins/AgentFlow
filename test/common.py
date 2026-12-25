"""共享CLI调用、临时模板和OCI Bundle。"""
import json
import os
import shutil
import subprocess
from pathlib import Path

BINARY = Path(__file__).resolve().parents[1] / "agentflow"
BUSYBOX = "/bin/busybox"
SUCCESS, FAILURE, INVALID_ARGS = 0, 1, 2
TIMEOUT, RUNTIME_ERROR, INTERRUPTED = 124, 125, 130
LIMITS = {"cpu_millis": 200, "memory_mb": 128, "pids_limit": 32}


def cli(*args, env=None, expected=SUCCESS, timeout=30):
    proc = subprocess.run([BINARY, *args], env=env, text=True,
                          capture_output=True, timeout=timeout)
    if expected is not None:
        assert proc.returncode == expected, (args, proc.returncode, proc.stderr, proc.stdout)
    return proc


def create_templates(home):
    home.mkdir()
    env = dict(os.environ, HOME=str(home))
    for name in ("busybox", "python"):
        cli("template", "create", name, env=env, timeout=60)
    return env


class Bundle:
    """从原始OCI配置生成各用例的配置，运行后检查状态目录。"""

    def __init__(self, lab):
        self.path = Path(lab) / "bundle"
        self.work = Path(lab) / "work"
        self.runs = Path(lab) / "runs"
        self.work.mkdir()
        self.runs.mkdir()
        (self.path / "rootfs/bin").mkdir(parents=True)
        shutil.copy2(BUSYBOX, self.path / "rootfs/bin/busybox")
        subprocess.run(["runc", "spec", "--rootless", "--bundle", self.path], check=True)
        self.config = self.path / "config.json"
        self.base = json.loads(self.config.read_text())
        self.base["process"]["terminal"] = False

    def prepare(self, mode="ro", network="isolated", **options):
        policy = self.path / "policy.json"
        policy.write_text(json.dumps(dict(workspace_mode=mode, network=network, **options)))
        self.config.write_text(json.dumps(self.base))
        proc = cli("prepare", self.config, self.work, "--policy", policy)
        self.spec = json.loads(proc.stdout)
        return self.spec

    def run(self, *args, timeout="5s", expected=SUCCESS, started=True):
        self.spec["process"]["args"] = args
        self.config.write_text(json.dumps(self.spec))
        proc = cli("run", "--bundle", self.path, "--timeout", timeout,
                   env=dict(os.environ, TMPDIR=str(self.runs)), expected=expected)
        assert proc.stdout, proc.stderr
        result = json.loads(proc.stdout)
        assert result["cli_exit_code"] == proc.returncode, result
        assert result["workload_started"] == started, result
        assert result["timed_out"] == (expected == TIMEOUT), result
        assert not result["cancelled"] and "cleanup_error" not in result, result
        assert not list(self.runs.iterdir()), "容器运行状态目录有残留"
        return result
