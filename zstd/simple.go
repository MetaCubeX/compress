// Copyright 2025+ Klaus Post. All rights reserved.
// License information can be found in the LICENSE file.

package zstd

import (
	"errors"
	"runtime"
)

var simpleEnc simpleCache[Encoder]
var simpleDec simpleCache[Decoder]

func newSimpleEncoder(concurrency int) (*Encoder, error) {
	return NewWriter(nil, WithEncoderConcurrency(concurrency), WithWindowSize(1<<20), WithLowerEncoderMem(true), WithZeroFrames(true))
}

func newSimpleDecoder(concurrency int) (*Decoder, error) {
	dec, err := NewReader(nil, WithDecoderConcurrency(concurrency), WithDecoderLowmem(true), WithDecoderMaxMemory(1<<30))
	if err == nil {
		runtime.SetFinalizer(dec, func(d *Decoder) { d.Close() })
	}
	return dec, err
}

// EncodeTo appends the encoded data from src to dst.
func EncodeTo(dst []byte, src []byte) []byte {
	enc, err := simpleEnc.get(newSimpleEncoder)
	if err != nil {
		panic("failed to create simple encoder: " + err.Error())
	}
	defer simpleEnc.put(enc)
	return enc.EncodeAll(src, dst)
}

// DecodeTo appends the decoded data from src to dst.
// The maximum decoded size is 1GiB,
// not including what may already be in dst.
func DecodeTo(dst []byte, src []byte) ([]byte, error) {
	dec, err := simpleDec.get(newSimpleDecoder)
	if err != nil {
		return nil, errors.New("failed to create simple decoder: " + err.Error())
	}
	defer simpleDec.put(dec)
	return dec.DecodeAll(src, dst)
}
