//go:build js && wasm

package webgl

import (
	"fmt"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/internal/command"
)

const ErrorNoContextFound = "failed to get WebGL context from canvas"

// DefaultOptions returns browser-default WebGL context attributes.
func DefaultOptions() (options *Options) {
	options = &Options{}
	return
}

func (o *Options) WithAlpha(value bool) (self *Options) {
	o.alpha = &value
	self = o
	return
}

func (o *Options) WithAntialias(value bool) (self *Options) {
	o.antialias = &value
	self = o
	return
}

func (o *Options) WithDepth(value bool) (self *Options) {
	o.depth = &value
	self = o
	return
}

func (o *Options) WithFailIfMajorPerformanceCaveat(value bool) (self *Options) {
	o.failIfMajorPerformanceCaveat = &value
	self = o
	return
}

func (o *Options) WithPowerPreference(value string) (self *Options) {
	o.powerPreference = &value
	self = o
	return
}

func (o *Options) WithPremultipliedAlpha(value bool) (self *Options) {
	o.premultipliedAlpha = &value
	self = o
	return
}

func (o *Options) WithPreserveDrawingBuffer(value bool) (self *Options) {
	o.preserveDrawingBuffer = &value
	self = o
	return
}

func (o *Options) WithStencil(value bool) (self *Options) {
	o.stencil = &value
	self = o
	return
}

func (o *Options) WithDesynchronized(value bool) (self *Options) {
	o.desynchronized = &value
	self = o
	return
}

func (o *Options) jsValue() (value js.Value) {
	value = js.Global().Get("Object").New()
	setOptionalBool(value, "alpha", o.alpha)
	setOptionalBool(value, "antialias", o.antialias)
	setOptionalBool(value, "depth", o.depth)
	setOptionalBool(value, "failIfMajorPerformanceCaveat", o.failIfMajorPerformanceCaveat)
	setOptionalBool(value, "premultipliedAlpha", o.premultipliedAlpha)
	setOptionalBool(value, "preserveDrawingBuffer", o.preserveDrawingBuffer)
	setOptionalBool(value, "stencil", o.stencil)
	setOptionalBool(value, "desynchronized", o.desynchronized)

	if o.powerPreference != nil {
		value.Set("powerPreference", *o.powerPreference)
	}

	return
}

func setOptionalBool(object js.Value, name string, value *bool) {
	if value != nil {
		object.Set(name, *value)
	}
}

// GetContext creates a WebGL1 context and starts its frame lifecycle.
func GetContext(canvas *wasmdraw.CanvasElement, options *Options) (context *Context, err error) {
	if context, err = NewContext(canvas, "webgl", options); err == nil {
		return
	}

	context, err = NewContext(canvas, "experimental-webgl", options)
	return
}

// NewContext creates the shared WebGL base using a specific browser context ID.
func NewContext(canvas *wasmdraw.CanvasElement, contextID string, options *Options) (context *Context, err error) {
	if options == nil {
		options = DefaultOptions()
	}

	var value js.Value = canvas.GetContext(contextID, options.jsValue())
	if value.IsNull() || value.IsUndefined() {
		err = fmt.Errorf(ErrorNoContextFound)
		return
	}

	context = &Context{
		canvas:   canvas,
		value:    value,
		executor: newExecutor(value),
		commands: command.New(4096),
		version:  1,
	}
	if contextID == "webgl2" {
		context.version = 2
	}
	context.frameLoop = wasmdraw.NewFrameLoop(canvas, func(dt, width, height float64) {
		if context.OnFrame != nil && !context.IsContextLost() {
			context.recording = true
			context.OnFrame(dt, width, height)
			context.recording = false
			context.submit()
		}
	})
	canvas.AddEventListener(wasmdraw.EventType_WebGLContextLost, func(event js.Value) (result any) {
		event.Call("preventDefault")
		context.recording = false
		context.commands.Reset()
		context.Stop()
		if context.OnContextLost != nil {
			context.OnContextLost()
		}
		return
	})
	canvas.AddEventListener(wasmdraw.EventType_WebGLContextRestored, func(event js.Value) (result any) {
		context.executor = newExecutor(context.value)
		context.jsBuffer = js.Undefined()
		context.nextID = 0
		context.gifTextures = nil
		if context.OnContextRestored != nil {
			context.OnContextRestored()
		}
		context.Start()
		return
	})
	context.frameLoop.Start()
	return
}

// Version reports the WebGL major version represented by this context.
func (c *Context) Version() (version int) {
	version = c.version
	return
}

func (c *Context) submit() {
	var length int = len(c.commands.Bytes)
	if length == 0 {
		return
	}

	if c.jsBuffer.IsUndefined() || c.jsBuffer.Get("length").Int() < length {
		c.jsBuffer = js.Global().Get("Uint8Array").New(length * 2)
	}

	js.CopyBytesToJS(c.jsBuffer, c.commands.Bytes)
	c.executor.Call("execute", c.jsBuffer, length)
	c.commands.Reset()
}

// call synchronizes recorded work before a direct WebGL operation.
func (c *Context) call(method string, arguments ...any) (result js.Value) {
	c.submit()
	result = c.value.Call(method, arguments...)
	return
}

func (c *Context) registerResource(value js.Value) (id uint32) {
	c.nextID++
	id = c.nextID
	c.executor.Call("registerResource", id, value)
	return
}

func (c *Context) Start() (self *Context) {
	c.frameLoop.Start()
	self = c
	return
}

func (c *Context) Stop() (self *Context) {
	c.frameLoop.Stop()
	self = c
	return
}

func (c *Context) Dispose() {
	c.frameLoop.Dispose()
}

func (c *Context) IsContextLost() (lost bool) {
	lost = c.call("isContextLost").Bool()
	return
}

func (c *Context) GetFPS() (fps int) {
	fps = c.frameLoop.GetFPS()
	return
}

func (c *Context) GetMSPerFrame() (mean, minValue, maxValue float64) {
	mean, minValue, maxValue = c.frameLoop.GetMSPerFrame()
	return
}
