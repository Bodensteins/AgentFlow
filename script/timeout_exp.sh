bundle="$PWD/oci-demo.4EM8pi/bundle"
demo=$(mktemp -d "$PWD/tmp/timeout-demo.XXXXXX")
cp -a "$bundle" "$demo/bundle"

# sleep 60，超时
python3 - "$demo/bundle/config.json" <<'PY'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
config = json.loads(path.read_text())
config["process"]["args"] = ["/bin/busybox", "sleep", "60"]
path.write_text(json.dumps(config, indent=2))
PY

# 触发超时，查看容器状态
./agentflow run runc --root "$demo/state" run \
    --keep --pid-file "$demo/init.pid" \
    --bundle "$demo/bundle" learning-timeout
echo $?

runc --root "$demo/state" state learning-timeout

# 清理容器后检查容器状态
runc --root "$demo/state" delete --force learning-timeout
runc --root "$demo/state" list
ps -p "$(cat "$demo/init.pid")" -o pid,stat,comm