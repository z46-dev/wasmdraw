//go:build js && wasm

package wasmdraw

import (
	"fmt"
	"syscall/js"
)

func QuerySelectorAll(selector string, opts *Options) (canvases []*CanvasElement, err error) {
	var allElements js.Value = js.Global().Get("document").Call("querySelectorAll", selector)
	if allElements.IsUndefined() || allElements.IsNull() {
		err = fmt.Errorf(ErrorSelectorNotFound)
		return
	}

	if allElements.Length() == 0 {
		err = fmt.Errorf(ErrorSelectorNotFound)
		return
	}

	// Only return elements that are actually canvas elements
	for i := range allElements.Length() {
		var element js.Value = allElements.Index(i)
		if element.Get("tagName").String() == "CANVAS" {
			var canvas *CanvasElement
			if canvas, err = newCanvasElement(element, opts); err != nil {
				return
			}

			canvases = append(canvases, canvas)
		} else {
			err = fmt.Errorf(ErrorSelectorNotCanvas)
			return
		}
	}

	return
}

func QuerySelector(selector string, opts *Options) (canvas *CanvasElement, err error) {
	var canvases []*CanvasElement
	if canvases, err = QuerySelectorAll(selector, opts); err != nil {
		return
	}

	canvas = canvases[0]
	return
}

func GetCanvasById(id string, opts *Options) (canvas *CanvasElement, err error) {
	var element js.Value = js.Global().Get("document").Call("getElementById", id)

	if element.IsUndefined() || element.IsNull() {
		err = fmt.Errorf(ErrorNoCanvasFound)
		return
	}

	if element.Get("tagName").String() != "CANVAS" {
		err = fmt.Errorf(ErrorElementNotCanvas)
		return
	}

	canvas, err = newCanvasElement(element, opts)
	return
}

func DefaultOptions() (o *Options) {
	o = &Options{
		width:      0,
		height:     0,
		autoResize: true,
		scale:      1,
	}

	return
}

// WithSize sets the width and height of the canvas element in the DOM (the size of the canvas element as it is displayed on the page).
func (o *Options) WithSize(width, height float64) (self *Options) {
	o.width, o.height = width, height
	self = o
	return
}

// WithAutoResize sets whether the canvas element should automatically resize when the window is resized.
func (o *Options) WithAutoResize(autoResize bool) (self *Options) {
	o.autoResize = autoResize
	self = o
	return
}

// WithScale sets the scale of the canvas relating to the DOM size and the internal drawing buffer size. A scale of 1.0 means that the internal drawing buffer size is the same as the DOM size. A scale of 2.0 means that the internal drawing buffer size is twice the DOM size, which can be useful for high-DPI displays.
func (o *Options) WithScale(scale float64) (self *Options) {
	o.scale = scale
	self = o
	return
}

func newCanvasElement(element js.Value, opts *Options) (canvas *CanvasElement, err error) {
	if opts == nil {
		opts = DefaultOptions()
	}

	canvas = &CanvasElement{
		element:       element,
		source:        newSource(element, true),
		opts:          opts,
		eventHandlers: make(map[uint64]*EventHandlerHandle),
	}

	if opts.width > 0 && opts.height > 0 {
		canvas.element.Set("width", opts.width)
		canvas.element.Set("height", opts.height)
	}

	canvas.resize()
	canvas.initEventHandlers()
	return
}

func (c *CanvasElement) GetContext(contextId string, opts js.Value) (context js.Value) {
	context = c.element.Call("getContext", contextId, opts)
	return
}

func (c *CanvasElement) initEventHandlers() {
	if c.opts.autoResize {
		js.Global().Get("window").Call("addEventListener", "resize", js.FuncOf(func(this js.Value, args []js.Value) (o interface{}) {
			c.resize()
			return
		}))
	}
}

func (c *CanvasElement) AddEventListener(eventType EventType, handler EventHandler) (handle *EventHandlerHandle) {
	c.eventHandlerID++
	handle = &EventHandlerHandle{
		id:        c.eventHandlerID,
		handler:   handler,
		eventType: eventType,
	}

	handle.callback = js.FuncOf(func(this js.Value, args []js.Value) (o any) {
		o = handle.handler(args[0])
		return
	})

	c.eventHandlers[c.eventHandlerID] = handle
	js.Global().Get("window").Call("addEventListener", eventType.String(), handle.callback)

	return
}

func (c *CanvasElement) RemoveEventListener(handle *EventHandlerHandle) {
	if _, ok := c.eventHandlers[handle.id]; !ok {
		return
	}

	delete(c.eventHandlers, handle.id)
	js.Global().Get("window").Call("removeEventListener", handle.eventType.String(), handle.callback)
	handle.callback.Release()
}

func (c *CanvasElement) resize() {
	var width, height, dpr float64 = c.element.Get("clientWidth").Float(), c.element.Get("clientHeight").Float(), js.Global().Get("devicePixelRatio").Float()
	if c.opts.width > 0 && c.opts.height > 0 {
		width, height = c.opts.width, c.opts.height
	}

	if dpr > 0 {
		c.devicePixelRatio = dpr
	} else {
		c.devicePixelRatio = 1
	}

	var canvasWidth, canvasHeight float64 = width * c.opts.scale, height * c.opts.scale
	if c.elementWidth == width && c.elementHeight == height && c.canvasWidth == canvasWidth && c.canvasHeight == canvasHeight {
		return
	}

	c.elementWidth, c.elementHeight = width, height
	c.canvasWidth, c.canvasHeight = canvasWidth, canvasHeight
	c.element.Set("width", c.canvasWidth)
	c.element.Set("height", c.canvasHeight)
	c.revision++
}

// Revision changes whenever assigning the canvas size resets its rendering context.
func (c *CanvasElement) Revision() (revision uint64) {
	revision = c.revision
	return
}

func (c *CanvasElement) WasmDrawSource() (src Source) {
	src = c.source
	return
}

// Returns the size of the canvas element in the DOM (the size of the canvas element as it is displayed on the page).
func (c *CanvasElement) ElementSize() (width, height float64) {
	width, height = c.elementWidth, c.elementHeight
	return
}

// Returns the size of the canvas's drawing surface (the size of the canvas's internal drawing buffer).
func (c *CanvasElement) Size() (width, height float64) {
	width, height = c.canvasWidth, c.canvasHeight
	return
}
