// skeleton:assets
package skeleton_test

import "testing"

func TestAssetIsServed(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	client.Get("/vendor/skeleton/skeleton.css").AssertOK()
}

// skeleton:end
