#!/usr/bin/env bash
# Rename the module path after creating a repository from this template.
# Usage: scripts/setup.sh github.com/<owner>/<repo>
set -euo pipefail

old_module=$(go list -m)
new_module=${1:?usage: scripts/setup.sh <new module path>}

if [[ "$new_module" == "$old_module" ]]; then
  echo "module is already $new_module" >&2
  exit 0
fi

go mod edit -module "$new_module"
# A fresh git init has no tracked files yet. Include untracked sources too.
in_place=(-i)
if [[ $OSTYPE == darwin* ]]; then
  in_place=(-i '')
fi
git ls-files --cached --others --exclude-standard -z '*.go' |
  xargs -0 sed "${in_place[@]}" "s|\"${old_module//./[.]}/|\"${new_module}/|g"
go build ./...
echo "Module renamed to $new_module. See SETUP.md for the remaining steps."
