//go:build js && wasm

package app

import (
	"fmt"
	"math"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/glb"
	"github.com/z46-dev/wasmdraw/webgl"
)

type glbExampleState struct {
	context        *webgl.Context
	renderer       *glb.Renderer
	callbacks      []js.Func
	errorMessage   string
	animation      int
	animationNames []string
	animationTime  float32
	animationSpan  float32
	yaw            float64
	pitch          float64
	distance       float64
	panX           float64
	panY           float64
	lastX          float64
	lastY          float64
	dragging       bool
	panDragging    bool
}

// NewGLBExample loads the example model and adds interactive camera controls.
func NewGLBExample(canvas *wasmdraw.CanvasElement, context *webgl.Context) (example Example, err error) {
	var state *glbExampleState = &glbExampleState{context: context, animation: -1, distance: 4, yaw: 0.4, pitch: 0.2}
	state.load()
	state.bindControls()
	example = Example{Name: "animated GLB", Draw: state.Draw, Status: state.Status}
	return
}

func (s *glbExampleState) load() {
	var (
		fetch            js.Value = js.Global().Call("fetch", "/assets/Pikachu.glb")
		responseCallback js.Func  = js.FuncOf(func(this js.Value, arguments []js.Value) (result any) {
			if len(arguments) == 0 || !arguments[0].Get("ok").Bool() {
				s.errorMessage = "Could not load /assets/Pikachu.glb"
				return
			}

			result = arguments[0].Call("arrayBuffer")
			return
		})
		bytesCallback js.Func = js.FuncOf(func(this js.Value, arguments []js.Value) (result any) {
			if len(arguments) == 0 {
				s.errorMessage = "The Pikachu GLB response was empty"
				return
			}

			var (
				array js.Value = js.Global().Get("Uint8Array").New(arguments[0])
				data  []byte   = make([]byte, array.Get("byteLength").Int())
			)

			js.CopyBytesToGo(data, array)

			var (
				model *glb.Model
				err   error
			)

			if model, err = glb.Load(data); err != nil {
				s.errorMessage = err.Error()
				return
			}

			if s.renderer, err = glb.NewRenderer(s.context, model); err != nil {
				s.errorMessage = err.Error()
				return
			}

			if model.AnimationCount() > 0 {
				s.animationNames = model.AnimationNames()
				s.animation = 0
				if _, err = s.renderer.SetAnimation(s.animation); err != nil {
					fmt.Println("GLB animation:", err)
					return
				}

				s.animationSpan, err = model.AnimationDuration(s.animation)
				if err != nil {
					s.errorMessage = err.Error()
				}
			}

			return
		})
		catchCallback js.Func = js.FuncOf(func(this js.Value, arguments []js.Value) (result any) {
			if len(arguments) > 0 {
				s.errorMessage = arguments[0].Get("message").String()
			}

			return
		})
	)

	s.callbacks = append(s.callbacks, responseCallback, bytesCallback, catchCallback)
	fetch.Call("then", responseCallback).Call("then", bytesCallback).Call("catch", catchCallback)
}

func (s *glbExampleState) Status() (status string) {
	status = "Pikachu model (drag orbit, shift/right-drag pan, wheel zoom)"
	if len(s.animationNames) > 0 && s.animation >= 0 && s.animation < len(s.animationNames) {
		status = fmt.Sprintf("Pikachu: %s (drag orbit, shift/right-drag pan, wheel zoom)", s.animationNames[s.animation])
	}

	return
}

func (s *glbExampleState) bindControls() {
	var (
		element     js.Value = js.Global().Get("document").Call("getElementById", "canvas")
		pointerDown js.Func  = js.FuncOf(func(this js.Value, arguments []js.Value) (result any) {
			if len(arguments) == 0 {
				return
			}

			var event js.Value = arguments[0]
			s.dragging = true
			s.panDragging = event.Get("button").Int() != 0 || event.Get("shiftKey").Bool()
			s.lastX, s.lastY = event.Get("clientX").Float(), event.Get("clientY").Float()
			if element.Get("setPointerCapture").Type() == js.TypeFunction {
				element.Call("setPointerCapture", event.Get("pointerId"))
			}

			return
		})
		pointerMove js.Func = js.FuncOf(func(this js.Value, arguments []js.Value) (result any) {
			if !s.dragging || len(arguments) == 0 {
				return
			}

			var (
				event          js.Value = arguments[0]
				x, y           float64  = event.Get("clientX").Float(), event.Get("clientY").Float()
				deltaX, deltaY float64  = x - s.lastX, y - s.lastY
			)
			s.lastX, s.lastY = x, y

			if s.panDragging {
				s.panX -= deltaX * s.distance * 0.0015
				s.panY += deltaY * s.distance * 0.0015
			} else {
				s.yaw += deltaX * 0.008
				s.pitch = math.Max(-1.45, math.Min(1.45, s.pitch+deltaY*0.008))
			}

			return
		})
		pointerUp js.Func = js.FuncOf(func(this js.Value, arguments []js.Value) (result any) {
			s.dragging = false
			return
		})
		wheel js.Func = js.FuncOf(func(this js.Value, arguments []js.Value) (result any) {
			if len(arguments) == 0 {
				return
			}

			var event js.Value = arguments[0]
			if event.Get("preventDefault").Type() == js.TypeFunction {
				event.Call("preventDefault")
			}

			s.distance = math.Max(0.5, math.Min(30, s.distance*math.Exp(event.Get("deltaY").Float()*0.001)))
			return
		})
		contextMenu js.Func = js.FuncOf(func(this js.Value, arguments []js.Value) (result any) {
			if len(arguments) > 0 {
				arguments[0].Call("preventDefault")
			}

			return
		})
	)

	s.callbacks = append(s.callbacks, pointerDown, pointerMove, pointerUp, wheel, contextMenu)
	element.Call("addEventListener", "pointerdown", pointerDown)
	element.Call("addEventListener", "pointermove", pointerMove)
	element.Call("addEventListener", "pointerup", pointerUp)
	element.Call("addEventListener", "pointercancel", pointerUp)
	element.Call("addEventListener", "wheel", wheel, map[string]any{"passive": false})
	element.Call("addEventListener", "contextmenu", contextMenu)
}

// Draw updates clip selection and renders the model from the interactive orbit camera.
func (s *glbExampleState) Draw(dt, width, height float64, entered bool) {
	if s.renderer == nil {
		if s.errorMessage != "" {
			fmt.Println("GLB example:", s.errorMessage)
			s.errorMessage = ""
		}

		return
	}

	s.animationTime += float32(dt)
	if s.animationSpan > 0 && s.animationTime >= s.animationSpan {
		var nextAnimation int = (s.animation + 1) % s.rendererAnimationCount()
		if _, err := s.renderer.SetAnimation(nextAnimation); err != nil {
			fmt.Println("GLB animation:", err)
			return
		}

		var (
			duration float32
			err      error
		)

		if duration, err = s.rendererAnimationDuration(nextAnimation); err != nil {
			fmt.Println("GLB animation:", err)
			return
		}

		s.animation = nextAnimation
		s.animationTime = 0
		s.animationSpan = duration
	}

	if err := s.renderer.Update(s.animationTime); err != nil {
		fmt.Println("GLB animation:", err)
		return
	}

	s.context.Clear(webgl.ColorBufferBit | webgl.DepthBufferBit)

	var aspect float64 = width / math.Max(1, height)
	s.renderer.Draw(orbitViewProjection(aspect, s.yaw, s.pitch, s.distance, s.panX, s.panY))
}

func (s *glbExampleState) rendererAnimationCount() (count int) {
	if s.renderer != nil {
		count = s.renderer.AnimationCount()
	}

	return
}

func (s *glbExampleState) rendererAnimationDuration(index int) (duration float32, err error) {
	duration, err = s.renderer.AnimationDuration(index)
	return
}

func orbitViewProjection(aspect, yaw, pitch, distance, panX, panY float64) (matrix [16]float32) {
	var (
		target [3]float64 = [3]float64{panX, panY, 0}
		eye    [3]float64 = [3]float64{
			target[0] + distance*math.Cos(pitch)*math.Sin(yaw),
			target[1] + distance*math.Sin(pitch),
			target[2] + distance*math.Cos(pitch)*math.Cos(yaw),
		}
		view       [16]float64 = lookAt(eye, target, [3]float64{0, 1, 0})
		projection [16]float64 = perspective(math.Pi/4, aspect, 0.05, 100)
		result     [16]float64
	)

	for column := range 4 {
		for row := range 4 {
			for inner := range 4 {
				result[column*4+row] += projection[inner*4+row] * view[column*4+inner]
			}
		}
	}

	for index, value := range result {
		matrix[index] = float32(value)
	}

	return
}

func perspective(fov, aspect, near, far float64) (matrix [16]float64) {
	var scale float64 = 1 / math.Tan(fov/2)
	matrix[0], matrix[5] = scale/aspect, scale
	matrix[10], matrix[11] = (far+near)/(near-far), -1
	matrix[14] = 2 * far * near / (near - far)
	return
}

func lookAt(eye, target, up [3]float64) (matrix [16]float64) {
	var (
		forward  [3]float64 = normalize3([3]float64{target[0] - eye[0], target[1] - eye[1], target[2] - eye[2]})
		side     [3]float64 = normalize3(cross3(forward, up))
		vertical [3]float64 = cross3(side, forward)
	)

	matrix = [16]float64{
		side[0], vertical[0], -forward[0], 0,
		side[1], vertical[1], -forward[1], 0,
		side[2], vertical[2], -forward[2], 0,
		-dot3(side, eye), -dot3(vertical, eye), dot3(forward, eye), 1,
	}

	return
}

func normalize3(vector [3]float64) (result [3]float64) {
	var length float64 = math.Sqrt(dot3(vector, vector))
	if length > 0 {
		result = [3]float64{vector[0] / length, vector[1] / length, vector[2] / length}
	}

	return
}

func cross3(a, b [3]float64) (result [3]float64) {
	result = [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
	return
}

func dot3(a, b [3]float64) (result float64) {
	result = a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
	return
}
