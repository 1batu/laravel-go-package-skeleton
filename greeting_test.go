package skeleton

import (
	"testing"

	"go.laravel.com/config"
)

func TestGreetingConfig(t *testing.T) {
	cfg, err := loadConfig(config.NewEnv(nil))
	if err != nil {
		t.Fatalf("loadConfig(default) failed: %v", err)
	}
	if want := "Hello from Skeleton"; cfg.Greeting != want {
		t.Errorf("default Greeting = %q, want %q", cfg.Greeting, want)
	}

	cfg, err = loadConfig(config.NewEnv(map[string]string{"SKELETON_GREETING": "Custom greeting"}))
	if err != nil {
		t.Fatalf("loadConfig(env) failed: %v", err)
	}
	if want := "Custom greeting"; cfg.Greeting != want {
		t.Errorf("env Greeting = %q, want %q", cfg.Greeting, want)
	}
}
