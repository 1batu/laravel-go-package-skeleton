// Package skeleton is a starter Laravel for Go package.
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
func (s *Skeleton) Register(app *laravel.Registrar) error {
	cfg, err := loadConfig(app.Env())
	if err != nil {
		return err
	}
	s.cfg = cfg

	app.Services(s)

	// skeleton:views
	if err := s.registerViews(app); err != nil {
		return err
	}
	// skeleton:end

	// skeleton:assets
	if err := s.registerAssets(app); err != nil {
		return err
	}
	// skeleton:end

	// skeleton:routes
	s.registerRoutes(app)
	// skeleton:end

	// skeleton:migrations
	app.Migrations(migrations.All...)
	// skeleton:end

	// skeleton:commands
	s.registerCommands(app)
	// skeleton:end

	return nil
}
