// skeleton:commands
package skeleton

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

func (p *Skeleton) registerCommands(app *laravel.Registrar) {
	app.Commands(&GreetCommand{skeleton: p})
}

// GreetCommand prints the package's configured greeting.
type GreetCommand struct {
	skeleton *Skeleton
}

// Name returns the command name.
func (*GreetCommand) Name() string { return "skeleton:greet" }

// Description returns the command description.
func (*GreetCommand) Description() string { return "Print the skeleton package greeting" }

// Run executes the command.
func (g *GreetCommand) Run(_ context.Context, c *console.Console) error {
	c.Line(g.skeleton.cfg.Greeting)

	return nil
}

// skeleton:end
