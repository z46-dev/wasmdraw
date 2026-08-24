//go:build js && wasm

package webgl

func (c *Context) BindFramebuffer(target Enum, framebuffer *Framebuffer) (self *Context) {
	var value any
	var id uint32
	if framebuffer != nil {
		value = framebuffer.value
		id = framebuffer.id
	}

	if !c.recordU32(byte(opBindFramebuffer), uint32(target), id) {
		c.value.Call("bindFramebuffer", target, value)
	}
	self = c
	return
}

func (c *Context) BindRenderbuffer(target Enum, renderbuffer *Renderbuffer) (self *Context) {
	var value any
	var id uint32
	if renderbuffer != nil {
		value = renderbuffer.value
		id = renderbuffer.id
	}

	if !c.recordU32(byte(opBindRenderbuffer), uint32(target), id) {
		c.value.Call("bindRenderbuffer", target, value)
	}
	self = c
	return
}

func (c *Context) CheckFramebufferStatus(target Enum) (status Enum) {
	status = Enum(c.call("checkFramebufferStatus", target).Int())
	return
}

func (c *Context) FramebufferRenderbuffer(target, attachment, renderbufferTarget Enum, renderbuffer *Renderbuffer) (self *Context) {
	var value any
	var id uint32
	if renderbuffer != nil {
		value = renderbuffer.value
		id = renderbuffer.id
	}

	if !c.recordU32(byte(opFramebufferRenderbuffer), uint32(target), uint32(attachment), uint32(renderbufferTarget), id) {
		c.value.Call("framebufferRenderbuffer", target, attachment, renderbufferTarget, value)
	}
	self = c
	return
}

func (c *Context) FramebufferTexture2D(target, attachment, textureTarget Enum, texture *Texture, level int) (self *Context) {
	var value any
	var id uint32
	if texture != nil {
		value = texture.value
		id = texture.id
	}

	if !c.recordU32(byte(opFramebufferTexture2D), uint32(target), uint32(attachment), uint32(textureTarget), id, uint32(level)) {
		c.value.Call("framebufferTexture2D", target, attachment, textureTarget, value, level)
	}
	self = c
	return
}

func (c *Context) RenderbufferStorage(target, internalFormat Enum, width, height int) (self *Context) {
	if !c.recordU32(byte(opRenderbufferStorage), uint32(target), uint32(internalFormat), uint32(width), uint32(height)) {
		c.value.Call("renderbufferStorage", target, internalFormat, width, height)
	}
	self = c
	return
}
