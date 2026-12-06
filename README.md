# go-template

A Go service monorepo template: fx wiring, zap logging, stdlib HTTP with Prometheus metrics,
golangci-lint v2 and nilaway, ko images, a Helm chart, and a mise-pinned toolchain that updates
itself weekly.

## Getting started

Create a repository from this template. With [mise](https://mise.jdx.dev) installed:

```sh
mise trust
mise install --locked
scripts/setup.sh github.com/<owner>/<repo>
lefthook install
mise run check
mise run test
```

`setup.sh` renames the module path in `go.mod` and every import. It does not touch this README,
`LICENSE` (which covers the template), the `example` command or chart names. Change those by hand.

## Tasks

| Command | Does |
|---|---|
| `mise run check` | gofumpt/gci format check, `go vet`, golangci-lint, nilaway, `go mod tidy -diff`, govulncheck, helm lint |
| `mise run test` | `go test -race -shuffle=on -count=1 ./...` |
| `mise run build` | build every `cmd/` into `bin/` |
| `mise run fmt` | format |
| `mise run image` | ko build into the local Docker daemon |

See [AGENTS.md](AGENTS.md) for layout and conventions.
