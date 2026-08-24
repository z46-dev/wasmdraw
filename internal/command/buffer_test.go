package command

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestBufferEncodesAndReusesStorage(t *testing.T) {
	var buffer *Buffer = New(32)
	buffer.Op(7).U32(0x12345678).F32(1.5).F64(-2.25).Bool(true)

	if len(buffer.Bytes) != 18 || buffer.Bytes[0] != 7 {
		t.Fatalf("unexpected command size or opcode: %v", buffer.Bytes)
	}
	if binary.LittleEndian.Uint32(buffer.Bytes[1:5]) != 0x12345678 {
		t.Fatal("uint32 was not encoded little-endian")
	}
	if math.Float32frombits(binary.LittleEndian.Uint32(buffer.Bytes[5:9])) != 1.5 {
		t.Fatal("float32 did not round trip")
	}
	if math.Float64frombits(binary.LittleEndian.Uint64(buffer.Bytes[9:17])) != -2.25 || buffer.Bytes[17] != 1 {
		t.Fatal("float64 or boolean did not round trip")
	}

	var first *byte = &buffer.Bytes[:cap(buffer.Bytes)][0]
	buffer.Reset().U32(1)
	if &buffer.Bytes[:cap(buffer.Bytes)][0] != first {
		t.Fatal("reset allocated new command storage")
	}
}
