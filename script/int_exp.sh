demo="$PWD/tmp/timeout-demo.czEQsn"

go build -o agentflow main.go
runs=$(mktemp -d)

TMPDIR="$runs" ./agentflow run --bundle "${demo:?请先设置 demo}/bundle" --timeout 30s &
pid=$!
sleep 1
kill -INT "$pid"

code=0
wait "$pid" || code=$?
echo "$code"
ls -A "$runs"