// skeleton:migrations
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSkeletonItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "skeleton_items", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
	})
}

// skeleton:end
