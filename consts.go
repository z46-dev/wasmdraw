//go:build js && wasm

package wasmdraw

const ErrorSelectorNotFound = "querySelectorAll returned null or undefined"
const ErrorSelectorNotCanvas = "querySelectorAll returned an element that is not a canvas"
const ErrorSelectorNoCanvasFound = "querySelectorAll returned no canvas elements"
const ErrorNoCanvasFound = "no canvas found"
const ErrorElementNotCanvas = "element is not a canvas"

const (
	EventType_KeyDown EventType = iota
	EventType_KeyUp
	EventType_MouseDown
	EventType_MouseUp
	EventType_MouseMove
	EventType_Wheel
	EventType_WebGLContextLost
	EventType_WebGLContextRestored
)

func (e EventType) String() (str string) {
	switch e {
	case EventType_KeyDown:
		str = "keydown"
	case EventType_KeyUp:
		str = "keyup"
	case EventType_MouseDown:
		str = "mousedown"
	case EventType_MouseUp:
		str = "mouseup"
	case EventType_MouseMove:
		str = "mousemove"
	case EventType_Wheel:
		str = "wheel"
	case EventType_WebGLContextLost:
		str = "webglcontextlost"
	case EventType_WebGLContextRestored:
		str = "webglcontextrestored"
	default:
		str = "unknown"
	}

	return
}
