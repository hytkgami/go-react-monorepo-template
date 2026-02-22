#!/bin/bash
set -euo pipefail

INPUT=$(cat)
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path')

# Only run on frontend files with relevant extensions
if [[ "$FILE_PATH" == */frontend/* ]] && [[ "$FILE_PATH" =~ \.(ts|tsx|js|jsx|json)$ ]]; then
  cd "$(dirname "$0")/../../frontend"
  npx biome check --write "$FILE_PATH" 2>&1 || true
fi
