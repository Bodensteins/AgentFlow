#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
unset PYTHONOPTIMIZE

go build -o agentflow .
go test ./...

for suite in test/*_test.py; do
    echo "=== $suite ==="
    python3 -Bu "$suite"
done

echo "AgentFlow全部测试通过"
