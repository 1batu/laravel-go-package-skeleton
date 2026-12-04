// skeleton:views
package skeleton

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"
)

//go:embed resources/views
var viewsFS embed.FS

func (p *Skeleton) registerViews(app *laravel.Registrar) error {
	files, err := fs.Sub(viewsFS, "resources/views")
	if err != nil {
		return err
	}
	app.Views("skeleton", files)

	return nil
}

// skeleton:end
