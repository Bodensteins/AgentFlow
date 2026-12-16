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
        "wget",
        "-Y", "off",
        "-O", "-",
        "http://127.0.0.1:8765/index.html"
    ]

    namespaces = config["linux"]["namespaces"]
    policy = json.loads(Path("policy.json").read_text())
    policy["network"] = mode

    (path.parent / "policy.json").write_text(json.dumps(policy))

    path.write_text(json.dumps(config, indent=2))
PY

go build -o agentflow .

mkdir -p "$lab/workspace"

for mode in host isolated; do
    dir="$lab/$mode"

    mkdir -p "$dir/rootfs/work"

    ./agentflow prepare "$dir/config.json" "$lab/workspace" \
        --policy "$dir/policy.json" > "$dir/config.next.json"

    mv "$dir/config.next.json" "$dir/config.json"
done

echo "WSL"
curl --noproxy "*" -fsS http://127.0.0.1:8765/index.html

echo "Host"
./agentflow run --bundle "$lab/host" --timeout 5s

echo "Isolated"
code=0
./agentflow run --bundle "$lab/isolated" --timeout 5s || code=$?
echo "$code"