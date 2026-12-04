// Package skeleton :package_description
package skeleton

import (
	"context"

	laravel "go.laravel.com"

	// skeleton:migrations
	"github.com/1batu/laravel-go-package-skeleton/database/migrations"
	// skeleton:end
)

// Skeleton is the package value installed in laravel.Options.Packages.
type Skeleton struct {
	cfg Config
}

// New returns the package.
func New() *Skeleton {
	return &Skeleton{}
}

// From returns the Skeleton installed on ctx's application.
func From(ctx context.Context) *Skeleton {
	return laravel.ServicesOf[*Skeleton](ctx)
}

// Register installs the package in an application.
func (p *Skeleton) Register(app *laravel.Registrar) error {
	cfg, err := loadConfig(app.Env())
	if err != nil {
		return err
	}
	p.cfg = cfg

	app.Services(p)

	// skeleton:views
	if err := p.registerViews(app); err != nil {
		return err
	}
	// skeleton:end

	// skeleton:assets
	if err := p.registerAssets(app); err != nil {
		return err
	}
	// skeleton:end

	// skeleton:routes
	p.registerRoutes(app)
	// skeleton:end

	// skeleton:migrations
	app.Migrations(migrations.All...)
	// skeleton:end

	// skeleton:commands
	p.registerCommands(app)
	// skeleton:end

	return nil
}
