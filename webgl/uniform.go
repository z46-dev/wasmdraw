//go:build js && wasm

package webgl

import "syscall/js"

func float32Array(data []float32) (value js.Value) {
	var bytes js.Value = jsBytes(float32Bytes(data))
	value = js.Global().Get("Float32Array").New(bytes.Get("buffer"), bytes.Get("byteOffset"), len(data))
	return
}

func (c *Context) Uniform1f(location *UniformLocation, x float64) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform1f).U32(location.id).F32(float32(x))
	} else {
		c.value.Call("uniform1f", location.value, x)
	}
	self = c
	return
}

func (c *Context) Uniform2f(location *UniformLocation, x, y float64) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform2f).U32(location.id).F32(float32(x), float32(y))
	} else {
		c.value.Call("uniform2f", location.value, x, y)
	}
	self = c
	return
}

func (c *Context) Uniform3f(location *UniformLocation, x, y, z float64) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform3f).U32(location.id).F32(float32(x), float32(y), float32(z))
	} else {
		c.value.Call("uniform3f", location.value, x, y, z)
	}
	self = c
	return
}

func (c *Context) Uniform4f(location *UniformLocation, x, y, z, w float64) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform4f).U32(location.id).F32(float32(x), float32(y), float32(z), float32(w))
	} else {
		c.value.Call("uniform4f", location.value, x, y, z, w)
	}
	self = c
	return
}

func (c *Context) Uniform1i(location *UniformLocation, x int) (self *Context) {
	if !c.recordU32(byte(opUniform1i), location.id, uint32(x)) {
		c.value.Call("uniform1i", location.value, x)
	}
	self = c
	return
}

func (c *Context) Uniform2i(location *UniformLocation, x, y int) (self *Context) {
	if !c.recordU32(byte(opUniform2i), location.id, uint32(x), uint32(y)) {
		c.value.Call("uniform2i", location.value, x, y)
	}
	self = c
	return
}

func (c *Context) Uniform3i(location *UniformLocation, x, y, z int) (self *Context) {
	if !c.recordU32(byte(opUniform3i), location.id, uint32(x), uint32(y), uint32(z)) {
		c.value.Call("uniform3i", location.value, x, y, z)
	}
	self = c
	return
}

func (c *Context) Uniform4i(location *UniformLocation, x, y, z, w int) (self *Context) {
	if !c.recordU32(byte(opUniform4i), location.id, uint32(x), uint32(y), uint32(z), uint32(w)) {
		c.value.Call("uniform4i", location.value, x, y, z, w)
	}
	self = c
	return
}

func (c *Context) Uniform1fv(location *UniformLocation, values []float32) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform1fv).U32(location.id).U32(uint32(len(values))).F32(values...)
	} else {
		c.value.Call("uniform1fv", location.value, float32Array(values))
	}
	self = c
	return
}

func (c *Context) Uniform2fv(location *UniformLocation, values []float32) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform2fv).U32(location.id).U32(uint32(len(values))).F32(values...)
	} else {
		c.value.Call("uniform2fv", location.value, float32Array(values))
	}
	self = c
	return
}

func (c *Context) Uniform3fv(location *UniformLocation, values []float32) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform3fv).U32(location.id).U32(uint32(len(values))).F32(values...)
	} else {
		c.value.Call("uniform3fv", location.value, float32Array(values))
	}
	self = c
	return
}

func (c *Context) Uniform4fv(location *UniformLocation, values []float32) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform4fv).U32(location.id).U32(uint32(len(values))).F32(values...)
	} else {
		c.value.Call("uniform4fv", location.value, float32Array(values))
	}
	self = c
	return
}

func (c *Context) UniformMatrix2fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	if c.recording && !transpose {
		c.commands.Op(opUniformMatrix2fv).U32(location.id).U32(uint32(len(values))).F32(values...)
	} else {
		c.call("uniformMatrix2fv", location.value, transpose, float32Array(values))
	}
	self = c
	return
}

func (c *Context) UniformMatrix3fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	if c.recording && !transpose {
		c.commands.Op(opUniformMatrix3fv).U32(location.id).U32(uint32(len(values))).F32(values...)
	} else {
		c.call("uniformMatrix3fv", location.value, transpose, float32Array(values))
	}
	self = c
	return
}

func (c *Context) UniformMatrix4fv(location *UniformLocation, transpose bool, values []float32) (self *Context) {
	if c.recording && !transpose {
		c.commands.Op(opUniformMatrix4fv).U32(location.id).U32(uint32(len(values))).F32(values...)
	} else {
		c.call("uniformMatrix4fv", location.value, transpose, float32Array(values))
	}
	self = c
	return
}
