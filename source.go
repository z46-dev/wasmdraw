//go:build js && wasm

package wasmdraw

import (
	"sync/atomic"
	"syscall/js"
)

type (
	// CanvasImageSource is implemented by objects accepted by Context.DrawImage.
	CanvasImageSource interface {
		WasmDrawSource() Source
	}

	// Source is the opaque browser-resource handle used by rendering packages.
	Source struct {
		id      uint32
		value   js.Value
		ready   bool
		prepare func()
	}
)

var nextSourceID atomic.Uint32

func newSource(value js.Value, ready bool) (src Source) {
	src = Source{
		id:    nextSourceID.Add(1),
		value: value,
		ready: ready,
	}

	return
}

func (s Source) ID() (id uint32) {
	id = s.id
	return
}

func (s Source) Value() (value js.Value) {
	value = s.value
	return
}

func (s Source) Ready() (ready bool) {
	ready = s.ready
	return
}

// Prepare makes pending producer work visible before another renderer reads the source.
func (s Source) Prepare() {
	if s.prepare != nil {
		s.prepare()
	}
}
