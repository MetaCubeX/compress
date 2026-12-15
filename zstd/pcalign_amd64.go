//go:build go1.22 && gc && !noasm

package zstd

// Enable PCALIGN in go_asm.h on assemblers that support it on amd64.
const hasPCALIGN = 1
