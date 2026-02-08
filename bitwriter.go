package nativewebp

import (
	"io"
)

type bitWriter struct {
	b             []byte
	Buffer        io.Writer
	BitBuffer     uint64
	BitBufferSize int
}

func newBitWriter(w io.Writer) *bitWriter {
	return &bitWriter{
		b:      make([]byte, 1),
		Buffer: w,
	}
}

func (w *bitWriter) writeBits(value uint64, n int) {
	if n < 0 || n > 64 {
		panic("Invalid bit count: must be between 1 and 64")
	}

	if value >= (1 << n) {
		panic("too many bits for the given value")
	}

	w.BitBuffer |= (value << w.BitBufferSize)
	w.BitBufferSize += n
	w.writeThrough()
}

func (w *bitWriter) writeBytes(values []byte) {
	for _, v := range values {
		w.writeBits(uint64(v), 8)
	}
}

func (w *bitWriter) writeCode(code huffmanCode) {
	if code.Depth <= 0 {
		return
	}

	value := uint64(code.Bits)
	reversed := uint64(0)
	for i := 0; i < code.Depth; i++ {
		reversed = (reversed << 1) | (value & 1)
		value >>= 1
	}

	w.writeBits(reversed, code.Depth)
}

func (w *bitWriter) alignByte() {
	w.BitBufferSize = (w.BitBufferSize + 7) &^ 7
	w.writeThrough()
}

func (w *bitWriter) writeThrough() {
	for w.BitBufferSize >= 8 {
		w.b[0] = byte(w.BitBuffer & 0xFF)
		w.Buffer.Write(w.b)
		w.BitBuffer >>= 8
		w.BitBufferSize -= 8
	}
}
