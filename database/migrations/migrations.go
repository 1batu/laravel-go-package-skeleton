// skeleton:migrations
// Package migrations defines the database migrations shipped by the skeleton package.
package migrations

import "go.laravel.com/db"

// All lists every migration in execution order.
var All = []db.Migration{
	{Name: "2026_01_01_000000_create_skeleton_items_table", Run: createSkeletonItemsTable},
}

// skeleton:end
