//go:build js && wasm

package webgl

import "syscall/js"

func (c *Context) CreateBuffer() (buffer *Buffer) {
	var value js.Value = c.call("createBuffer")
	if !value.IsNull() {
		buffer = &Buffer{value: value, id: c.registerResource(value)}
	}

	return
}

func (c *Context) CreateFramebuffer() (framebuffer *Framebuffer) {
	var value js.Value = c.call("createFramebuffer")
	if !value.IsNull() {
		framebuffer = &Framebuffer{value: value, id: c.registerResource(value)}
	}

	return
}

func (c *Context) CreateProgram() (program *Program) {
	var value js.Value = c.call("createProgram")
	if !value.IsNull() {
		program = &Program{value: value, id: c.registerResource(value)}
	}

	return
}

func (c *Context) CreateRenderbuffer() (renderbuffer *Renderbuffer) {
	var value js.Value = c.call("createRenderbuffer")
	if !value.IsNull() {
		renderbuffer = &Renderbuffer{value: value, id: c.registerResource(value)}
	}

	return
}

func (c *Context) CreateShader(shaderType Enum) (shader *Shader) {
	var value js.Value = c.call("createShader", shaderType)
	if !value.IsNull() {
		shader = &Shader{value: value, id: c.registerResource(value)}
	}

	return
}

func (c *Context) CreateTexture() (texture *Texture) {
	var value js.Value = c.call("createTexture")
	if !value.IsNull() {
		texture = &Texture{value: value, id: c.registerResource(value)}
	}

	return
}

func (c *Context) DeleteBuffer(buffer *Buffer) {
	if buffer != nil {
		c.call("deleteBuffer", buffer.value)
		c.executor.Call("deleteResource", buffer.id)
		buffer.value = js.Null()
	}
}

func (c *Context) DeleteFramebuffer(framebuffer *Framebuffer) {
	if framebuffer != nil {
		c.call("deleteFramebuffer", framebuffer.value)
		c.executor.Call("deleteResource", framebuffer.id)
		framebuffer.value = js.Null()
	}
}

func (c *Context) DeleteProgram(program *Program) {
	if program != nil {
		c.call("deleteProgram", program.value)
		c.executor.Call("deleteResource", program.id)
		program.value = js.Null()
	}
}

func (c *Context) DeleteRenderbuffer(renderbuffer *Renderbuffer) {
	if renderbuffer != nil {
		c.call("deleteRenderbuffer", renderbuffer.value)
		c.executor.Call("deleteResource", renderbuffer.id)
		renderbuffer.value = js.Null()
	}
}

func (c *Context) DeleteShader(shader *Shader) {
	if shader != nil {
		c.call("deleteShader", shader.value)
		c.executor.Call("deleteResource", shader.id)
		shader.value = js.Null()
	}
}

func (c *Context) DeleteTexture(texture *Texture) {
	if texture != nil {
		c.call("deleteTexture", texture.value)
		c.executor.Call("deleteResource", texture.id)
		texture.value = js.Null()
	}
}
