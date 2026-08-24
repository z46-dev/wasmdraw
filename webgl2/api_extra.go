//go:build js && wasm

package webgl2

import "syscall/js"

func (c *Context) DrawRangeElements(mode Enum, start, end uint32, count int, valueType Enum, offset Offset) (self *Context) {
	c.bridge.Call("drawRangeElements", mode, start, end, count, valueType, offset)
	self = c
	return
}

func (c *Context) VertexAttribIPointer(index uint32, size int, valueType Enum, stride, offset int) (self *Context) {
	c.bridge.Call("vertexAttribIPointer", index, size, valueType, stride, offset)
	self = c
	return
}

func (c *Context) Uniform1ui(location *UniformLocation, x uint32) (self *Context) {
	c.bridge.Call("uniform1ui", location.Value(), x)
	self = c
	return
}

func (c *Context) Uniform2ui(location *UniformLocation, x, y uint32) (self *Context) {
	c.bridge.Call("uniform2ui", location.Value(), x, y)
	self = c
	return
}

func (c *Context) Uniform3ui(location *UniformLocation, x, y, z uint32) (self *Context) {
	c.bridge.Call("uniform3ui", location.Value(), x, y, z)
	self = c
	return
}

func (c *Context) Uniform4ui(location *UniformLocation, x, y, z, w uint32) (self *Context) {
	c.bridge.Call("uniform4ui", location.Value(), x, y, z, w)
	self = c
	return
}

func (c *Context) Uniform1uiv(location *UniformLocation, values []uint32) (self *Context) {
	c.bridge.Call("uniform1uiv", location.Value(), c.bridge.Uint32Array(values))
	self = c
	return
}

func (c *Context) Uniform2uiv(location *UniformLocation, values []uint32) (self *Context) {
	c.bridge.Call("uniform2uiv", location.Value(), c.bridge.Uint32Array(values))
	self = c
	return
}

func (c *Context) Uniform3uiv(location *UniformLocation, values []uint32) (self *Context) {
	c.bridge.Call("uniform3uiv", location.Value(), c.bridge.Uint32Array(values))
	self = c
	return
}

func (c *Context) Uniform4uiv(location *UniformLocation, values []uint32) (self *Context) {
	c.bridge.Call("uniform4uiv", location.Value(), c.bridge.Uint32Array(values))
	self = c
	return
}

func (c *Context) UniformMatrix2x3fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	c.bridge.Call("uniformMatrix2x3fv", location.Value(), transpose, c.bridge.Float32Array(values))
	self = c
	return
}

func (c *Context) UniformMatrix3x2fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	c.bridge.Call("uniformMatrix3x2fv", location.Value(), transpose, c.bridge.Float32Array(values))
	self = c
	return
}

func (c *Context) UniformMatrix2x4fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	c.bridge.Call("uniformMatrix2x4fv", location.Value(), transpose, c.bridge.Float32Array(values))
	self = c
	return
}

func (c *Context) UniformMatrix4x2fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	c.bridge.Call("uniformMatrix4x2fv", location.Value(), transpose, c.bridge.Float32Array(values))
	self = c
	return
}

func (c *Context) UniformMatrix3x4fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	c.bridge.Call("uniformMatrix3x4fv", location.Value(), transpose, c.bridge.Float32Array(values))
	self = c
	return
}

func (c *Context) UniformMatrix4x3fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	c.bridge.Call("uniformMatrix4x3fv", location.Value(), transpose, c.bridge.Float32Array(values))
	self = c
	return
}

func (c *Context) CopyBufferSubData(readTarget, writeTarget Enum, readOffset, writeOffset, size int) (self *Context) {
	c.bridge.Call("copyBufferSubData", readTarget, writeTarget, readOffset, writeOffset, size)
	self = c
	return
}

func (c *Context) GetBufferSubData(target Enum, sourceOffset int, destination []byte) (count int) {
	var value js.Value = js.Global().Get("Uint8Array").New(len(destination))
	c.bridge.Call("getBufferSubData", target, sourceOffset, value)
	count = js.CopyBytesToGo(destination, value)
	return
}

func (c *Context) RenderbufferStorageMultisample(target Enum, samples int, internalFormat Enum, width, height int) (self *Context) {
	c.bridge.Call("renderbufferStorageMultisample", target, samples, internalFormat, width, height)
	self = c
	return
}

func (c *Context) FramebufferTextureLayer(target, attachment Enum, texture *Texture, level, layer int) (self *Context) {
	var value any
	if texture != nil {
		value = texture.Value()
	}

	c.bridge.Call("framebufferTextureLayer", target, attachment, value, level, layer)
	self = c
	return
}

func (c *Context) InvalidateFramebuffer(target Enum, attachments []Enum) (self *Context) {
	var values js.Value = js.Global().Get("Array").New(len(attachments))
	for index, attachment := range attachments {
		values.SetIndex(index, attachment)
	}

	c.bridge.Call("invalidateFramebuffer", target, values)
	self = c
	return
}

func (c *Context) InvalidateSubFramebuffer(target Enum, attachments []Enum, x, y, width, height int) (self *Context) {
	var values js.Value = js.Global().Get("Array").New(len(attachments))
	for index, attachment := range attachments {
		values.SetIndex(index, attachment)
	}

	c.bridge.Call("invalidateSubFramebuffer", target, values, x, y, width, height)
	self = c
	return
}

func (c *Context) TexImage3D(target Enum, level int, internalFormat Enum, width, height, depth, border int, format, valueType Enum, pixels []byte) (self *Context) {
	var value any
	if pixels != nil {
		value = c.bridge.Bytes(pixels)
	}

	c.bridge.Call("texImage3D", target, level, internalFormat, width, height, depth, border, format, valueType, value)
	self = c
	return
}

func (c *Context) TexSubImage3D(target Enum, level, xOffset, yOffset, zOffset, width, height, depth int, format, valueType Enum, pixels []byte) (self *Context) {
	c.bridge.Call("texSubImage3D", target, level, xOffset, yOffset, zOffset, width, height, depth, format, valueType, c.bridge.Bytes(pixels))
	self = c
	return
}

func (c *Context) CopyTexSubImage3D(target Enum, level, xOffset, yOffset, zOffset, x, y, width, height int) (self *Context) {
	c.bridge.Call("copyTexSubImage3D", target, level, xOffset, yOffset, zOffset, x, y, width, height)
	self = c
	return
}

func (c *Context) CompressedTexImage3D(target Enum, level int, internalFormat Enum, width, height, depth, border int, data []byte) (self *Context) {
	c.bridge.Call("compressedTexImage3D", target, level, internalFormat, width, height, depth, border, c.bridge.Bytes(data))
	self = c
	return
}

func (c *Context) CompressedTexSubImage3D(target Enum, level, xOffset, yOffset, zOffset, width, height, depth int, format Enum, data []byte) (self *Context) {
	c.bridge.Call("compressedTexSubImage3D", target, level, xOffset, yOffset, zOffset, width, height, depth, format, c.bridge.Bytes(data))
	self = c
	return
}

func (c *Context) ClearBufferfv(buffer Enum, drawBuffer int, values []float32) (self *Context) {
	c.bridge.Call("clearBufferfv", buffer, drawBuffer, c.bridge.Float32Array(values))
	self = c
	return
}

func (c *Context) ClearBufferiv(buffer Enum, drawBuffer int, values []int32) (self *Context) {
	c.bridge.Call("clearBufferiv", buffer, drawBuffer, c.bridge.Int32Array(values))
	self = c
	return
}

func (c *Context) ClearBufferuiv(buffer Enum, drawBuffer int, values []uint32) (self *Context) {
	c.bridge.Call("clearBufferuiv", buffer, drawBuffer, c.bridge.Uint32Array(values))
	self = c
	return
}

func (c *Context) ClearBufferfi(buffer Enum, drawBuffer int, depth float64, stencil int) (self *Context) {
	c.bridge.Call("clearBufferfi", buffer, drawBuffer, depth, stencil)
	self = c
	return
}

func (c *Context) GetUniformIndices(program *Program, names []string) (indices []uint32) {
	var values js.Value = js.Global().Get("Array").New(len(names))
	for index, name := range names {
		values.SetIndex(index, name)
	}

	var result js.Value = c.bridge.Call("getUniformIndices", program.Value(), values)
	for index := range result.Length() {
		indices = append(indices, uint32(result.Index(index).Int()))
	}

	return
}

func (c *Context) GetActiveUniforms(program *Program, indices []uint32, name Enum) (values js.Value) {
	values = c.bridge.Call("getActiveUniforms", program.Value(), c.bridge.Uint32Array(indices), name)
	return
}

func (c *Context) GetActiveUniformBlockParameter(program *Program, index uint32, name Enum) (value js.Value) {
	value = c.bridge.Call("getActiveUniformBlockParameter", program.Value(), index, name)
	return
}

func (c *Context) GetActiveUniformBlockName(program *Program, index uint32) (name string) {
	name = c.bridge.Call("getActiveUniformBlockName", program.Value(), index).String()
	return
}

func (c *Context) GetFragDataLocation(program *Program, name string) (location int) {
	location = c.bridge.Call("getFragDataLocation", program.Value(), name).Int()
	return
}
