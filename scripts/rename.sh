#!/bin/bash
set -euo pipefail

# Usage: ./scripts/rename.sh github.com/yourorg/yourproject yourproject
#
# Replaces all template placeholders:
#   - github.com/myorg/myapp → your Go module path
#   - myapp → your project name
#
# Then runs `go mod tidy` and `go tool sqlc generate` to regenerate code.

if [ "$#" -ne 2 ]; then
  echo "Usage: $0 <module-path> <project-name>"
  echo "Example: $0 github.com/yourorg/yourproject yourproject"
  exit 1
fi

MODULE_PATH="$1"
PROJECT_NAME="$2"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "Renaming template placeholders..."
echo "  Module path: github.com/myorg/myapp → $MODULE_PATH"
echo "  Project name: myapp → $PROJECT_NAME"
echo ""

# Replace Go module path in Go files, go.mod, and sqlc.yaml
find "$ROOT_DIR/backend" -type f \( -name "*.go" -o -name "go.mod" -o -name "sqlc.yaml" \) | while read -r file; do
  if grep -q "github.com/myorg/myapp" "$file" 2>/dev/null; then
    sed -i '' "s|github.com/myorg/myapp|$MODULE_PATH|g" "$file"
    echo "  Updated: ${file#$ROOT_DIR/}"
  fi
done

# Replace project name in infrastructure files
for file in "$ROOT_DIR/compose.yml" "$ROOT_DIR/Makefile" "$ROOT_DIR/CLAUDE.md" "$ROOT_DIR/frontend/index.html"; do
  if [ -f "$file" ] && grep -q "myapp" "$file" 2>/dev/null; then
    sed -i '' "s/myapp/$PROJECT_NAME/g" "$file"
    echo "  Updated: ${file#$ROOT_DIR/}"
  fi
done

# Replace in backend config
CONFIG_FILE="$ROOT_DIR/backend/internal/config/config.go"
if [ -f "$CONFIG_FILE" ] && grep -q "myapp" "$CONFIG_FILE" 2>/dev/null; then
  sed -i '' "s/myapp/$PROJECT_NAME/g" "$CONFIG_FILE"
  echo "  Updated: ${CONFIG_FILE#$ROOT_DIR/}"
fi

echo ""
echo "Running go mod tidy..."
cd "$ROOT_DIR/backend" && go mod tidy

echo ""
echo "Regenerating sqlc code..."
cd "$ROOT_DIR/backend" && go tool sqlc generate

echo ""
echo "Done! Template has been renamed to '$PROJECT_NAME'."
echo ""
echo "Next steps:"
echo "  1. make db-up"
echo "  2. make migrate-up"
echo "  3. make dev-backend"
echo "  4. cd frontend && npm install && npm run dev"
