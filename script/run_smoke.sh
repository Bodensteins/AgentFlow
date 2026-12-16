go build -o agentflow main.go
bundle="$PWD/tmp/oci-demo.4EM8pi/bundle"
python3 script/smoke.py "${bundle:?请先设置正常用例的 bundle}"