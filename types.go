//go:build js && wasm

package wasmdraw

import "syscall/js"

type (
	EventType          uint8
	EventHandler       func(e js.Value) (o any)
	EventHandlerHandle struct {
		id        uint64
		handler   EventHandler
		eventType EventType
		callback  js.Func
	}

	CanvasElement struct {
		element                     js.Value
		source                      Source
		opts                        *Options
		elementWidth, elementHeight float64 // Represents the width and height of the canvas element in the DOM. This is the size of the canvas element as it is displayed on the page.
		canvasWidth, canvasHeight   float64 // Represents the width and height of the canvas's drawing surface. This is the size of the canvas's internal drawing buffer.
		devicePixelRatio            float64
		revision                    uint64
		eventHandlerID              uint64
		eventHandlers               map[uint64]*EventHandlerHandle
	}

	Options struct {
		width, height float64
		autoResize    bool
		scale         float64
	}
)
