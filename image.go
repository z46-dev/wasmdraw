//go:build js && wasm

package wasmdraw

import (
	"fmt"
	"syscall/js"
)

// Image wraps HTMLImageElement without copying decoded pixels into WASM.
type Image struct {
	Source                      Source
	Complete                    bool
	NaturalWidth, NaturalHeight float64
	OnLoad                      func()
	OnError                     func(error)
	loadFunc, errorFunc         js.Func
	closed                      bool
}

func NewImage() (image *Image) {
	image = &Image{}

	var value js.Value = js.Global().Get("Image").New()
	image.Source = newSource(value, false)
	image.loadFunc = js.FuncOf(func(this js.Value, args []js.Value) (o any) {
		image.Complete = true
		image.Source.ready = true
		image.NaturalWidth, image.NaturalHeight = value.Get("naturalWidth").Float(), value.Get("naturalHeight").Float()
		if image.OnLoad != nil {
			image.OnLoad()
		}

		return
	})

	image.errorFunc = js.FuncOf(func(this js.Value, args []js.Value) (o any) {
		image.Complete = false
		image.Source.ready = false
		if image.OnError != nil {
			image.OnError(fmt.Errorf("failed to load image"))
		}

		return
	})

	value.Set("onload", image.loadFunc)
	value.Set("onerror", image.errorFunc)
	return
}

func LoadImage(src string) (image *Image) {
	image = NewImage()
	image.SetSrc(src)
	return
}

func (i *Image) SetSrc(src string) {
	i.Complete = false
	i.Source.ready = false
	i.Source.value.Set("src", src)
}

func (i *Image) SetCrossOrigin(value string) {
	i.Source.value.Set("crossOrigin", value)
}

// Close detaches browser callbacks held by the image wrapper. It does not
// cancel a request that the browser has already started.
func (i *Image) Close() {
	if i.closed {
		return
	}

	i.closed = true
	i.Source.value.Set("onload", nil)
	i.Source.value.Set("onerror", nil)
	i.Source.ready = false
	i.loadFunc.Release()
	i.errorFunc.Release()
}

func (i *Image) WasmDrawSource() (src Source) {
	src = i.Source
	return
}

// ImageBitmap wraps a decoded browser ImageBitmap.
type ImageBitmap struct {
	Source        Source
	Width, Height float64
	OnLoad        func()
	OnError       func(error)
	done, failed  js.Func
}

func LoadImageBitmap(src string) (bitmap *ImageBitmap) {
	bitmap = &ImageBitmap{
		Source: newSource(js.Undefined(), false),
	}

	var promise js.Value = js.Global().Call("fetch", src).Call("then", js.Global().Get("Function").New("r", "if (!r.ok) throw new Error('HTTP '+r.status); return r.blob();")).Call("then", js.Global().Get("createImageBitmap"))

	bitmap.done = js.FuncOf(func(this js.Value, args []js.Value) (o any) {
		var value js.Value = args[0]

		bitmap.Source.value, bitmap.Source.ready = value, true
		bitmap.Width, bitmap.Height = value.Get("width").Float(), value.Get("height").Float()

		if bitmap.OnLoad != nil {
			bitmap.OnLoad()
		}

		bitmap.done.Release()
		bitmap.failed.Release()
		return
	})

	bitmap.failed = js.FuncOf(func(this js.Value, args []js.Value) (o any) {
		var message string = "failed to load image bitmap"
		if len(args) > 0 {
			message = args[0].Get("message").String()
		}

		if bitmap.OnError != nil {
			bitmap.OnError(fmt.Errorf("%s", message))
		}

		bitmap.done.Release()
		bitmap.failed.Release()
		return
	})

	promise.Call("then", bitmap.done).Call("catch", bitmap.failed)
	return
}

func (b *ImageBitmap) WasmDrawSource() (src Source) {
	src = b.Source
	return
}

func (b *ImageBitmap) Close() {
	if b.Source.ready {
		b.Source.value.Call("close")
		b.Source.ready = false
	}
}
