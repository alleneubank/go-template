# go-template

Go service monorepo template: one module, fx wiring, zap logging, stdlib HTTP, Prometheus metrics,
ko images, a Helm chart, and a mise-pinned toolchain.

## Quick Reference

```bash
mise trust
mise install --locked    # install pinned tools (go, golangci-lint, ko, helm, crane, lefthook, jq, ripgrep)
mise exec -- lefthook install  # git hooks
mise run check           # format check, go fix, vet, golangci-lint, nilaway, tidy, govulncheck, helm lint
mise run test            # go test -race -shuffle=on
mise run build           # binaries into bin/
mise run fmt             # gofumpt + gci via golangci-lint
mise run image           # ko build into the local Docker daemon
HTTP_ADDR=:8080 mise exec -- go run ./cmd/example
```

## Project Layout

```
cmd/<binary>/        # main packages; main wires fx modules and nothing else
internal/<package>/  # all non-main code; nothing outside this module imports it
  config/            # typed configuration parsed from the environment at start
  logging/           # zap logger, fx event logging
  httpserver/        # http.Server on the fx lifecycle, Prometheus /metrics, the "routes" group
  health/            # /healthz and /readyz, the "readiness" group
deploy/helm/<chart>/ # one Helm chart per deployable
scripts/setup.sh     # module path rename
```

There is no `pkg/`. Add a second module (`go.work`) only for code versioned separately.

## Conventions

- **Standard library first** where it covers the need: `net/http` with Go 1.22+ patterns,
  `errors.Join`, `sync/atomic` typed values, `testing/synctest` for time-driven code.
- **fx** for wiring. Each package exports a `Module`; handlers join the `routes` group, and
  readiness checks join the `readiness` group. `main` composes modules only.
- **zap** for logging. Use structured fields, never formatted strings.
- **Configuration** comes from the environment, parsed once into a typed struct that reports every
  bad variable at start (`internal/config`).
- **Bounds:** every server, client and loop has a named limit (see the constants in `httpserver`).
- **Tests:** table tests with hand-written fakes and no mocking frameworks. `goleak` runs in
  packages that start goroutines. Tests always run `-race -shuffle=on`.
- **Lint:** golangci-lint v2 (`.golangci.yml`), plus nilaway on non-test code. A `//nolint` needs
  the linter name and a reason.
- **Errors:** wrap with `%w` and context at package boundaries; never discard them.

## Adding a Service

1. `cmd/<name>/main.go` composing the modules it needs.
2. Packages under `internal/`, each with a `Module`.
3. A chart in `deploy/helm/<name>/` (copy `example`) and a build entry in `.ko.yaml`.

## Toolchain

| Tool | Purpose |
|------|---------|
| go | Compiler, tests, `go tool` for govulncheck and nilaway (pinned in `go.mod`) |
| golangci-lint | Linters and formatters (gofumpt, gci) |
| ko | Container images without a Dockerfile; base image pinned by digest |
| helm | Chart lint |
| crane | Base image digest lookup for the weekly update |
| lefthook | Git hooks |
| mise | Pinned, checksum-locked tools and tasks (`mise.toml`, `mise.lock`) |

Weekly, `.github/workflows/update-deps.yml` updates the Go directive, mise pins, Go modules,
Go tools and the base image digest, verifies the result, and commits changes to `main`.
