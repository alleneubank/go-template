# Template Setup

After creating a repository from this template:

1. `scripts/setup.sh github.com/<owner>/<repo>` renames the module and its imports, then builds.
2. Rename `cmd/example`, `deploy/helm/example` and the `.ko.yaml` build entry to your service.
3. Replace `LICENSE`, update `README.md`.
4. `mise run check && mise run test`.
5. Delete this file.
