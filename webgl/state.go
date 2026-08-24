//go:build js && wasm

package webgl

func (c *Context) recordU32(op byte, values ...uint32) (recorded bool) {
	if c.recording {
		c.commands.Byte(op)
		for _, value := range values {
			c.commands.U32(value)
		}

		recorded = true
	}

	return
}

func (c *Context) ActiveTexture(texture Enum) (self *Context) {
	if !c.recordU32(byte(opActiveTexture), uint32(texture)) {
		c.value.Call("activeTexture", texture)
	}

	self = c
	return
}

func (c *Context) BlendColor(red, green, blue, alpha float64) (self *Context) {
	if c.recording {
		c.commands.Op(opBlendColor).F32(float32(red), float32(green), float32(blue), float32(alpha))
	} else {
		c.value.Call("blendColor", red, green, blue, alpha)
	}

	self = c
	return
}

func (c *Context) BlendEquation(mode Enum) (self *Context) {
	if !c.recordU32(byte(opBlendEquation), uint32(mode)) {
		c.value.Call("blendEquation", mode)
	}
	self = c
	return
}

func (c *Context) BlendEquationSeparate(rgb, alpha Enum) (self *Context) {
	if !c.recordU32(byte(opBlendEquationSeparate), uint32(rgb), uint32(alpha)) {
		c.value.Call("blendEquationSeparate", rgb, alpha)
	}
	self = c
	return
}

func (c *Context) BlendFunc(source, destination Enum) (self *Context) {
	if !c.recordU32(byte(opBlendFunc), uint32(source), uint32(destination)) {
		c.value.Call("blendFunc", source, destination)
	}
	self = c
	return
}

func (c *Context) BlendFuncSeparate(sourceRGB, destinationRGB, sourceAlpha, destinationAlpha Enum) (self *Context) {
	if !c.recordU32(byte(opBlendFuncSeparate), uint32(sourceRGB), uint32(destinationRGB), uint32(sourceAlpha), uint32(destinationAlpha)) {
		c.value.Call("blendFuncSeparate", sourceRGB, destinationRGB, sourceAlpha, destinationAlpha)
	}
	self = c
	return
}

func (c *Context) Clear(mask Bitfield) (self *Context) {
	if !c.recordU32(byte(opClear), uint32(mask)) {
		c.value.Call("clear", mask)
	}
	self = c
	return
}

func (c *Context) ClearColor(red, green, blue, alpha float64) (self *Context) {
	if c.recording {
		c.commands.Op(opClearColor).F32(float32(red), float32(green), float32(blue), float32(alpha))
	} else {
		c.value.Call("clearColor", red, green, blue, alpha)
	}
	self = c
	return
}

func (c *Context) ClearDepth(depth float64) (self *Context) {
	if c.recording {
		c.commands.Op(opClearDepth).F32(float32(depth))
	} else {
		c.value.Call("clearDepth", depth)
	}
	self = c
	return
}

func (c *Context) ClearStencil(stencil int) (self *Context) {
	if !c.recordU32(byte(opClearStencil), uint32(stencil)) {
		c.value.Call("clearStencil", stencil)
	}
	self = c
	return
}

func (c *Context) ColorMask(red, green, blue, alpha bool) (self *Context) {
	if c.recording {
		c.commands.Op(opColorMask).Bool(red).Bool(green).Bool(blue).Bool(alpha)
	} else {
		c.value.Call("colorMask", red, green, blue, alpha)
	}
	self = c
	return
}

func (c *Context) CullFace(mode Enum) (self *Context) {
	if !c.recordU32(byte(opCullFace), uint32(mode)) {
		c.value.Call("cullFace", mode)
	}
	self = c
	return
}

func (c *Context) DepthFunc(function Enum) (self *Context) {
	if !c.recordU32(byte(opDepthFunc), uint32(function)) {
		c.value.Call("depthFunc", function)
	}
	self = c
	return
}

func (c *Context) DepthMask(flag bool) (self *Context) {
	if c.recording {
		c.commands.Op(opDepthMask).Bool(flag)
	} else {
		c.value.Call("depthMask", flag)
	}
	self = c
	return
}

func (c *Context) DepthRange(near, far float64) (self *Context) {
	if c.recording {
		c.commands.Op(opDepthRange).F32(float32(near), float32(far))
	} else {
		c.value.Call("depthRange", near, far)
	}
	self = c
	return
}

func (c *Context) Enable(capability Enum) (self *Context) {
	if !c.recordU32(byte(opEnable), uint32(capability)) {
		c.value.Call("enable", capability)
	}
	self = c
	return
}

func (c *Context) Disable(capability Enum) (self *Context) {
	if !c.recordU32(byte(opDisable), uint32(capability)) {
		c.value.Call("disable", capability)
	}
	self = c
	return
}

func (c *Context) Finish() (self *Context) {
	c.call("finish")
	self = c
	return
}

func (c *Context) Flush() (self *Context) {
	c.call("flush")
	self = c
	return
}

func (c *Context) FrontFace(mode Enum) (self *Context) {
	if !c.recordU32(byte(opFrontFace), uint32(mode)) {
		c.value.Call("frontFace", mode)
	}
	self = c
	return
}

func (c *Context) GetError() (value Enum) {
	value = Enum(c.call("getError").Int())
	return
}

func (c *Context) Hint(target, mode Enum) (self *Context) {
	if !c.recordU32(byte(opHint), uint32(target), uint32(mode)) {
		c.value.Call("hint", target, mode)
	}
	self = c
	return
}

func (c *Context) LineWidth(width float64) (self *Context) {
	if c.recording {
		c.commands.Op(opLineWidth).F32(float32(width))
	} else {
		c.value.Call("lineWidth", width)
	}
	self = c
	return
}

func (c *Context) PixelStorei(name Enum, value int) (self *Context) {
	if !c.recordU32(byte(opPixelStorei), uint32(name), uint32(value)) {
		c.value.Call("pixelStorei", name, value)
	}
	self = c
	return
}

func (c *Context) PolygonOffset(factor, units float64) (self *Context) {
	if c.recording {
		c.commands.Op(opPolygonOffset).F32(float32(factor), float32(units))
	} else {
		c.value.Call("polygonOffset", factor, units)
	}
	self = c
	return
}

func (c *Context) SampleCoverage(value float64, invert bool) (self *Context) {
	if c.recording {
		c.commands.Op(opSampleCoverage).F32(float32(value)).Bool(invert)
	} else {
		c.value.Call("sampleCoverage", value, invert)
	}
	self = c
	return
}

func (c *Context) Scissor(x, y, width, height int) (self *Context) {
	if !c.recordU32(byte(opScissor), uint32(x), uint32(y), uint32(width), uint32(height)) {
		c.value.Call("scissor", x, y, width, height)
	}
	self = c
	return
}

func (c *Context) Viewport(x, y, width, height int) (self *Context) {
	if !c.recordU32(byte(opViewport), uint32(x), uint32(y), uint32(width), uint32(height)) {
		c.value.Call("viewport", x, y, width, height)
	}
	self = c
	return
}

func (c *Context) DrawArrays(mode Enum, first, count int) (self *Context) {
	if !c.recordU32(byte(opDrawArrays), uint32(mode), uint32(first), uint32(count)) {
		c.value.Call("drawArrays", mode, first, count)
	}
	self = c
	return
}

func (c *Context) DrawElements(mode Enum, count int, valueType Enum, offset Offset) (self *Context) {
	if !c.recordU32(byte(opDrawElements), uint32(mode), uint32(count), uint32(valueType), uint32(offset)) {
		c.value.Call("drawElements", mode, count, valueType, offset)
	}
	self = c
	return
}

func (c *Context) StencilFunc(function Enum, reference int, mask uint32) (self *Context) {
	if !c.recordU32(byte(opStencilFunc), uint32(function), uint32(reference), mask) {
		c.value.Call("stencilFunc", function, reference, mask)
	}
	self = c
	return
}

func (c *Context) StencilFuncSeparate(face, function Enum, reference int, mask uint32) (self *Context) {
	if !c.recordU32(byte(opStencilFuncSeparate), uint32(face), uint32(function), uint32(reference), mask) {
		c.value.Call("stencilFuncSeparate", face, function, reference, mask)
	}
	self = c
	return
}

func (c *Context) StencilMask(mask uint32) (self *Context) {
	if !c.recordU32(byte(opStencilMask), mask) {
		c.value.Call("stencilMask", mask)
	}
	self = c
	return
}

func (c *Context) StencilMaskSeparate(face Enum, mask uint32) (self *Context) {
	if !c.recordU32(byte(opStencilMaskSeparate), uint32(face), mask) {
		c.value.Call("stencilMaskSeparate", face, mask)
	}
	self = c
	return
}

func (c *Context) StencilOp(fail, depthFail, depthPass Enum) (self *Context) {
	if !c.recordU32(byte(opStencilOp), uint32(fail), uint32(depthFail), uint32(depthPass)) {
		c.value.Call("stencilOp", fail, depthFail, depthPass)
	}
	self = c
	return
}

func (c *Context) StencilOpSeparate(face, fail, depthFail, depthPass Enum) (self *Context) {
	if !c.recordU32(byte(opStencilOpSeparate), uint32(face), uint32(fail), uint32(depthFail), uint32(depthPass)) {
		c.value.Call("stencilOpSeparate", face, fail, depthFail, depthPass)
	}
	self = c
	return
}
