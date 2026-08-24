//go:build js && wasm

package webgl

import "syscall/js"

// DrawingBufferSize returns the actual WebGL drawing-buffer dimensions.
func (c *Context) DrawingBufferSize() (width, height int) {
	width = c.value.Get("drawingBufferWidth").Int()
	height = c.value.Get("drawingBufferHeight").Int()
	return
}

func (c *Context) GetContextAttributes() (attributes js.Value) {
	attributes = c.call("getContextAttributes")
	return
}

func (c *Context) GetSupportedExtensions() (extensions []string) {
	var value js.Value = c.call("getSupportedExtensions")
	if value.IsNull() {
		return
	}
	for i := range value.Length() {
		extensions = append(extensions, value.Index(i).String())
	}
	return
}

func activeInfo(value js.Value) (info *ActiveInfo) {
	if !value.IsNull() {
		info = &ActiveInfo{Name: value.Get("name").String(), Size: value.Get("size").Int(), Type: value.Get("type").Int()}
	}
	return
}

func (c *Context) GetActiveAttrib(program *Program, index uint32) (info *ActiveInfo) {
	info = activeInfo(c.call("getActiveAttrib", program.value, index))
	return
}

func (c *Context) GetActiveUniform(program *Program, index uint32) (info *ActiveInfo) {
	info = activeInfo(c.call("getActiveUniform", program.value, index))
	return
}

func (c *Context) GetAttachedShaders(program *Program) (shaders []*Shader) {
	var values js.Value = c.call("getAttachedShaders", program.value)
	if values.IsNull() {
		return
	}
	for i := range values.Length() {
		var value js.Value = values.Index(i)
		shaders = append(shaders, &Shader{value: value, id: c.registerResource(value)})
	}
	return
}

func (c *Context) GetBufferParameter(target, name Enum) (value js.Value) {
	value = c.call("getBufferParameter", target, name)
	return
}

func (c *Context) GetFramebufferAttachmentParameter(target, attachment, name Enum) (value js.Value) {
	value = c.call("getFramebufferAttachmentParameter", target, attachment, name)
	return
}

func (c *Context) GetProgramParameter(program *Program, name Enum) (value js.Value) {
	value = c.call("getProgramParameter", program.value, name)
	return
}

func (c *Context) GetRenderbufferParameter(target, name Enum) (value js.Value) {
	value = c.call("getRenderbufferParameter", target, name)
	return
}

func (c *Context) GetShaderParameter(shader *Shader, name Enum) (value js.Value) {
	value = c.call("getShaderParameter", shader.value, name)
	return
}

func (c *Context) GetShaderPrecisionFormat(shaderType, precisionType Enum) (format *ShaderPrecisionFormat) {
	var value js.Value = c.call("getShaderPrecisionFormat", shaderType, precisionType)
	if !value.IsNull() {
		format = &ShaderPrecisionFormat{RangeMin: value.Get("rangeMin").Int(), RangeMax: value.Get("rangeMax").Int(), Precision: value.Get("precision").Int()}
	}
	return
}

func (c *Context) GetShaderSource(shader *Shader) (source string) {
	source = c.call("getShaderSource", shader.value).String()
	return
}

func (c *Context) GetTexParameter(target, name Enum) (value js.Value) {
	value = c.call("getTexParameter", target, name)
	return
}

func (c *Context) GetUniform(program *Program, location *UniformLocation) (value js.Value) {
	value = c.call("getUniform", program.value, location.value)
	return
}

func (c *Context) GetVertexAttrib(index uint32, name Enum) (value js.Value) {
	value = c.call("getVertexAttrib", index, name)
	return
}

func (c *Context) GetVertexAttribOffset(index uint32, name Enum) (offset int) {
	offset = c.call("getVertexAttribOffset", index, name).Int()
	return
}

func (c *Context) IsBuffer(buffer *Buffer) (valid bool) {
	valid = buffer != nil && c.call("isBuffer", buffer.value).Bool()
	return
}

func (c *Context) IsFramebuffer(framebuffer *Framebuffer) (valid bool) {
	valid = framebuffer != nil && c.call("isFramebuffer", framebuffer.value).Bool()
	return
}

func (c *Context) IsProgram(program *Program) (valid bool) {
	valid = program != nil && c.call("isProgram", program.value).Bool()
	return
}

func (c *Context) IsRenderbuffer(renderbuffer *Renderbuffer) (valid bool) {
	valid = renderbuffer != nil && c.call("isRenderbuffer", renderbuffer.value).Bool()
	return
}

func (c *Context) IsShader(shader *Shader) (valid bool) {
	valid = shader != nil && c.call("isShader", shader.value).Bool()
	return
}

func (c *Context) IsTexture(texture *Texture) (valid bool) {
	valid = texture != nil && c.call("isTexture", texture.value).Bool()
	return
}

func (c *Context) CopyTexImage2D(target Enum, level int, internalFormat Enum, x, y, width, height, border int) (self *Context) {
	c.call("copyTexImage2D", target, level, internalFormat, x, y, width, height, border)
	self = c
	return
}

func (c *Context) CopyTexSubImage2D(target Enum, level, xOffset, yOffset, x, y, width, height int) (self *Context) {
	c.call("copyTexSubImage2D", target, level, xOffset, yOffset, x, y, width, height)
	self = c
	return
}

func (c *Context) CompressedTexImage2D(target Enum, level int, internalFormat Enum, width, height, border int, data []byte) (self *Context) {
	c.call("compressedTexImage2D", target, level, internalFormat, width, height, border, jsBytes(data))
	self = c
	return
}

func (c *Context) CompressedTexSubImage2D(target Enum, level, xOffset, yOffset, width, height int, format Enum, data []byte) (self *Context) {
	c.call("compressedTexSubImage2D", target, level, xOffset, yOffset, width, height, format, jsBytes(data))
	self = c
	return
}

func (c *Context) Uniform1iv(location *UniformLocation, values []int32) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform1iv).U32(location.id).U32(uint32(len(values)))
		for _, value := range values {
			c.commands.U32(uint32(value))
		}
	} else {
		c.value.Call("uniform1iv", location.value, int32Array(values))
	}
	self = c
	return
}

func (c *Context) Uniform2iv(location *UniformLocation, values []int32) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform2iv).U32(location.id).U32(uint32(len(values)))
		for _, value := range values {
			c.commands.U32(uint32(value))
		}
	} else {
		c.value.Call("uniform2iv", location.value, int32Array(values))
	}
	self = c
	return
}

func (c *Context) Uniform3iv(location *UniformLocation, values []int32) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform3iv).U32(location.id).U32(uint32(len(values)))
		for _, value := range values {
			c.commands.U32(uint32(value))
		}
	} else {
		c.value.Call("uniform3iv", location.value, int32Array(values))
	}
	self = c
	return
}

func (c *Context) Uniform4iv(location *UniformLocation, values []int32) (self *Context) {
	if c.recording {
		c.commands.Op(opUniform4iv).U32(location.id).U32(uint32(len(values)))
		for _, value := range values {
			c.commands.U32(uint32(value))
		}
	} else {
		c.value.Call("uniform4iv", location.value, int32Array(values))
	}
	self = c
	return
}

func (c *Context) VertexAttrib1fv(index uint32, values []float32) (self *Context) {
	c.call("vertexAttrib1fv", index, float32Array(values))
	self = c
	return
}

func (c *Context) VertexAttrib2fv(index uint32, values []float32) (self *Context) {
	c.call("vertexAttrib2fv", index, float32Array(values))
	self = c
	return
}

func (c *Context) VertexAttrib3fv(index uint32, values []float32) (self *Context) {
	c.call("vertexAttrib3fv", index, float32Array(values))
	self = c
	return
}

func (c *Context) VertexAttrib4fv(index uint32, values []float32) (self *Context) {
	c.call("vertexAttrib4fv", index, float32Array(values))
	self = c
	return
}
