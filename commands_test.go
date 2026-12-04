// skeleton:commands
package skeleton_test

import "testing"

func TestGreetCommandRuns(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	client.Command("skeleton:greet").
		AssertSuccessful().
		AssertOutputContains("Hello from Skeleton")
}

// skeleton:end
