# Template setup

Follow [Getting started](README.md#getting-started) first. The setup script renames
the Go module and its imports and builds all packages. It leaves the service named
`example`.

1. With Docker running, use `mise run image` to load the local image. To render
   the chart, supply the repository and digest of a published image with
   `mise exec -- helm template example deploy/helm/example --set image.repository=REGISTRY/REPO --set image.digest=sha256:DIGEST`.
2. To rename the service, move `cmd/example` and `deploy/helm/example`, update
   `Chart.yaml`, the build ID and path in `.ko.yaml`, and the command paths in
   `mise.toml`, `.github/workflows/ci.yml` and `AGENTS.md`.
3. Run `mise run check && mise run test && mise run build && mise run image`.
4. Update the README and license for the project and delete this file.
