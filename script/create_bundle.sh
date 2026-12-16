lab=$(mktemp -d "$PWD/tmp/oci-demo.XXXXXX")
bundle="$lab/bundle"

mkdir -p "$bundle/rootfs/bin"
cp /bin/busybox "$bundle/rootfs/bin/"
runc spec --rootless --bundle "$bundle"

python3 - "$bundle/config.json" <<'PY'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
config = json.loads(path.read_text())
config["process"]["args"] = ["/bin/busybox", "ls", "/bin"]
config["process"]["terminal"] = False
config["process"]["capabilities"] = {}
config["mounts"] = [
    mount for mount in config["mounts"]
    if mount["destination"] in ("/proc", "/dev")
]
config["linux"]["namespaces"].append({"type": "network"})
path.write_text(json.dumps(config, indent=2))
PY

./agentflow run runc --root "$lab/state" run --bundle "$bundle" learning-hello
echo $?
