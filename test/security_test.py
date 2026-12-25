"""对照OCI配置、容器行为与宿主机文件，验证安全策略。"""
from tempfile import TemporaryDirectory

from common import BUSYBOX, LIMITS, SUCCESS, Bundle

DEFAULT_DENIED = {"mount", "umount2", "pivot_root", "ptrace", "bpf"}
RESOURCES = dict(LIMITS, cpu_millis=500)


def check_process(box, mode):
    # 先显式放宽基础配置，确认prepare确实覆盖了它。
    box.base["root"]["readonly"] = False
    box.base["process"].update(noNewPrivileges=False, capabilities={
        key: ["CAP_CHOWN"] for key in ("bounding", "effective", "permitted")
    })
    spec = box.prepare(mode, resources=RESOURCES)
    process = spec["process"]
    assert spec["root"]["readonly"] and process["noNewPrivileges"]
    for key in ("bounding", "effective", "permitted", "inheritable", "ambient"):
        assert process["capabilities"][key] == [], key

    (box.work / "input").write_text("hello\n")
    result = box.run(BUSYBOX, "sh", "-ec", """
        /bin/busybox grep -E '^(Cap|NoNewPrivs)' /proc/1/status
        /bin/busybox awk '$5 == "/" {print "root:", $6}' /proc/self/mountinfo
        if /bin/busybox touch /test.txt; then exit 1; fi
        /bin/busybox cat /work/input
        if /bin/busybox touch /work/output; then echo rw; else echo ro; fi
    """)
    lines = result["stdout"].splitlines()
    fields = dict(line.split(":", 1) for line in lines if ":" in line)
    for key in ("CapInh", "CapPrm", "CapEff", "CapBnd", "CapAmb"):
        assert int(fields[key], 16) == 0, fields
    assert fields["NoNewPrivs"].strip() == "1", fields
    assert "ro" in fields["root"].strip().split(","), fields
    assert not (box.path / "rootfs/test.txt").exists()
    assert lines[-2:] == ["hello", mode], result
    assert (box.work / "output").exists() == (mode == "rw")


def check_seccomp(box, deny):
    # mount与默认列表重复，用于验证去重。
    extra = ["mkdir", "mkdirat", "mount"] if deny else []
    spec = box.prepare("rw", resources=RESOURCES, security={"deny_syscalls": extra})
    seccomp = spec["linux"]["seccomp"]
    assert seccomp["defaultAction"] == "SCMP_ACT_ALLOW"
    rule = seccomp["syscalls"][0]
    assert sorted(rule["names"]) == sorted(DEFAULT_DENIED | set(extra)), rule
    assert rule["action"] == "SCMP_ACT_ERRNO" and rule["errnoRet"] == 1, rule

    (box.work / "input").write_text("hello\n")
    result = box.run(BUSYBOX, "sh", "-ec", """
        /bin/busybox grep -E '^(NoNewPrivs|Seccomp):' /proc/1/status
        /bin/busybox cat /work/input
        echo created > /work/output
        exec /bin/busybox mkdir /work/testdir
    """, expected=None)
    lines = result["stdout"].splitlines()
    fields = dict(line.split() for line in lines if ":" in line)
    assert fields["NoNewPrivs:"] == "1" and fields["Seccomp:"] == "2", result
    assert "hello" in lines and (box.work / "output").read_text() == "created\n"
    assert (result["cli_exit_code"] != SUCCESS) == deny, result
    testdir = box.work / "testdir"
    if deny:
        assert "Operation not permitted" in result["stderr"] and not testdir.exists(), result
    else:
        assert testdir.is_dir()


def check_paths(box, protected):
    work = box.work
    for directory in (".git", "config", "src", "output"):
        (work / directory).mkdir()
    (work / ".env").write_text("secret\n")
    (work / ".git/config").write_text("repo\n")
    (work / "config/app").write_text("original\n")
    (work / "src/main.go").write_text("package main\n")

    security = {"masked_paths": ["/work/.env", "/work/.git"],
                "readonly_paths": ["/work/config"]} if protected else {}
    linux = box.prepare("rw", resources=RESOURCES, security=security)["linux"]
    for key, option in (("maskedPaths", "masked_paths"), ("readonlyPaths", "readonly_paths")):
        required = set(box.base["linux"].get(key, [])) | set(security.get(option, []))
        assert required.issubset(linux[key]), linux[key]

    result = box.run(BUSYBOX, "sh", "-ec", """
        /bin/busybox cat /work/.env
        /bin/busybox ls -A /work/.git
        /bin/busybox cat /work/config/app
        if echo changed > /work/config/app; then echo wrote; fi
        if /bin/busybox touch /work/config/new; then echo created; fi
        echo '// modified' >> /work/src/main.go
        echo ok > /work/output/result
    """)
    expected = ["original"] if protected else ["secret", "config", "original", "wrote", "created"]
    assert result["stdout"].splitlines() == expected, result
    assert (work / "config/app").read_text() == ("original\n" if protected else "changed\n")
    assert (work / "config/new").exists() == (not protected)
    assert (work / ".env").read_text() == "secret\n"
    assert (work / ".git/config").read_text() == "repo\n"
    assert "// modified" in (work / "src/main.go").read_text()
    assert (work / "output/result").read_text() == "ok\n"


for check, variants in (
    (check_process, ("ro", "rw")),
    (check_seccomp, (False, True)),
    (check_paths, (False, True)),
):
    for variant in variants:
        with TemporaryDirectory(prefix="agentflow-security-") as lab:
            check(Bundle(lab), variant)
        print(f"[PASS] {check.__name__}({variant})")
