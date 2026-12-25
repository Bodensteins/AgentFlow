"""验证多步骤执行、失败中止、超时来源与主动取消。"""
import json
import signal
import subprocess
import time
from pathlib import Path
from tempfile import TemporaryDirectory

from common import BINARY, FAILURE, INTERRUPTED, LIMITS, SUCCESS, TIMEOUT, cli, create_templates


def step(name, *args, template="busybox", timeout="10s"):
    return dict(name=name, template=template, args=args, timeout=timeout)


def cancel_after_ready(args, env, ready):
    # 等第二步写入标记再发送SIGINT，避免机器负载影响取消时机。
    proc = subprocess.Popen([BINARY, *args], env=env, text=True,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    try:
        deadline = time.monotonic() + 10
        while not ready.exists():
            if proc.poll() is not None or time.monotonic() >= deadline:
                raise RuntimeError("第二步未就绪")
            time.sleep(0.05)
        proc.send_signal(signal.SIGINT)
        stdout, stderr = proc.communicate(timeout=20)
        assert proc.returncode == INTERRUPTED, (stdout, stderr)
        return stdout
    finally:
        if proc.poll() is None:
            proc.send_signal(signal.SIGINT)
            try:
                proc.communicate(timeout=20)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.communicate()


def check_resources(result):
    samples = [s["result"]["resources"] for s in result["steps"]
               if s.get("result") and s["result"].get("resources")]
    total = result["resources"]
    assert samples and total["sampled_steps"] == len(samples), result
    for key in ("cpu_usage_usec", "cpu_throttled_usec", "oom_kills", "pids_limit_hits"):
        assert total[key] == sum(s[key] for s in samples), (key, total)
    assert total["memory_peak_bytes"] == max(s["memory_peak_bytes"] for s in samples)


def run_task(lab, env, name, steps, expected, timeout="30s"):
    work = lab / name
    work.mkdir()
    spec = lab / f"{name}.json"
    spec.write_text(json.dumps(dict(name=name, timeout=timeout, steps=steps)))
    args = ["task", "run", "--file", spec, "--workspace", work, "--policy", lab / "policy.json"]
    if expected == INTERRUPTED:
        output = cancel_after_ready(args, env, work / "ready")
    else:
        output = cli(*args, env=env, expected=expected, timeout=20).stdout
    result = json.loads(output)
    assert result["task_id"].startswith("task-") and result["name"] == name, result
    assert result["total_steps"] == len(result["steps"]) == len(steps), result
    assert result["duration_ms"] >= 0, result
    check_resources(result)
    return result


def check_success(lab, env):
    code = ("from pathlib import Path; n = int(Path('input.txt').read_text()); "
            "Path('result.txt').write_text(str(n * 2))")
    steps = [
        step("prepare", "sh", "-c", "echo 100 > input.txt"),
        step("compute", "python3", "-c", code, template="python"),
        step("verify", "cat", "result.txt"),
    ]
    result = run_task(lab, env, "success", steps, SUCCESS)
    assert result["status"] == "success" and result["completed_steps"] == 3, result
    assert result["skipped_steps"] == 0 and "failed_step" not in result
    assert "timeout_scope" not in result
    assert result["steps"][2]["result"]["stdout"] == "200"
    assert (lab / "success/result.txt").read_text() == "200"
    print("[PASS] 跨容器共享工作区与资源聚合")


def check_stop(lab, env, name, command, code, *, scope=None):
    steps = [
        step("prepare", "sleep", "2") if scope == "task" else step("prepare", "echo", "ready"),
        step("execute", *command, timeout="2s" if scope == "step" else "30s"),
        step("verify", "touch", "unexpected"),
    ]
    result = run_task(lab, env, name, steps, code, timeout="5s" if scope == "task" else "30s")
    status = {FAILURE: "failed", TIMEOUT: "timed_out", INTERRUPTED: "cancelled"}[code]
    assert result["status"] == status and result["failed_step"] == "execute", result
    assert result["completed_steps"] == result["skipped_steps"] == 1, result
    assert [s["status"] for s in result["steps"]] == ["success", status, "skipped"], result
    assert "result" not in result["steps"][2] and not (lab / name / "unexpected").exists()
    run = result["steps"][1]["result"]
    if scope:
        assert result["timeout_scope"] == scope and run["timed_out"], result
    else:
        assert "timeout_scope" not in result
    if code == FAILURE:
        assert run["workload_exit_code"] == 9 and run["failure_reason"] == "nonzero_exit", run
    if code == INTERRUPTED:
        assert run["cancelled"], run
    print(f"[PASS] {name}")


with TemporaryDirectory(prefix="agentflow-task-") as tmp:
    lab = Path(tmp)
    env = create_templates(lab / "home")
    policy = dict(workspace_mode="rw", network="isolated",
                  resources=dict(LIMITS, sampling_mode="periodic"))
    (lab / "policy.json").write_text(json.dumps(policy))
    check_success(lab, env)
    check_stop(lab, env, "failure", ["sh", "-c", "echo failed >&2; exit 9"], FAILURE)
    check_stop(lab, env, "step_timeout", ["sleep", "60"], TIMEOUT, scope="step")
    check_stop(lab, env, "task_timeout", ["sleep", "60"], TIMEOUT, scope="task")
    check_stop(lab, env, "cancelled", ["sh", "-c", "touch ready && exec sleep 60"], INTERRUPTED)
