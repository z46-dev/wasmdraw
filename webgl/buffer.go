//go:build js && wasm

package webgl

import (
	"encoding/binary"
	"math"
	"syscall/js"
)

func jsBytes(data []byte) (value js.Value) {
	value = js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(value, data)
	return
}

func float32Bytes(data []float32) (result []byte) {
	result = make([]byte, len(data)*4)
	for i, value := range data {
		binary.LittleEndian.PutUint32(result[i*4:], math.Float32bits(value))
	}

	return
}

func uint16Bytes(data []uint16) (result []byte) {
	result = make([]byte, len(data)*2)
	for i, value := range data {
		binary.LittleEndian.PutUint16(result[i*2:], value)
	}

	return
}

func int16Bytes(data []int16) (result []byte) {
	result = make([]byte, len(data)*2)
	for i, value := range data {
		binary.LittleEndian.PutUint16(result[i*2:], uint16(value))
	}
	return
}

func uint32Bytes(data []uint32) (result []byte) {
	result = make([]byte, len(data)*4)
	for i, value := range data {
		binary.LittleEndian.PutUint32(result[i*4:], value)
	}
	return
}

func float64Bytes(data []float64) (result []byte) {
	result = make([]byte, len(data)*8)
	for i, value := range data {
		binary.LittleEndian.PutUint64(result[i*8:], math.Float64bits(value))
	}
	return
}

func int32Bytes(data []int32) (result []byte) {
	result = make([]byte, len(data)*4)
	for i, value := range data {
		binary.LittleEndian.PutUint32(result[i*4:], uint32(value))
	}
	return
}

func int32Array(data []int32) (value js.Value) {
	var bytes js.Value = jsBytes(int32Bytes(data))
	value = js.Global().Get("Int32Array").New(bytes.Get("buffer"), bytes.Get("byteOffset"), len(data))
	return
}

func uint16Array(data []uint16) (value js.Value) {
	var bytes js.Value = jsBytes(uint16Bytes(data))
	value = js.Global().Get("Uint16Array").New(bytes.Get("buffer"), bytes.Get("byteOffset"), len(data))
	return
}

func uint32Array(data []uint32) (value js.Value) {
	var bytes js.Value = jsBytes(uint32Bytes(data))
	value = js.Global().Get("Uint32Array").New(bytes.Get("buffer"), bytes.Get("byteOffset"), len(data))
	return
}

func (c *Context) BindBuffer(target Enum, buffer *Buffer) (self *Context) {
	var value any
	var id uint32
	if buffer != nil {
		value = buffer.value
		id = buffer.id
	}

	if !c.recordU32(byte(opBindBuffer), uint32(target), id) {
		c.value.Call("bindBuffer", target, value)
	}
	self = c
	return
}

func (c *Context) BufferData(target Enum, data []byte, usage Enum) (self *Context) {
	c.call("bufferData", target, jsBytes(data), usage)
	self = c
	return
}

func (c *Context) BufferDataFloat32(target Enum, data []float32, usage Enum) (self *Context) {
	c.BufferData(target, float32Bytes(data), usage)
	self = c
	return
}

func (c *Context) BufferDataUint16(target Enum, data []uint16, usage Enum) (self *Context) {
	c.BufferData(target, uint16Bytes(data), usage)
	self = c
	return
}

func (c *Context) BufferDataInt16(target Enum, data []int16, usage Enum) (self *Context) {
	c.BufferData(target, int16Bytes(data), usage)
	self = c
	return
}

func (c *Context) BufferDataInt32(target Enum, data []int32, usage Enum) (self *Context) {
	c.BufferData(target, int32Bytes(data), usage)
	self = c
	return
}

func (c *Context) BufferDataUint32(target Enum, data []uint32, usage Enum) (self *Context) {
	c.BufferData(target, uint32Bytes(data), usage)
	self = c
	return
}

func (c *Context) BufferDataFloat64(target Enum, data []float64, usage Enum) (self *Context) {
	c.BufferData(target, float64Bytes(data), usage)
	self = c
	return
}

func (c *Context) BufferDataSize(target Enum, size Size, usage Enum) (self *Context) {
	c.call("bufferData", target, size, usage)
	self = c
	return
}

func (c *Context) BufferSubData(target Enum, offset Offset, data []byte) (self *Context) {
	c.call("bufferSubData", target, offset, jsBytes(data))
	self = c
	return
}

func (c *Context) BufferSubDataFloat32(target Enum, offset Offset, data []float32) (self *Context) {
	c.BufferSubData(target, offset, float32Bytes(data))
	self = c
	return
}

func (c *Context) BufferSubDataUint16(target Enum, offset Offset, data []uint16) (self *Context) {
	c.BufferSubData(target, offset, uint16Bytes(data))
	self = c
	return
}

func (c *Context) BufferSubDataInt16(target Enum, offset Offset, data []int16) (self *Context) {
	c.BufferSubData(target, offset, int16Bytes(data))
	self = c
	return
}

func (c *Context) BufferSubDataInt32(target Enum, offset Offset, data []int32) (self *Context) {
	c.BufferSubData(target, offset, int32Bytes(data))
	self = c
	return
}

func (c *Context) BufferSubDataUint32(target Enum, offset Offset, data []uint32) (self *Context) {
	c.BufferSubData(target, offset, uint32Bytes(data))
	self = c
	return
}

func (c *Context) BufferSubDataFloat64(target Enum, offset Offset, data []float64) (self *Context) {
	c.BufferSubData(target, offset, float64Bytes(data))
	self = c
	return
}

func (c *Context) EnableVertexAttribArray(index uint32) (self *Context) {
	if !c.recordU32(byte(opEnableVertexAttribArray), index) {
		c.value.Call("enableVertexAttribArray", index)
	}
	self = c
	return
}

func (c *Context) DisableVertexAttribArray(index uint32) (self *Context) {
	if !c.recordU32(byte(opDisableVertexAttribArray), index) {
		c.value.Call("disableVertexAttribArray", index)
	}
	self = c
	return
}

func (c *Context) VertexAttribPointer(index uint32, size int, valueType Enum, normalized bool, stride, offset int) (self *Context) {
	if c.recording {
		c.commands.Op(opVertexAttribPointer).U32(index).U32(uint32(size)).U32(uint32(valueType)).Bool(normalized).U32(uint32(stride)).U32(uint32(offset))
	} else {
		c.value.Call("vertexAttribPointer", index, size, valueType, normalized, stride, offset)
	}
	self = c
	return
}

func (c *Context) VertexAttrib1f(index uint32, x float64) (self *Context) {
	if c.recording {
		c.commands.Op(opVertexAttrib1f).U32(index).F32(float32(x))
	} else {
		c.value.Call("vertexAttrib1f", index, x)
	}
	self = c
	return
}

func (c *Context) VertexAttrib2f(index uint32, x, y float64) (self *Context) {
	if c.recording {
		c.commands.Op(opVertexAttrib2f).U32(index).F32(float32(x), float32(y))
	} else {
		c.value.Call("vertexAttrib2f", index, x, y)
	}
	self = c
	return
}

func (c *Context) VertexAttrib3f(index uint32, x, y, z float64) (self *Context) {
	if c.recording {
		c.commands.Op(opVertexAttrib3f).U32(index).F32(float32(x), float32(y), float32(z))
	} else {
		c.value.Call("vertexAttrib3f", index, x, y, z)
	}
	self = c
	return
}

func (c *Context) VertexAttrib4f(index uint32, x, y, z, w float64) (self *Context) {
	if c.recording {
		c.commands.Op(opVertexAttrib4f).U32(index).F32(float32(x), float32(y), float32(z), float32(w))
	} else {
		c.value.Call("vertexAttrib4f", index, x, y, z, w)
	}
	self = c
	return
}
