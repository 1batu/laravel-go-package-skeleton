package skeleton

import (
	// skeleton:routes
	"fmt"
	"strings"
	// skeleton:end

	"go.laravel.com/config"
)

// Config holds the package settings read from the environment.
type Config struct {
	// Greeting is the message shown by the package's page and command.
	// SKELETON_GREETING sets it; defaults to "Hello from Skeleton".
	Greeting string
	// skeleton:routes
	// Path is the URL path for the package's page route.
	// SKELETON_PATH sets it; defaults to "/skeleton" and must start with "/".
	Path string
	// skeleton:end
}

func loadConfig(env *config.Env) (Config, error) {
	cfg := Config{
		Greeting: env.String("SKELETON_GREETING", "Hello from Skeleton"),
		// skeleton:routes
		Path: env.String("SKELETON_PATH", "/skeleton"),
		// skeleton:end
	}
	// skeleton:routes
	if !strings.HasPrefix(cfg.Path, "/") {
		return Config{}, fmt.Errorf("SKELETON_PATH must start with /, got %q", cfg.Path)
	}
	// skeleton:end

	return cfg, nil
}
