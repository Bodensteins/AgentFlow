"""验证Cgroup v2的实际限制与资源采样。"""
from tempfile import TemporaryDirectory

from common import BUSYBOX, LIMITS, SUCCESS, TIMEOUT, Bundle


def run(box, script, *, timeout="10s", expected=SUCCESS):
    result = box.run(BUSYBOX, "sh", "-c", script, timeout=timeout, expected=expected)
    assert result["resources"] is not None, result
    return result


with TemporaryDirectory(prefix="agentflow-resources-") as lab:
    box = Bundle(lab)
    spec = box.prepare(resources=LIMITS)

    normal = run(box, "echo hello AgentFlow; /bin/busybox sleep 1")
    assert normal["stdout"] == "hello AgentFlow\n", normal
    stats = normal["resources"]
    assert stats["memory_peak_bytes"] > 0, stats
    assert stats["oom_kills"] == stats["pids_limit_hits"] == 0, stats
    print("[PASS] 正常采样")

    # 20% CPU配额，持续忙等5秒，应消耗约1秒CPU时间。
    cpu = run(box, """
        while :; do :; done &
        worker=$!
        /bin/busybox sleep 5
        kill -9 "$worker"
    """)["resources"]
    assert cpu["cpu_throttled_usec"] > 0, cpu
    assert 500_000 < cpu["cpu_usage_usec"] < 1_500_000, cpu
    print("[PASS] CPU配额与节流")

    # 仅此用例禁用Swap。保留Shell让监控协程采集OOM事件。
    memory = spec["linux"]["resources"]["memory"]
    memory["swap"] = memory["limit"]
    oom = run(box, """
        /bin/busybox dd if=/dev/zero of=/dev/null bs=192M count=1
        code=$?
        /bin/busybox sleep 1
        exit "$code"
    """, expected=None)
    assert oom["cli_exit_code"] != SUCCESS and oom["resources"]["oom_kills"] > 0, oom
    print("[PASS] 内存上限与OOM")

    box.prepare(resources=LIMITS)
    pids = run(box, """
        /bin/busybox sleep 4 &
        guard=$!
        (
            i=0
            while [ "$i" -lt 40 ]; do
                /bin/busybox sleep 2 &
                i=$((i + 1))
            done
            wait
        )
        wait "$guard"
    """, expected=None)
    assert pids["resources"]["pids_limit_hits"] > 0, pids
    print("[PASS] PIDs限制")

    run(box, "exec /bin/busybox sleep 10", timeout="2s", expected=TIMEOUT)
    print("[PASS] 超时采样")
