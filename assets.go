// skeleton:assets
package skeleton

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"
)

//go:embed public
var publicFS embed.FS

func (s *Skeleton) registerAssets(app *laravel.Registrar) error {
	files, err := fs.Sub(publicFS, "public")
	if err != nil {
		return err
	}
	app.Assets("skeleton", files)

	return nil
}

// skeleton:end
