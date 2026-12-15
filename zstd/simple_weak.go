//go:build go1.24

package zstd

import (
	"runtime"
	"sync"
	"weak"
)

// A single codec can serve concurrent calls while it remains reachable.
type simpleCache[T any] struct {
	mu  sync.Mutex
	ptr weak.Pointer[T]
}

func (c *simpleCache[T]) get(create func(int) (*T, error)) (*T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v := c.ptr.Value(); v != nil {
		return v, nil
	}
	v, err := create(runtime.NumCPU())
	if err == nil {
		c.ptr = weak.Make(v)
	}
	return v, err
}

func (c *simpleCache[T]) put(*T) {}
