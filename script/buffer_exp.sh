output_lab=$(mktemp -d "$PWD/tmp/buffer-demo.XXXXXX")
output_bundle="$output_lab/bundle"

mkdir -p "$output_bundle/rootfs/bin"
cp /bin/busybox "$output_bundle/rootfs/bin/"
runc spec --rootless --bundle "$output_bundle"

python3 - "$output_bundle/config.json" <<'PY'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
config = json.loads(path.read_text())
config["process"]["args"] = ["/bin/busybox", "head", "-c", "70000", "/dev/zero"]
config["process"]["terminal"] = False
config["process"]["capabilities"] = {}
config["mounts"] = [
    mount for mount in config["mounts"]
    if mount["destination"] in ("/proc", "/dev")
]
config["linux"]["namespaces"].append({"type": "network"})
path.write_text(json.dumps(config, indent=2))
PY

go build -o agentflow main.go
./agentflow run --bundle "${output_bundle:?请先设置 output_bundle}" --timeout 5s |
    python3 -c 'import json, sys; r = json.load(sys.stdin); print(r["cli_exit_code"], len(r["stdout"]), r["stdout_truncated"])'

