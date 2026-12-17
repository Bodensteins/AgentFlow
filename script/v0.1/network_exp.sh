set -e

lab=$(mktemp -d)
bundle="$PWD/tmp/oci-demo.4EM8pi/bundle"

cp -a "$bundle" "$lab/host"
cp -a "$bundle" "$lab/isolated"

python3 - "$lab" <<'PY'
import json
import sys
from pathlib import Path

for mode in ("host", "isolated"):
    path = Path(sys.argv[1]) / mode / "config.json"
    config = json.loads(path.read_text())

    config["process"]["args"] = [
        "/bin/busybox",
        "readlink",
        "/proc/self/ns/net"
    ]

    namespaces = config["linux"]["namespaces"]

    if mode == "host":
        config["linux"]["namespaces"] = [
            ns for ns in namespaces
            if ns["type"] != "network"
        ]

    path.write_text(json.dumps(config, indent=2))
PY

go build -o agentflow .

echo "WSL"
readlink /proc/self/ns/net

echo "Host"
./agentflow run --bundle "$lab/host" --timeout 5s

echo "Isolated"
./agentflow run --bundle "$lab/isolated" --timeout 5s