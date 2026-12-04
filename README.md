# Laravel for Go Package Skeleton

> **Note:** This is a community-maintained package skeleton and is not an official Laravel project.

A starter template for building reusable packages for [Laravel for Go](https://go.laravel.com).

## Requirements

- Go 1.27+
- `go.laravel.com` v0.2

## Getting Started

1. Click **Use this template** on GitHub to create your repository, then clone it locally.
2. Run the configuration tool:

```bash
go run ./configure
```

The interactive prompt asks for your vendor, package name, module path, description, author, and which optional features to keep. It then:

1. Strips unselected feature blocks, files, and directories.
2. Replaces `README.md` with the package README template (`README_PACKAGE.md`).
3. Renames module paths, Go identifiers, environment prefixes, and filenames.
4. Runs `gofmt`, `go mod tidy`, `go vet ./...`, and `go test ./...`.
5. Deletes `configure/` so your repository is ready to commit.

### Non-Interactive Usage (CI / Agents)

Pass `--no-interaction` (or pipe stdin) to skip prompts:

```bash
go run ./configure \
  --vendor=acme \
  --name=invoice \
  --description="Invoice generation for Laravel for Go" \
  --author="Acme Inc." \
  --routes --assets --commands \
  --no-interaction
```

## Configure Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--vendor` | *(required)* | GitHub username or organization |
| `--name` | *(required)* | Package name (lowercase Go identifier, e.g. `invoice`) |
| `--module` | `github.com/<vendor>/<name>` | Go module path |
| `--description` | `""` | Short package description |
| `--author` | `<vendor>` | Author name for `LICENSE.md` |
| `--no-interaction` | `false` | Fail instead of prompting for missing values |
| `--routes` | all on if none set | Include web route (`routes.go`; automatically enables `--views`) |
| `--views` | all on if none set | Include embedded HTML templates (`views.go`, `resources/views/`) |
| `--assets` | all on if none set | Include embedded static assets (`assets.go`, `public/`) |
| `--migrations` | all on if none set | Include database migrations (`database/migrations/`) |
| `--commands` | all on if none set | Include console command (`commands.go`) |

If none of the feature flags (`--routes`, `--views`, `--assets`, `--migrations`, `--commands`) are passed, all features are enabled.

## What's Included

- GitHub Actions (`.github/workflows/tests.yml`): `gofmt`, `go vet`, `staticcheck`, and `go test -race`. In this template repository it also configures a package with every feature and runs the same checks on it; `configure` removes that step.
- Dependabot for Go modules and GitHub Actions.
- `AGENTS.md` (and `CLAUDE.md`, which imports it) with notes for coding agents.
- `CHANGELOG.md` with an "Unreleased" section.

## Workbench

`workbench/main.go` boots a minimal Laravel for Go application with this package registered so you can try routes, assets, and commands locally:

```bash
go run ./workbench serve
go run ./workbench skeleton:greet
go run ./workbench route:list
```

## Testing

```bash
go test -race ./...
```

## License

MIT — see [LICENSE.md](LICENSE.md).
