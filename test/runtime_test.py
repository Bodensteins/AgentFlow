"""使用临时Bundle运行Smoke测试，并验证Host与Isolated网络模式。"""
import json
import os
import shutil
import subprocess
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
from tempfile import TemporaryDirectory
from threading import Thread


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"agentflow-network-ok\n")


def prepare(lab, mode):
    bundle = lab / mode
    (bundle / "rootfs/bin").mkdir(parents=True)
    shutil.copy2("/bin/busybox", bundle / "rootfs/bin/busybox")
    subprocess.run(["runc", "spec", "--rootless", "--bundle", bundle], check=True)
    policy = lab / f"{mode}.json"
    policy.write_text(json.dumps({"workspace_mode": "ro", "network": mode}))
    config = bundle / "config.json"
    proc = subprocess.run(
        ["./agentflow", "prepare", config, lab / "work", "--policy", policy],
        check=True, text=True, stdout=subprocess.PIPE,
    )
    spec = json.loads(proc.stdout)
    spec["process"]["terminal"] = False
    config.write_text(json.dumps(spec))
    return bundle


def check_network(lab, bundle, port):
    config = bundle / "config.json"
    spec = json.loads(config.read_text())
    spec["process"]["args"] = [
        "/bin/busybox", "sh", "-ec",
        "/bin/busybox readlink /proc/self/ns/net\n"
        f"exec /bin/busybox wget -Y off -O - http://127.0.0.1:{port}/",
    ]
    config.write_text(json.dumps(spec))
    proc = subprocess.run(
        ["./agentflow", "run", "--bundle", bundle, "--timeout", "5s"],
        capture_output=True, text=True, timeout=25,
        env=dict(os.environ, TMPDIR=str(lab / "runs")),
    )
    assert proc.stdout, proc.stderr
    result = json.loads(proc.stdout)
    assert result["workload_started"] and not result["timed_out"], result
    assert not result["cancelled"] and "cleanup_error" not in result, result
    assert result["cli_exit_code"] == proc.returncode, result
    ns, _, body = result["stdout"].partition("\n")
    assert ns.startswith("net:["), result
    host_ns = os.readlink("/proc/self/ns/net")
    if bundle.name == "host":
        assert ns == host_ns and proc.returncode == 0, result
        assert body == "agentflow-network-ok\n", result
    else:
        assert ns != host_ns and proc.returncode == 1, result
        assert not body and "can't connect" in result["stderr"], result
    assert not list((lab / "runs").iterdir()), "存在运行状态残留"
    print(f"[PASS] 网络模式 {bundle.name}")


with TemporaryDirectory(prefix="agentflow-runtime-") as tmp:
    lab = Path(tmp)
    (lab / "work").mkdir()
    (lab / "runs").mkdir()
    isolated = prepare(lab, "isolated")
    subprocess.run([sys.executable, "script/v0.1/smoke.py", isolated], check=True)
    host = prepare(lab, "host")

    # 使用本地随机端口，测试结束后自动关闭服务。
    with HTTPServer(("127.0.0.1", 0), Handler) as server:
        thread = Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            for bundle in (host, isolated):
                check_network(lab, bundle, server.server_port)
        finally:
            server.shutdown()
            thread.join()
