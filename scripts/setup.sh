#!/usr/bin/env bash
# Rename the module path after creating a repository from this template.
# Usage: scripts/setup.sh github.com/<owner>/<repo>
set -euo pipefail

old_module=$(go list -m)
new_module=${1:?usage: scripts/setup.sh <new module path>}

if [[ "$new_module" == "$old_module" ]]; then
  echo "module is already $new_module" >&2
  exit 1
fi

go mod edit -module "$new_module"
# Rewrite imports in every tracked Go file; the separator avoids clashing with path slashes.
git ls-files -z '*.go' | xargs -0 sed -i.bak "s|\"${old_module}/|\"${new_module}/|g"
find . -name '*.go.bak' -type f -delete
go build ./...
echo "module renamed: $old_module -> $new_module"
echo "Next: update README.md, replace LICENSE, rename deploy/helm/example and cmd/example as needed, delete SETUP.md."
