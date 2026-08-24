//go:build js && wasm

package scene

import (
	"math"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
)

type (
	Matrix [16]float32

	OrbitCamera struct {
		yaw, pitch   float64
		lastX, lastY float64
		dragging     bool
		idleRotation bool
	}
)

// NewOrbitCamera creates a drag-controlled camera with idle rotation.
func NewOrbitCamera(canvas *wasmdraw.CanvasElement) (camera *OrbitCamera) {
	camera = &OrbitCamera{yaw: 0.55, pitch: -0.35, idleRotation: true}
	canvas.AddEventListener(wasmdraw.EventType_MouseDown, func(event js.Value) (result any) {
		camera.dragging = true
		camera.lastX, camera.lastY = event.Get("clientX").Float(), event.Get("clientY").Float()
		return
	})
	canvas.AddEventListener(wasmdraw.EventType_MouseUp, func(event js.Value) (result any) {
		camera.dragging = false
		return
	})
	canvas.AddEventListener(wasmdraw.EventType_MouseMove, func(event js.Value) (result any) {
		if camera.dragging {
			var x, y float64 = event.Get("clientX").Float(), event.Get("clientY").Float()
			camera.yaw += (x - camera.lastX) * 0.008
			camera.pitch = max(-1.35, min(1.35, camera.pitch+(y-camera.lastY)*0.008))
			camera.lastX, camera.lastY = x, y
		}
		return
	})
	return
}

// WithIdleRotation controls automatic camera orbit while the mouse is released.
func (c *OrbitCamera) WithIdleRotation(enabled bool) (camera *OrbitCamera) {
	c.idleRotation = enabled
	camera = c
	return
}

func Identity() (matrix Matrix) {
	matrix[0], matrix[5], matrix[10], matrix[15] = 1, 1, 1, 1
	return
}

func Multiply(left, right Matrix) (matrix Matrix) {
	for column := range 4 {
		for row := range 4 {
			for index := range 4 {
				matrix[column*4+row] += left[index*4+row] * right[column*4+index]
			}
		}
	}
	return
}

func Perspective(aspect, fieldOfView, near, far float64) (matrix Matrix) {
	var scale float64 = 1 / math.Tan(fieldOfView*0.5)
	matrix[0] = float32(scale / aspect)
	matrix[5] = float32(scale)
	matrix[10] = float32((far + near) / (near - far))
	matrix[11] = -1
	matrix[14] = float32(2 * far * near / (near - far))
	return
}

func Translation(x, y, z float64) (matrix Matrix) {
	matrix = Identity()
	matrix[12], matrix[13], matrix[14] = float32(x), float32(y), float32(z)
	return
}

func RotationX(angle float64) (matrix Matrix) {
	matrix = Identity()
	var cosine, sine float32 = float32(math.Cos(angle)), float32(math.Sin(angle))
	matrix[5], matrix[6], matrix[9], matrix[10] = cosine, sine, -sine, cosine
	return
}

func RotationY(angle float64) (matrix Matrix) {
	matrix = Identity()
	var cosine, sine float32 = float32(math.Cos(angle)), float32(math.Sin(angle))
	matrix[0], matrix[2], matrix[8], matrix[10] = cosine, -sine, sine, cosine
	return
}

func RotationZ(angle float64) (matrix Matrix) {
	matrix = Identity()
	var cosine, sine float32 = float32(math.Cos(angle)), float32(math.Sin(angle))
	matrix[0], matrix[1], matrix[4], matrix[5] = cosine, sine, -sine, cosine
	return
}

func Scale(x, y, z float64) (matrix Matrix) {
	matrix[0], matrix[5], matrix[10], matrix[15] = float32(x), float32(y), float32(z), 1
	return
}

// Matrix returns the current perspective-view transform.
func (c *OrbitCamera) Matrix(dt, width, height, distance float64) (matrix Matrix) {
	if c.idleRotation && !c.dragging {
		c.yaw += dt * 0.28
	}
	var projection Matrix = Perspective(width/max(height, 1), math.Pi/3, 0.1, 100)
	var view Matrix = Multiply(Translation(0, 0, -distance), Multiply(RotationX(c.pitch), RotationY(c.yaw)))
	matrix = Multiply(projection, view)
	return
}
