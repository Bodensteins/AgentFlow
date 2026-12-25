"""验证容器生命周期、退出状态和网络隔离。"""
import os
from http.server import BaseHTTPRequestHandler, HTTPServer
from tempfile import TemporaryDirectory
from threading import Thread

from common import BUSYBOX, FAILURE, RUNTIME_ERROR, SUCCESS, TIMEOUT, Bundle


def check_lifecycle(box):
    box.prepare()
    cases = [
        ([BUSYBOX, "echo", "hello"], SUCCESS, SUCCESS, "success", None),
        ([BUSYBOX, "sh", "-c", "exit 9"], 9, 9, "failed", "nonzero_exit"),
        (["/missing-binary"], RUNTIME_ERROR, None, "runtime_error", "startup_error"),
        ([BUSYBOX, "sleep", "60"], TIMEOUT, 137, "timed_out", "timeout"),
    ]
    for args, code, workload, status, reason in cases:
        result = box.run(*args, timeout="2s" if code == TIMEOUT else "5s",
                         expected=code, started=workload is not None)
        assert result["status"] == status and result.get("failure_reason") == reason, result
        assert result["workload_exit_code"] == workload, result
        if code == SUCCESS:
            assert result["stdout"] == "hello\n", result
        if code == TIMEOUT:
            assert result["signal"] == "SIGKILL", result
        print(f"[PASS] {reason or status}")


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"agentflow-network-ok\n")


def check_network(box, port):
    script = ("/bin/busybox readlink /proc/self/ns/net\n"
              f"exec /bin/busybox wget -Y off -O - http://127.0.0.1:{port}/")
    host_ns = os.readlink("/proc/self/ns/net")
    for mode, code in (("host", SUCCESS), ("isolated", FAILURE)):
        box.prepare(network=mode)
        result = box.run(BUSYBOX, "sh", "-ec", script, expected=code)
        ns, _, body = result["stdout"].partition("\n")
        assert ns.startswith("net:["), result
        if mode == "host":
            assert ns == host_ns and body == "agentflow-network-ok\n", result
        else:
            assert ns != host_ns and not body and "can't connect" in result["stderr"], result
        print(f"[PASS] 网络模式 {mode}")


with TemporaryDirectory(prefix="agentflow-runtime-") as lab:
    box = Bundle(lab)
    check_lifecycle(box)
    with HTTPServer(("127.0.0.1", 0), Handler) as server:
        thread = Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            check_network(box, server.server_port)
        finally:
            server.shutdown()
            thread.join()
