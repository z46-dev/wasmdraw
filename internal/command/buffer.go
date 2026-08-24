package command

import (
	"encoding/binary"
	"math"
)

type (
	Op byte

	Buffer struct {
		Bytes []byte
	}
)

// New creates a reusable binary command buffer.
func New(capacity int) (buffer *Buffer) {
	buffer = &Buffer{Bytes: make([]byte, 0, capacity)}
	return
}

func (b *Buffer) Reset() (self *Buffer) {
	b.Bytes = b.Bytes[:0]
	self = b
	return
}

func (b *Buffer) Op(op Op) (self *Buffer) {
	b.Bytes = append(b.Bytes, byte(op))
	self = b
	return
}

func (b *Buffer) Byte(value byte) (self *Buffer) {
	b.Bytes = append(b.Bytes, value)
	self = b
	return
}

func (b *Buffer) U32(value uint32) (self *Buffer) {
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], value)
	b.Bytes = append(b.Bytes, data[:]...)
	self = b
	return
}

func (b *Buffer) F32(values ...float32) (self *Buffer) {
	var data [4]byte
	for _, value := range values {
		binary.LittleEndian.PutUint32(data[:], math.Float32bits(value))
		b.Bytes = append(b.Bytes, data[:]...)
	}
	self = b
	return
}

func (b *Buffer) F64(values ...float64) (self *Buffer) {
	var data [8]byte
	for _, value := range values {
		binary.LittleEndian.PutUint64(data[:], math.Float64bits(value))
		b.Bytes = append(b.Bytes, data[:]...)
	}
	self = b
	return
}

func (b *Buffer) Bool(value bool) (self *Buffer) {
	if value {
		b.Bytes = append(b.Bytes, 1)
	} else {
		b.Bytes = append(b.Bytes, 0)
	}
	self = b
	return
}

func (b *Buffer) String(value string) (self *Buffer) {
	b.U32(uint32(len(value)))
	b.Bytes = append(b.Bytes, value...)
	self = b
	return
}

func (b *Buffer) Raw(value []byte) (self *Buffer) {
	b.Bytes = append(b.Bytes, value...)
	self = b
	return
}
