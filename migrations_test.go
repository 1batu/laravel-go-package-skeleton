// skeleton:migrations
package skeleton_test

import (
	"testing"

	"go.laravel.com/schema"
)

func TestMigrationCreatesTable(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	exists, err := schema.HasTable(client.Context(), "skeleton_items")
	if err != nil {
		t.Fatalf("schema.HasTable: %v", err)
	}
	if !exists {
		t.Fatal("expected skeleton_items table to exist")
	}
}

// skeleton:end
