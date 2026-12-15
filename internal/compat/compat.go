// Package compat provides Go 1.20 equivalents of newer builtins and slice operations.
package compat

type integer interface {
	~int | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func Min[T integer](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Max[T integer](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Clear[T any](s []T) {
	var zero T
	for i := range s {
		s[i] = zero
	}
}

// Grow preserves the full backing array, including elements beyond len(s).
func Grow[T any](s []T, n int) []T {
	if n < 0 {
		panic("cannot grow by negative count")
	}
	if extra := n - (cap(s) - len(s)); extra > 0 {
		s = append(s[:cap(s)], make([]T, extra)...)[:len(s)]
	}
	return s
}

func Clone[T any](s []T) []T {
	if s == nil {
		return nil
	}
	return append([]T{}, s...)
}

func Equal[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}

func Contains[T comparable](s []T, v T) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
