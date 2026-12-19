#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
unset PYTHONOPTIMIZE
go build -o agentflow .

python3 test/cli_test.py
python3 test/runtime_test.py

# 保留各版本中已有的集成用例，避免维护两份相同的测试。
for suite in \
    script/v0.2/resources_test.sh \
    script/v0.3/security_test.sh \
    script/v0.3/sccomp_test.sh \
    script/v0.3/paths_test.sh
do
    echo "=== $suite ==="
    bash "$suite"
done

echo "AgentFlow集成测试全部通过"
