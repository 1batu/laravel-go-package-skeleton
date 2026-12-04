package main

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"

	skeleton "github.com/1batu/laravel-go-package-skeleton"
)

func main() {
	laravel.Run(laravel.Options{
		Configure: func(cfg *config.Config, _ *config.Env) {
			// workbench only: generate an ephemeral key when no .env is present.
			if cfg.App.Key == "" {
				cfg.App.Key = crypt.GenerateKey(crypt.AES256CBC)
			}
		},
		Packages: []laravel.Package{skeleton.New()},
	})
}
