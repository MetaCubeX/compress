//go:build go1.25

package testutil

import (
	"testing"
	"testing/synctest"
)

// InBubble runs f in a synctest bubble when available.
func InBubble(t *testing.T, f func(*testing.T)) {
	synctest.Test(t, f)
}
