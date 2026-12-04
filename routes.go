// skeleton:routes
package skeleton

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func (p *Skeleton) registerRoutes(app *laravel.Registrar) {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Get(p.cfg.Path, p.Show).Name("skeleton.index")
	})
}

// Show renders the package's example page.
func (p *Skeleton) Show(r *web.Request) *web.Response {
	return web.View("skeleton::index", map[string]any{
		"Greeting": p.cfg.Greeting,
	})
}

// skeleton:end
