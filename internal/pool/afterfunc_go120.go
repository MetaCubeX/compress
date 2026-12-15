//go:build !go1.21

package pool

import (
	"context"
	"sync"
)

// Watch cancellation only while GetContext is waiting.
var afterFunc = func(ctx context.Context, f func()) func() bool {
	var once sync.Once
	stop := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			once.Do(func() { go f() })
		case <-stop:
		}
	}()
	return func() bool {
		stopped := false
		once.Do(func() {
			close(stop)
			stopped = true
		})
		return stopped
	}
}
