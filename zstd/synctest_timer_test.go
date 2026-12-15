//go:build go1.25 && !go1.27

// synctest requires synchronous timers even with a pre-1.23 go directive.
//go:debug asynctimerchan=0

package zstd
