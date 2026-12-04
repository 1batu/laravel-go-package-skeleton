// skeleton:routes
package skeleton_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"github.com/1batu/laravel-go-package-skeleton"
)

func TestInvalidPathStopsStartup(t *testing.T) {
	t.Parallel()

	_, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Env:      config.NewEnv(map[string]string{"SKELETON_PATH": "skeleton"}),
		Packages: []laravel.Package{skeleton.New()},
	})
	if err == nil || !strings.Contains(err.Error(), "SKELETON_PATH") {
		t.Fatalf("got %v, want an error mentioning SKELETON_PATH", err)
	}
}

// skeleton:end
