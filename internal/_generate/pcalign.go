// Go's amd64 assembler supports PCALIGN starting with Go 1.22.
// Keep avo's alignment checks and guard the directives after lowering,
// so older assemblers can use the same code and arm64 is unchanged.
package main

import (
	"bytes"
	"log"
	"os"
)

func main() {
	path := os.Args[1]
	src, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var out bytes.Buffer
	for _, line := range bytes.SplitAfter(src, []byte("\n")) {
		if bytes.HasPrefix(line, []byte("//go:build ")) {
			out.Write(line)
			out.WriteString("\n#include \"go_asm.h\"\n")
			continue
		}
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("PCALIGN ")) {
			out.WriteString("#ifdef const_hasPCALIGN\n")
			out.Write(line)
			out.WriteString("#endif\n")
			continue
		}
		out.Write(line)
	}
	if err := os.WriteFile(path, out.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}
}
