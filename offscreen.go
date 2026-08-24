//go:build js && wasm

package wasmdraw

import "syscall/js"

type OffscreenCanvas struct {
	value         js.Value
	source        Source
	width, height float64
	revision      uint64
}

func NewOffscreenCanvas(width, height float64) (offscreen *OffscreenCanvas) {
	var value js.Value = js.Global().Get("OffscreenCanvas").New(width, height)
	offscreen = &OffscreenCanvas{
		value:    value,
		source:   newSource(value, true),
		width:    width,
		height:   height,
		revision: 1,
	}

	return
}

func (c *OffscreenCanvas) Size() (width, height float64) {
	width, height = c.width, c.height
	return
}

func (c *OffscreenCanvas) SetSize(width, height float64) {
	c.width, c.height = width, height
	c.value.Set("width", width)
	c.value.Set("height", height)
	c.revision++
}

func (c *OffscreenCanvas) GetContext(contextID string, opts js.Value) (ctx js.Value) {
	ctx = c.value.Call("getContext", contextID, opts)
	return
}

func (c *OffscreenCanvas) Revision() (revision uint64) {
	revision = c.revision
	return
}

func (c *OffscreenCanvas) WasmDrawSource() (src Source) {
	src = c.source
	return
}

// SetSourcePreparation installs work that must run before another renderer reads this canvas.
func (c *OffscreenCanvas) SetSourcePreparation(prepare func()) {
	c.source.prepare = prepare
}
