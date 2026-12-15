//go:build !go1.24

package zstd

import "sync"

// Without weak pointers, pool one single-worker codec per active call.
type simpleCache[T any] struct {
	pool sync.Pool
}

func (c *simpleCache[T]) get(create func(int) (*T, error)) (*T, error) {
	if v := c.pool.Get(); v != nil {
		return v.(*T), nil
	}
	return create(1)
}

func (c *simpleCache[T]) put(v *T) {
	c.pool.Put(v)
}
