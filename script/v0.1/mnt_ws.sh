lab=$(mktemp -d)
bundle="$PWD/tmp/oci-demo.4EM8pi/bundle"
cp -a "${bundle:?请先设置正常用例的 bundle}" "$lab/bundle"
mkdir -p "$lab/workspace" "$lab/bundle/rootfs/work"
printf 'hello from WSL\n' > "$lab/workspace/input.txt"

#lab=/tmp/tmp.4WVQEK6PyF

python3 - "$lab/bundle/config.json" "$lab/workspace" <<'PY'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
config = json.loads(path.read_text())
config["process"]["args"] = [
    "/bin/busybox", "sh", "-c",
    "/bin/busybox cat /work/input.txt && echo changed > /work/input.txt",
]
path.write_text(json.dumps(config, indent=2))
PY

bundle_dir="$lab/bundle"
workspace="$lab/workspace"

go build -o agentflow main.go
./agentflow prepare "$bundle_dir/config.json" "$workspace" \
    --policy "$PWD/policy.json" > "$bundle_dir/config.next.json"
mv "$bundle_dir/config.next.json" "$bundle_dir/config.json"

# 检查 run 即将读取的配置
python3 -c 'import json, sys; c = json.load(open(sys.argv[1])); print([m for m in c["mounts"] if m["destination"] == "/work"])' \
    "$bundle_dir/config.json"

code=0
./agentflow run --bundle "$bundle_dir" --timeout 5s || code=$?
printf 'AgentFlow 退出码=%s\n' "$code"
cat "$workspace/input.txt"

