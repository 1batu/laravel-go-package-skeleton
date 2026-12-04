# Skeleton

:package_description

## Installation

```bash
go get github.com/1batu/laravel-go-package-skeleton
```

Register the package in your application's `bootstrap/app.go`:

```go
import (
	laravel "go.laravel.com"
	skeleton "github.com/1batu/laravel-go-package-skeleton"
)

func Application() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			skeleton.New(),
		},
	}
}
```

## Configuration

Configure the package using environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `SKELETON_GREETING` | `Hello from Skeleton` | Greeting message displayed by the package |
<!-- skeleton:routes -->
| `SKELETON_PATH` | `/skeleton` | URL path for the package page (must start with `/`) |
<!-- skeleton:end -->

<!-- skeleton:commands -->
## Commands

```bash
go run . skeleton:greet
```
<!-- skeleton:end -->

## Workbench

Run the local workbench application to preview the package during development:

```bash
go run ./workbench serve
```

## Testing

```bash
go test -race ./...
```

## License

MIT — see [LICENSE.md](LICENSE.md).
