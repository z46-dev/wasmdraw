//go:build js && wasm

package ctx2d

import (
	"fmt"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d/command"
)

func DefaultOptions() (o *Options) {
	o = &Options{commandCapacity: 64 * 1024}
	return
}

func (o *Options) WithCommandCapacity(bytes int) (self *Options) {
	if bytes > 0 {
		o.commandCapacity = bytes
	}

	self = o
	return
}

func (o *Options) WithAlpha(alpha bool) (self *Options) {
	o.alpha = &alpha

	self = o
	return
}

func (o *Options) WithDesynchronized(desynchronized bool) (self *Options) {
	o.desynchronized = &desynchronized

	self = o
	return
}

func (o *Options) WithColorSpace(colorSpace ColorSpace) (self *Options) {
	o.colorSpace = &colorSpace

	self = o
	return
}

func (o *Options) WithWillReadFrequently(willReadFrequently bool) (self *Options) {
	o.willReadFrequently = &willReadFrequently

	self = o
	return
}

func (o *Options) getJSMap() (jsMap js.Value) {
	jsMap = js.Global().Get("Object").New()

	if o.alpha != nil {
		jsMap.Set("alpha", *o.alpha)
	}

	if o.desynchronized != nil {
		jsMap.Set("desynchronized", *o.desynchronized)
	}

	if o.colorSpace != nil {
		jsMap.Set("colorSpace", *o.colorSpace)
	}

	if o.willReadFrequently != nil {
		jsMap.Set("willReadFrequently", *o.willReadFrequently)
	}

	return
}

func GetContext(canvas *wasmdraw.CanvasElement, opts *Options) (ctx *Context, err error) {
	ctx, err = newContext(canvas, canvas.GetContext("2d", optionsValue(opts)), canvas.WasmDrawSource().ID(), false, opts)
	return
}

func GetOffscreenContext(canvas *wasmdraw.OffscreenCanvas, opts *Options) (ctx *Context, err error) {
	ctx, err = newContext(canvas, canvas.GetContext("2d", optionsValue(opts)), canvas.WasmDrawSource().ID(), true, opts)
	return
}

func optionsValue(opts *Options) (value js.Value) {
	if opts == nil {
		opts = DefaultOptions()
	}

	value = opts.getJSMap()
	return
}

func newContext(canvas canvasSurface, context js.Value, targetID uint32, offscreen bool, opts *Options) (ctx *Context, err error) {
	if opts == nil {
		opts = DefaultOptions()
	}

	ctx = &Context{
		canvas:                   canvas,
		context:                  context,
		commands:                 command.New(opts.commandCapacity),
		pathVersions:             make(map[uint32]int),
		targetID:                 targetID,
		offscreen:                offscreen,
		FillStyle:                "#000000",
		StrokeStyle:              "#000000",
		LineWidth:                1,
		GlobalAlpha:              1,
		Font:                     "10px sans-serif",
		Direction:                "inherit",
		Filter:                   "none",
		FontKerning:              "auto",
		FontStretch:              "normal",
		FontVariantCaps:          "normal",
		GlobalCompositeOperation: "source-over",
		ImageSmoothingEnabled:    true,
		ImageSmoothingQuality:    "low",
		LetterSpacing:            "0px",
		LineCap:                  "butt",
		LineJoin:                 "miter",
		MiterLimit:               10,
		ShadowColor:              "rgba(0, 0, 0, 0)",
		TextAlign:                "start",
		TextBaseline:             "alphabetic",
		TextRendering:            "auto",
		WordSpacing:              "0px",
	}

	if ctx.context.IsUndefined() || ctx.context.IsNull() {
		err = fmt.Errorf(ErrorNoContextFound)
		return
	}

	ctx.executor = getExecutor()
	ctx.executor.Call("registerTarget", targetID, ctx.context)
	contextsBySource[targetID] = ctx
	if offscreen {
		if canvas, ok := canvas.(*wasmdraw.OffscreenCanvas); ok {
			canvas.SetSourcePreparation(ctx.flush)
		}
	} else {
		ctx.startAnimationLoop()
	}

	return
}

func (c *Context) Start() (self *Context) {
	if c.frameLoop != nil {
		c.frameLoop.Start()
	}

	self = c
	return
}

func (c *Context) Stop() (self *Context) {
	if c.frameLoop != nil {
		c.frameLoop.Stop()
	}

	self = c
	return
}

func (c *Context) Dispose() {
	if c.frameLoop != nil {
		c.frameLoop.Dispose()
	}

	delete(contextsBySource, c.targetID)
	c.executor.Call("deleteTarget", c.targetID)
}
