# go-template

A Go service monorepo template: fx wiring, zap logging, stdlib HTTP with Prometheus metrics,
golangci-lint v2 and nilaway, ko images, a Helm chart, and a mise-pinned toolchain that updates
itself weekly.

## Getting started

Create a repository from this template and clone it. From its root, with
[mise](https://mise.jdx.dev), Git, Bash and a C compiler for race tests installed,
replace `github.com/acme/orders` with the new module path and run

```sh
mise trust
mise install --locked
mise exec -- scripts/setup.sh github.com/acme/orders
mise exec -- lefthook install
mise run check
mise run test
mise run build
```

Run `mise run fmt` to fix formatting before committing. The pre-commit hook checks
Go formatting, lint and module tidiness when relevant files are staged. The pre-push
hook runs checks and tests. See [SETUP.md](SETUP.md) for service naming and packaging.

## Tasks

| Command | Does |
|---|---|
| `mise run check` | gofumpt/gci format check, `go fix -diff`, `go vet`, golangci-lint, nilaway, `go mod tidy -diff`, govulncheck, helm lint |
| `mise run test` | `go test -race -shuffle=on -count=1 ./...` |
| `mise run build` | build every `cmd/` into `bin/` |
| `mise run fmt` | format |
| `mise run image` | ko build into the local Docker daemon |

See [AGENTS.md](AGENTS.md) for layout and conventions.
