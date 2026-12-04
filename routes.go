// skeleton:routes
package skeleton

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func (s *Skeleton) registerRoutes(app *laravel.Registrar) {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Get(s.cfg.Path, s.Show).Name("skeleton.index")
	})
}

// Show renders the package's example page.
func (s *Skeleton) Show(r *web.Request) *web.Response {
	return web.View("skeleton::index", map[string]any{
		"Greeting": s.cfg.Greeting,
	})
}

// skeleton:end
