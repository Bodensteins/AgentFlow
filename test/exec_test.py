"""验证exec、临时Bundle和模板复用。"""
import json
from pathlib import Path
from tempfile import TemporaryDirectory

from common import INVALID_ARGS, SUCCESS, cli, create_templates


def execute(workspace, *args, env=None):
    proc = cli("exec", "--workspace", workspace, *args, env=env)
    result = json.loads(proc.stdout)
    assert result["status"] == "success" and result["workload_exit_code"] == SUCCESS, result
    return result["stdout"]


with TemporaryDirectory(prefix="agentflow-exec-") as tmp:
    lab = Path(tmp)
    work = lab / "workspace"
    bundles = lab / "bundles"
    (work / "src").mkdir(parents=True)
    bundles.mkdir()

    output = execute(work, "--bundle-root", bundles, "--", "echo", "Hello AgentFlow")
    assert output == "Hello AgentFlow\n" and not list(bundles.iterdir())
    execute(work, "--bundle-root", bundles, "--keep-bundle", "--", "echo", "keep")
    saved, = bundles.iterdir()
    assert (saved / "config.json").is_file() and (saved / "rootfs").is_dir()
    print("[PASS] Bundle自动清理与保留")

    output = execute(work, "--cwd", "/work/src", "--env", "MODE=development",
                     "--env", "LANGUAGE=python", "--", "sh", "-c",
                     'pwd && echo "$MODE" && echo "$LANGUAGE"')
    assert output == "/work/src\ndevelopment\npython\n", output
    print("[PASS] 工作目录与环境变量")

    home = lab / "home"
    env = create_templates(home)
    rootfs = home / "agentflow-templates/busybox/rootfs"
    listing = cli("template", "list", env=env).stdout
    assert "busybox" in listing and "python" in listing, listing
    output = execute(work, "--template", "busybox", "--", "sh", "-c",
                     "ls -i /bin/busybox && echo hello > /tmp/test.txt", env=env)
    assert int(output.split()[0]) == (rootfs / "bin/busybox").stat().st_ino
    execute(work, "--rootfs", rootfs, "--", "sh", "-c", "test ! -e /tmp/test.txt", env=env)
    assert rootfs.is_dir()
    print("[PASS] 模板复用与tmpfs隔离")

    code = """
import ssl, sqlite3, ctypes, bz2, lzma
db = sqlite3.connect(":memory:")
print(db.execute("SELECT 1 + 2").fetchone()[0])
db.close()
"""
    output = execute(work, "--template", "python", "--timeout", "5s",
                     "--", "python3", "-c", code, env=env)
    assert output == "3\n", output
    print("[PASS] Python扩展模块与SQLite")

    cli("exec", "--workspace", work, "--template", "busybox", "--rootfs", rootfs,
        "--", "echo", "test", env=env, expected=INVALID_ARGS)
    for name in ("busybox", "python"):
        cli("template", "remove", name, env=env)
    assert not rootfs.exists() and "暂无模板" in cli("template", "list", env=env).stdout
    print("[PASS] 参数互斥与模板删除")
