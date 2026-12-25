//go:build js && wasm

package ctx2d

import (
	"fmt"
	"sync/atomic"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d/command"
)

var (
	nextCanvasResourceID atomic.Uint32
	registeredImageData  = make(map[uint32]bool)
)

func nextResourceID() (id uint32) {
	id = nextCanvasResourceID.Add(1)
	return
}

func (c *Context) CreateLinearGradient(x0, y0, x1, y1 float64) (gradient *CanvasGradient) {
	c.flush()
	gradient = &CanvasGradient{
		id:    nextResourceID(),
		value: c.context.Call("createLinearGradient", x0, y0, x1, y1),
	}

	return
}

func (c *Context) CreateRadialGradient(x0, y0, r0, x1, y1, r1 float64) (gradient *CanvasGradient) {
	c.flush()
	gradient = &CanvasGradient{
		id:    nextResourceID(),
		value: c.context.Call("createRadialGradient", x0, y0, r0, x1, y1, r1),
	}

	return
}

func (c *Context) CreateConicGradient(startAngle, x, y float64) (gradient *CanvasGradient) {
	c.flush()
	gradient = &CanvasGradient{
		id:    nextResourceID(),
		value: c.context.Call("createConicGradient", startAngle, x, y),
	}

	return
}

func (g *CanvasGradient) AddColorStop(offset float64, color string) (gradient *CanvasGradient) {
	g.value.Call("addColorStop", offset, color)
	gradient = g
	return
}

func (c *Context) CreatePattern(source wasmdraw.CanvasImageSource, repetition string) (pattern *CanvasPattern, err error) {
	var resource wasmdraw.Source = source.WasmDrawSource()
	if !resource.Ready() {
		err = fmt.Errorf("ctx2d.CreatePattern: image source is not ready")
		return
	}
	resource.Prepare()

	c.flush()

	var value js.Value = c.context.Call("createPattern", resource.Value(), repetition)
	if value.IsNull() || value.IsUndefined() {
		err = fmt.Errorf("ctx2d.CreatePattern: browser could not create pattern")
		return
	}

	pattern = &CanvasPattern{
		id:    nextResourceID(),
		value: value,
	}

	return
}

func (p *CanvasPattern) SetTransform(matrix DOMMatrix) (pattern *CanvasPattern) {
	var value js.Value = js.Global().Get("Object").New()
	value.Set("a", matrix.A)
	value.Set("b", matrix.B)
	value.Set("c", matrix.C)
	value.Set("d", matrix.D)
	value.Set("e", matrix.E)
	value.Set("f", matrix.F)

	p.value.Call("setTransform", value)

	pattern = p
	return
}

func (c *Context) CreateImageData(width, height float64) (imgData *ImageData) {
	imgData = newImageData(c.context.Call("createImageData", width, height))
	return
}

func (c *Context) CreateImageDataFrom(image *ImageData) (imgData *ImageData) {
	imgData = newImageData(c.context.Call("createImageData", image.value))
	return
}

func (c *Context) GetImageData(sx, sy, sw, sh float64) (imgData *ImageData) {
	c.flush()
	imgData = newImageData(c.context.Call("getImageData", sx, sy, sw, sh))
	return
}

func newImageData(value js.Value) (imgData *ImageData) {
	var data js.Value = value.Get("data")
	imgData = &ImageData{
		id:         nextResourceID(),
		value:      value,
		data:       data,
		Width:      value.Get("width").Int(),
		Height:     value.Get("height").Int(),
		byteLength: data.Length(),
	}

	return
}

// Data explicitly copies the ImageData pixels into Go memory.
func (i *ImageData) Data() (result []byte) {
	result = make([]byte, i.byteLength)
	js.CopyBytesToGo(result, i.data)
	return
}

func (i *ImageData) SetData(data []byte) (imgData *ImageData) {
	if dataLength := i.byteLength; len(data) != dataLength {
		panic(fmt.Sprintf("ctx2d.ImageData.SetData: expected %d bytes; got %d", dataLength, len(data)))
	}

	js.CopyBytesToJS(i.data, data)

	imgData = i
	return
}

// Close releases executor references to this browser-owned pixel buffer.
func (i *ImageData) Close() {
	if i.executor.IsUndefined() {
		return
	}

	i.executor.Call("deleteImageData", i.id)
	delete(registeredImageData, i.id)
	i.executor = js.Undefined()
}

func (c *Context) PutImageData(image *ImageData, dx, dy float64, dirty ...float64) (ctx *Context) {
	c.checkRevision()
	if len(dirty) != 0 && len(dirty) != 4 {
		panic(fmt.Sprintf("ctx2d.PutImageData: expected 0 or 4 dirty rectangle values; got %d", len(dirty)))
	}

	if !registeredImageData[image.id] {
		c.executor.Call("registerImageData", image.id, image.value)
		registeredImageData[image.id] = true
		image.executor = c.executor
	}

	c.commands.Op(command.PutImageData).U32(image.id).Byte(byte(len(dirty))).F64(dx, dy).F64(dirty...)

	ctx = c
	return
}
