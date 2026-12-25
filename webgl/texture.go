//go:build js && wasm

package webgl

import "github.com/z46-dev/wasmdraw"

func (c *Context) BindTexture(target Enum, texture *Texture) (self *Context) {
	var value any
	var id uint32
	if texture != nil {
		value = texture.value
		id = texture.id
	}

	if !c.recordU32(byte(opBindTexture), uint32(target), id) {
		c.value.Call("bindTexture", target, value)
	}
	self = c
	return
}

func (c *Context) TexParameteri(target, name Enum, value int) (self *Context) {
	if !c.recordU32(byte(opTexParameteri), uint32(target), uint32(name), uint32(value)) {
		c.value.Call("texParameteri", target, name, value)
	}
	self = c
	return
}

func (c *Context) TexParameterf(target, name Enum, value float64) (self *Context) {
	if c.recording {
		c.commands.Op(opTexParameterf).U32(uint32(target)).U32(uint32(name)).F32(float32(value))
	} else {
		c.value.Call("texParameterf", target, name, value)
	}
	self = c
	return
}

func (c *Context) GenerateMipmap(target Enum) (self *Context) {
	if !c.recordU32(byte(opGenerateMipmap), uint32(target)) {
		c.value.Call("generateMipmap", target)
	}
	self = c
	return
}

func (c *Context) TexImage2D(target Enum, level int, internalFormat Enum, width, height, border int, format, valueType Enum, pixels []byte) (self *Context) {
	var value any
	if pixels != nil {
		value = jsBytes(pixels)
	}

	c.call("texImage2D", target, level, internalFormat, width, height, border, format, valueType, value)
	self = c
	return
}

func (c *Context) TexImage2DUint16(target Enum, level int, internalFormat Enum, width, height, border int, format, valueType Enum, pixels []uint16) (self *Context) {
	c.call("texImage2D", target, level, internalFormat, width, height, border, format, valueType, uint16Array(pixels))
	self = c
	return
}

func (c *Context) TexImage2DFloat32(target Enum, level int, internalFormat Enum, width, height, border int, format, valueType Enum, pixels []float32) (self *Context) {
	c.call("texImage2D", target, level, internalFormat, width, height, border, format, valueType, float32Array(pixels))
	self = c
	return
}

func (c *Context) TexImage2DSource(target Enum, level int, internalFormat, format, valueType Enum, source wasmdraw.CanvasImageSource) (self *Context) {
	var resource wasmdraw.Source = source.WasmDrawSource()
	if resource.Ready() {
		resource.Prepare()
		c.call("texImage2D", target, level, internalFormat, format, valueType, resource.Value())
	}

	self = c
	return
}

func (c *Context) TexSubImage2D(target Enum, level, xOffset, yOffset, width, height int, format, valueType Enum, pixels []byte) (self *Context) {
	c.call("texSubImage2D", target, level, xOffset, yOffset, width, height, format, valueType, jsBytes(pixels))
	self = c
	return
}

func (c *Context) TexSubImage2DUint16(target Enum, level, xOffset, yOffset, width, height int, format, valueType Enum, pixels []uint16) (self *Context) {
	c.call("texSubImage2D", target, level, xOffset, yOffset, width, height, format, valueType, uint16Array(pixels))
	self = c
	return
}

func (c *Context) TexSubImage2DFloat32(target Enum, level, xOffset, yOffset, width, height int, format, valueType Enum, pixels []float32) (self *Context) {
	c.call("texSubImage2D", target, level, xOffset, yOffset, width, height, format, valueType, float32Array(pixels))
	self = c
	return
}

func (c *Context) TexSubImage2DSource(target Enum, level, xOffset, yOffset int, format, valueType Enum, source wasmdraw.CanvasImageSource) (self *Context) {
	var resource wasmdraw.Source = source.WasmDrawSource()
	if resource.Ready() {
		resource.Prepare()
		c.call("texSubImage2D", target, level, xOffset, yOffset, format, valueType, resource.Value())
	}
	self = c
	return
}

// UpdateGIFTexture binds and uploads a GIF texture only when its displayed frame changes.
func (c *Context) UpdateGIFTexture(texture *Texture, animation *wasmdraw.GIF) (self *Context) {
	if texture == nil || animation == nil {
		self = c
		return
	}

	var source wasmdraw.Source = animation.WasmDrawSource()
	if !source.Ready() {
		self = c
		return
	}
	source.Prepare()
	c.BindTexture(Texture2D, texture)
	if c.gifTextures == nil {
		c.gifTextures = make(map[uint32]gifTextureState)
	}
	var state gifTextureState
	var exists bool
	if state, exists = c.gifTextures[texture.id]; !exists || state.sourceID != source.ID() {
		c.TexParameteri(Texture2D, TextureMinFilter, Linear)
		c.TexParameteri(Texture2D, TextureMagFilter, Linear)
		c.TexParameteri(Texture2D, TextureWrapS, ClampToEdge)
		c.TexParameteri(Texture2D, TextureWrapT, ClampToEdge)
		c.TexImage2DSource(Texture2D, 0, RGBA, RGBA, UnsignedByte, animation)
		c.gifTextures[texture.id] = gifTextureState{sourceID: source.ID(), revision: animation.FrameRevision()}
	} else if state.revision != animation.FrameRevision() {
		c.TexSubImage2DSource(Texture2D, 0, 0, 0, RGBA, UnsignedByte, animation)
		c.gifTextures[texture.id] = gifTextureState{sourceID: source.ID(), revision: animation.FrameRevision()}
	}

	self = c
	return
}
