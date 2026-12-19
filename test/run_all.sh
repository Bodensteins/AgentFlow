#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
unset PYTHONOPTIMIZE
go build -o agentflow .

python3 test/cli_test.py
python3 test/runtime_test.py

for suite in \
    test/resources_test.sh \
    test/security_test.sh \
    test/seccomp_test.sh \
    test/paths_test.sh
do
    echo "=== $suite ==="
    bash "$suite"
done

echo "AgentFlow集成测试全部通过"
