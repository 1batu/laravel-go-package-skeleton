package skeleton_test

import (
	"testing"

	laravel "go.laravel.com"
	// skeleton:migrations
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	// skeleton:end
	"go.laravel.com/laraveltest"

	"github.com/1batu/laravel-go-package-skeleton"
)

// newApp builds a fresh test application with the package installed.
// skeleton:migrations
// An in-memory SQLite database is migrated for each test.
// skeleton:end
func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	// skeleton:migrations
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}),
		laraveltest.RefreshDatabase,
	}, with...)
	// skeleton:end

	return laraveltest.New(t, laravel.Options{
		// skeleton:migrations
		Drivers: []db.Driver{sqlite.Driver},
		// skeleton:end
		Packages: []laravel.Package{skeleton.New()},
	}, with...)
}
