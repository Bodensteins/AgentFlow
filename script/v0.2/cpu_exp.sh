cd ~/project/AgentFlow

go build -o agentflow .

mkdir -p tmp

lab=$(mktemp -d "$PWD/tmp/resource-demo.XXXXXX")

bundle="$lab/bundle"
workspace="$lab/workspace"

mkdir -p "$bundle/rootfs/bin"
mkdir -p "$workspace"

cp /bin/busybox "$bundle/rootfs/bin/"

runc spec --rootless --bundle "$bundle"

./agentflow prepare \
    "$bundle/config.json" \
    "$workspace" \
    --policy policy.json \
    > "$bundle/config.next.json"

python3 - "$bundle/config.next.json" <<'PY'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
config = json.loads(path.read_text())

config["process"]["terminal"] = False
config["process"]["capabilities"] = {}

config["linux"]["cgroupsPath"] = "user.slice:agentflow:cpu-demo"

config["process"]["args"] = [
    "/bin/busybox",
    "sh",
    "-c",
    'while :; do :; done & worker=$!; /bin/busybox sleep 5; kill -9 "$worker"'
]

path.write_text(json.dumps(config, indent=2))
PY

mv "$bundle/config.next.json" "$bundle/config.json"

runc --systemd-cgroup \
    --root "$lab/state" \
    run \
    --pid-file "$lab/init.pid" \
    --bundle "$bundle" \
    cpu-demo &

runc_pid=$!

for i in {1..50}; do
    if [[ -s "$lab/init.pid" ]]; then
        break
    fi
    sleep 0.1
done

pid=$(cat "$lab/init.pid")

echo "容器进程 PID: $pid"

cg_path=$(cut -d: -f3 "/proc/$pid/cgroup")
cg="/sys/fs/cgroup$cg_path"

echo "容器 Cgroup: $cg"

echo "CPU 配额:"
cat "$cg/cpu.max"

sleep 3

echo "CPU 统计信息:"
cat "$cg/cpu.stat"

wait "$runc_pid"

