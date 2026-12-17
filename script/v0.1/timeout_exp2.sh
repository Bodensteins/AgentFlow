go build -o agentflow main.go

bundle="$PWD/tmp/oci-demo.4EM8pi/bundle"
demo="$PWD/tmp/timeout-demo.czEQsn"

./agentflow run --bundle "${bundle:?请先设置 bundle}" --timeout 2s
echo $?

./agentflow run --bundle "${demo:?请先设置 demo}/bundle" --timeout 2s
echo $?
