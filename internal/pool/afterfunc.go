//go:build go1.21

package pool

import "context"

// Replaced in tests.
var afterFunc = context.AfterFunc
