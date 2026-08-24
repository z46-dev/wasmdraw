//go:build js && wasm

package webgl2

import "syscall/js"

const (
	opBindVertexArray byte = 71 + iota
	opVertexAttribDivisor
	opDrawArraysInstanced
	opDrawElementsInstanced
)

func (c *Context) CreateVertexArray() (array *VertexArray) {
	var value js.Value = c.bridge.Call("createVertexArray")
	if !value.IsNull() {
		array = &VertexArray{value: value, id: c.bridge.RegisterResource(value)}
	}

	return
}

func (c *Context) DeleteVertexArray(array *VertexArray) {
	if array != nil {
		c.bridge.Call("deleteVertexArray", array.value)
		c.bridge.DeleteResource(array.id)
		array.value = js.Null()
	}
}

func (c *Context) BindVertexArray(array *VertexArray) (self *Context) {
	var value any
	var id uint32
	if array != nil {
		value, id = array.value, array.id
	}

	if !c.bridge.RecordU32(byte(opBindVertexArray), id) {
		c.bridge.Direct("bindVertexArray", value)
	}

	self = c
	return
}

func (c *Context) IsVertexArray(array *VertexArray) (valid bool) {
	valid = array != nil && c.bridge.Call("isVertexArray", array.value).Bool()
	return
}

func (c *Context) VertexAttribDivisor(index, divisor uint32) (self *Context) {
	if !c.bridge.RecordU32(byte(opVertexAttribDivisor), index, divisor) {
		c.bridge.Direct("vertexAttribDivisor", index, divisor)
	}

	self = c
	return
}

func (c *Context) DrawArraysInstanced(mode Enum, first, count, instanceCount int) (self *Context) {
	if !c.bridge.RecordU32(byte(opDrawArraysInstanced), uint32(mode), uint32(first), uint32(count), uint32(instanceCount)) {
		c.bridge.Direct("drawArraysInstanced", mode, first, count, instanceCount)
	}

	self = c
	return
}

func (c *Context) DrawElementsInstanced(mode Enum, count int, valueType Enum, offset Offset, instanceCount int) (self *Context) {
	if !c.bridge.RecordU32(byte(opDrawElementsInstanced), uint32(mode), uint32(count), uint32(valueType), uint32(offset), uint32(instanceCount)) {
		c.bridge.Direct("drawElementsInstanced", mode, count, valueType, offset, instanceCount)
	}

	self = c
	return
}

func (c *Context) CreateTransformFeedback() (feedback *TransformFeedback) {
	var value js.Value = c.bridge.Call("createTransformFeedback")
	if !value.IsNull() {
		feedback = &TransformFeedback{value: value, id: c.bridge.RegisterResource(value)}
	}

	return
}

func (c *Context) DeleteTransformFeedback(feedback *TransformFeedback) {
	if feedback != nil {
		c.bridge.Call("deleteTransformFeedback", feedback.value)
		c.bridge.DeleteResource(feedback.id)
		feedback.value = js.Null()
	}
}

func (c *Context) BindTransformFeedback(target Enum, feedback *TransformFeedback) (self *Context) {
	var value any
	if feedback != nil {
		value = feedback.value
	}

	c.bridge.Call("bindTransformFeedback", target, value)
	self = c
	return
}

func (c *Context) BeginTransformFeedback(mode Enum) (self *Context) {
	c.bridge.Call("beginTransformFeedback", mode)
	self = c
	return
}

func (c *Context) EndTransformFeedback() (self *Context) {
	c.bridge.Call("endTransformFeedback")
	self = c
	return
}

func (c *Context) PauseTransformFeedback() (self *Context) {
	c.bridge.Call("pauseTransformFeedback")
	self = c
	return
}

func (c *Context) ResumeTransformFeedback() (self *Context) {
	c.bridge.Call("resumeTransformFeedback")
	self = c
	return
}

func (c *Context) TransformFeedbackVaryings(program *Program, varyings []string, bufferMode Enum) (self *Context) {
	var values js.Value = js.Global().Get("Array").New(len(varyings))
	for index, varying := range varyings {
		values.SetIndex(index, varying)
	}

	c.bridge.Call("transformFeedbackVaryings", program.Value(), values, bufferMode)
	self = c
	return
}

func (c *Context) CreateQuery() (query *Query) {
	var value js.Value = c.bridge.Call("createQuery")
	if !value.IsNull() {
		query = &Query{value: value, id: c.bridge.RegisterResource(value)}
	}

	return
}

func (c *Context) DeleteQuery(query *Query) {
	if query != nil {
		c.bridge.Call("deleteQuery", query.value)
		c.bridge.DeleteResource(query.id)
		query.value = js.Null()
	}
}

func (c *Context) BeginQuery(target Enum, query *Query) (self *Context) {
	c.bridge.Call("beginQuery", target, query.value)
	self = c
	return
}

func (c *Context) EndQuery(target Enum) (self *Context) {
	c.bridge.Call("endQuery", target)
	self = c
	return
}

func (c *Context) GetQuery(target, name Enum) (value js.Value) {
	value = c.bridge.Call("getQuery", target, name)
	return
}

func (c *Context) GetQueryParameter(query *Query, name Enum) (value js.Value) {
	value = c.bridge.Call("getQueryParameter", query.value, name)
	return
}

func (c *Context) CreateSampler() (sampler *Sampler) {
	var value js.Value = c.bridge.Call("createSampler")
	if !value.IsNull() {
		sampler = &Sampler{value: value, id: c.bridge.RegisterResource(value)}
	}

	return
}

func (c *Context) DeleteSampler(sampler *Sampler) {
	if sampler != nil {
		c.bridge.Call("deleteSampler", sampler.value)
		c.bridge.DeleteResource(sampler.id)
		sampler.value = js.Null()
	}
}

func (c *Context) BindSampler(unit int, sampler *Sampler) (self *Context) {
	var value any
	if sampler != nil {
		value = sampler.value
	}

	c.bridge.Call("bindSampler", unit, value)
	self = c
	return
}

func (c *Context) SamplerParameteri(sampler *Sampler, name Enum, value int) (self *Context) {
	c.bridge.Call("samplerParameteri", sampler.value, name, value)
	self = c
	return
}

func (c *Context) SamplerParameterf(sampler *Sampler, name Enum, value float64) (self *Context) {
	c.bridge.Call("samplerParameterf", sampler.value, name, value)
	self = c
	return
}

func (c *Context) GetSamplerParameter(sampler *Sampler, name Enum) (value js.Value) {
	value = c.bridge.Call("getSamplerParameter", sampler.value, name)
	return
}

func (c *Context) BindBufferBase(target Enum, index uint32, buffer *Buffer) (self *Context) {
	var value any
	if buffer != nil {
		value = buffer.Value()
	}

	c.bridge.Call("bindBufferBase", target, index, value)
	self = c
	return
}

func (c *Context) BindBufferRange(target Enum, index uint32, buffer *Buffer, offset, size int) (self *Context) {
	var value any
	if buffer != nil {
		value = buffer.Value()
	}

	c.bridge.Call("bindBufferRange", target, index, value, offset, size)
	self = c
	return
}

func (c *Context) GetUniformBlockIndex(program *Program, name string) (index uint32) {
	index = uint32(c.bridge.Call("getUniformBlockIndex", program.Value(), name).Int())
	return
}

func (c *Context) UniformBlockBinding(program *Program, index, binding uint32) (self *Context) {
	c.bridge.Call("uniformBlockBinding", program.Value(), index, binding)
	self = c
	return
}

func (c *Context) DrawBuffers(buffers []Enum) (self *Context) {
	var values js.Value = js.Global().Get("Array").New(len(buffers))
	for index, buffer := range buffers {
		values.SetIndex(index, buffer)
	}

	c.bridge.Call("drawBuffers", values)
	self = c
	return
}

func (c *Context) ReadBuffer(source Enum) (self *Context) {
	c.bridge.Call("readBuffer", source)
	self = c
	return
}

func (c *Context) BlitFramebuffer(sourceX0, sourceY0, sourceX1, sourceY1, destinationX0, destinationY0, destinationX1, destinationY1 int, mask Bitfield, filter Enum) (self *Context) {
	c.bridge.Call("blitFramebuffer", sourceX0, sourceY0, sourceX1, sourceY1, destinationX0, destinationY0, destinationX1, destinationY1, mask, filter)
	self = c
	return
}

func (c *Context) TexStorage2D(target Enum, levels int, internalFormat Enum, width, height int) (self *Context) {
	c.bridge.Call("texStorage2D", target, levels, internalFormat, width, height)
	self = c
	return
}

func (c *Context) TexStorage3D(target Enum, levels int, internalFormat Enum, width, height, depth int) (self *Context) {
	c.bridge.Call("texStorage3D", target, levels, internalFormat, width, height, depth)
	self = c
	return
}

func (c *Context) FenceSync(condition Enum, flags Bitfield) (sync *Sync) {
	var value js.Value = c.bridge.Call("fenceSync", condition, flags)
	if !value.IsNull() {
		sync = &Sync{value: value}
	}

	return
}

func (c *Context) DeleteSync(sync *Sync) {
	if sync != nil {
		c.bridge.Call("deleteSync", sync.value)
		sync.value = js.Null()
	}
}

func (c *Context) ClientWaitSync(sync *Sync, flags Bitfield, timeout float64) (status Enum) {
	status = c.bridge.Call("clientWaitSync", sync.value, flags, timeout).Int()
	return
}

func (c *Context) WaitSync(sync *Sync, flags Bitfield, timeout float64) (self *Context) {
	c.bridge.Call("waitSync", sync.value, flags, timeout)
	self = c
	return
}

func (c *Context) IsQuery(query *Query) (valid bool) {
	valid = query != nil && c.bridge.Call("isQuery", query.value).Bool()
	return
}

func (c *Context) IsSampler(sampler *Sampler) (valid bool) {
	valid = sampler != nil && c.bridge.Call("isSampler", sampler.value).Bool()
	return
}

func (c *Context) IsSync(sync *Sync) (valid bool) {
	valid = sync != nil && c.bridge.Call("isSync", sync.value).Bool()
	return
}

func (c *Context) GetSyncParameter(sync *Sync, name Enum) (value js.Value) {
	value = c.bridge.Call("getSyncParameter", sync.value, name)
	return
}

func (c *Context) IsTransformFeedback(feedback *TransformFeedback) (valid bool) {
	valid = feedback != nil && c.bridge.Call("isTransformFeedback", feedback.value).Bool()
	return
}
