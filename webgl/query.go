//go:build js && wasm

package webgl

import (
	"encoding/binary"
	"math"
	"syscall/js"
)

func (c *Context) GetParameter(name Enum) (value js.Value) {
	value = c.call("getParameter", name)
	return
}

func (c *Context) GetString(name Enum) (value string) {
	var result js.Value = c.GetParameter(name)
	if result.Type() == js.TypeString {
		value = result.String()
	}

	return
}

func (c *Context) GetInt(name Enum) (value int) {
	value = c.GetParameter(name).Int()
	return
}

func (c *Context) GetFloat(name Enum) (value float64) {
	value = c.GetParameter(name).Float()
	return
}

func (c *Context) GetBool(name Enum) (value bool) {
	value = c.GetParameter(name).Bool()
	return
}

func (c *Context) GetExtension(name string) (extension *Extension, ok bool) {
	var value js.Value = c.call("getExtension", name)
	ok = !value.IsNull() && !value.IsUndefined()
	if ok {
		extension = &Extension{value: value}
	}
	return
}

func (e *Extension) Get(name string) (value js.Value) {
	value = e.value.Get(name)
	return
}

func (e *Extension) Call(method string, arguments ...any) (value js.Value) {
	value = e.value.Call(method, arguments...)
	return
}

func (e *Extension) Value() (value js.Value) {
	value = e.value
	return
}

func (c *Context) IsEnabled(capability Enum) (enabled bool) {
	enabled = c.call("isEnabled", capability).Bool()
	return
}

func (c *Context) ReadPixels(x, y, width, height int, format, valueType Enum, destination []byte) (count int) {
	var pixels js.Value = js.Global().Get("Uint8Array").New(len(destination))
	c.call("readPixels", x, y, width, height, format, valueType, pixels)
	count = js.CopyBytesToGo(destination, pixels)
	return
}

func (c *Context) ReadPixelsUint16(x, y, width, height int, format, valueType Enum, destination []uint16) (count int) {
	var (
		pixels js.Value = js.Global().Get("Uint16Array").New(len(destination))
		data   []byte   = make([]byte, len(destination)*2)
	)
	c.call("readPixels", x, y, width, height, format, valueType, pixels)
	js.CopyBytesToGo(data, js.Global().Get("Uint8Array").New(pixels.Get("buffer")))
	for index := range destination {
		destination[index] = binary.LittleEndian.Uint16(data[index*2:])
	}
	count = len(destination)
	return
}

func (c *Context) ReadPixelsFloat32(x, y, width, height int, format, valueType Enum, destination []float32) (count int) {
	var (
		pixels js.Value = js.Global().Get("Float32Array").New(len(destination))
		data   []byte   = make([]byte, len(destination)*4)
	)
	c.call("readPixels", x, y, width, height, format, valueType, pixels)
	js.CopyBytesToGo(data, js.Global().Get("Uint8Array").New(pixels.Get("buffer")))
	for index := range destination {
		destination[index] = math.Float32frombits(binary.LittleEndian.Uint32(data[index*4:]))
	}
	count = len(destination)
	return
}
