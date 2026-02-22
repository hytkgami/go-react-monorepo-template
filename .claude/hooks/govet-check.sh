#!/bin/bash
set -euo pipefail

INPUT=$(cat)
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path')

# Only run on Go files in backend
if [[ "$FILE_PATH" == */backend/* ]] && [[ "$FILE_PATH" =~ \.go$ ]]; then
  cd "$(dirname "$0")/../../backend"
  go vet ./... 2>&1 || true
fi
