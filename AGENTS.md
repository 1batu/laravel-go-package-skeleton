# Agent Guide

Notes for coding agents working on this Laravel for Go package.

<!-- skeleton:template -->
## Template repository

This repository is still the package template. Run `go run ./configure --no-interaction --vendor <vendor> --name <name>` once to turn it into a real package; it rewrites names, strips unselected features, and deletes `configure/` and this section.

- Do not run `configure` inside the template checkout you are editing; it rewrites files in place. Copy the repository to a temporary directory first.
- Feature blocks are wrapped in `// skeleton:<feature>` … `// skeleton:end` (`<!-- -->` in Markdown and HTML, `#` in YAML). `skeleton:template` blocks are always removed.
- Configure's integration tests run `go` in subprocesses. Keep their subtests sequential (no `t.Parallel`) and keep the `SKELETON_CONFIGURE_NESTED` guard; without it, the tests recurse and can lock up the machine.
<!-- skeleton:end -->

## Layout

- `package.go`: the package value, `New`, `From`, and `Register(app *laravel.Registrar)`. Everything the package adds to an application is registered here.
- `config.go`: settings read from environment variables with the `SKELETON_` prefix and validated in `Register`, so bad config stops startup.
<!-- skeleton:routes -->
- `routes.go`: web routes registered with `app.Web`.
<!-- skeleton:end -->
<!-- skeleton:views -->
- `views.go`, `resources/views/`: embedded templates, namespaced as `skeleton::`.
<!-- skeleton:end -->
<!-- skeleton:assets -->
- `assets.go`, `public/`: embedded static files served under `/vendor/skeleton/`.
<!-- skeleton:end -->
<!-- skeleton:migrations -->
- `database/migrations/`: migrations registered with `app.Migrations`.
<!-- skeleton:end -->
<!-- skeleton:commands -->
- `commands.go`: console commands registered with `app.Commands`.
<!-- skeleton:end -->
- `workbench/main.go`: a minimal application with the package installed, for trying it locally (`go run ./workbench serve`).

## Checks

Run these before finishing a change; CI runs the same:

```bash
gofmt -l .
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@2026.2.2 ./...
go test -race ./...
```

- Tests use `laraveltest` with the `newApp` helper in `helpers_test.go` (in-memory SQLite, fresh database per test).
- Use the `gofmt` from `$(go env GOROOT)/bin` if the one on `PATH` is older than the Go version in `go.mod`.
- Record user-facing changes under "Unreleased" in `CHANGELOG.md`.
