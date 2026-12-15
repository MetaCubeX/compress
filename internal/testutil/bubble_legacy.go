//go:build !go1.25

package testutil

import "testing"

// Older Go versions can still exercise the same concurrency and reuse.
func InBubble(t *testing.T, f func(*testing.T)) {
	f(t)
}
