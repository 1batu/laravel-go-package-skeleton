// skeleton:routes
package skeleton_test

import "testing"

func TestRouteRendersView(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	client.Get("/skeleton").
		AssertOK().
		AssertSee("Hello from Skeleton")
}

// skeleton:end
