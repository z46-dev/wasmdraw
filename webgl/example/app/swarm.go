//go:build js && wasm

package app

import (
	"math"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
)

const swarmParticleCount = 3_000_000

type swarmRenderer struct {
	context                                   *webgl.Context
	program                                   *webgl.Program
	buffer                                    *webgl.Buffer
	mouseLocation                             *webgl.UniformLocation
	timeLocation                              *webgl.UniformLocation
	origin, velocity, behavior, color         uint32
	mouseX, mouseY, targetX, targetY, elapsed float64
}

// newSwarmRenderer uploads a permanent grid whose motion is evaluated entirely by the GPU.
func newSwarmRenderer(canvas *wasmdraw.CanvasElement, context *webgl.Context) (renderer *swarmRenderer, err error) {
	renderer = &swarmRenderer{context: context, buffer: context.CreateBuffer(), mouseX: 0.5, mouseY: 0.5, targetX: 0.5, targetY: 0.5}
	if renderer.program, err = compileProgram(context, shaders.SwarmVertex, shaders.ParticleFragment); err != nil {
		return
	}
	renderer.origin = uint32(context.GetAttribLocation(renderer.program, "origin"))
	renderer.velocity = uint32(context.GetAttribLocation(renderer.program, "velocity"))
	renderer.behavior = uint32(context.GetAttribLocation(renderer.program, "behavior"))
	renderer.color = uint32(context.GetAttribLocation(renderer.program, "color"))
	renderer.mouseLocation = context.GetUniformLocation(renderer.program, "mouse")
	renderer.timeLocation = context.GetUniformLocation(renderer.program, "time")

	var (
		width, height float64   = canvas.Size()
		aspect        float64   = width / max(height, 1)
		columns       int       = int(math.Ceil(math.Sqrt(swarmParticleCount * aspect)))
		rows          int       = int(math.Ceil(float64(swarmParticleCount) / float64(columns)))
		vertices      []float32 = make([]float32, swarmParticleCount*9)
	)
	for index := range swarmParticleCount {
		var (
			x         float32 = (float32(index%columns) + 0.5) / float32(columns)
			y         float32 = 1 - (float32(index/columns)+0.5)/float32(rows)
			hash      uint32  = uint32(index) * 2654435761
			variation float32 = float32(index&255) / 255
			offset    int     = index * 9
		)
		vertices[offset], vertices[offset+1] = x, y
		vertices[offset+2] = (float32(hash&1023)/1023 - 0.5) * 0.04
		vertices[offset+3] = (0.5 - float32((hash*2246822519)&1023)/1023) * 0.04
		vertices[offset+4], vertices[offset+5] = 0.75+variation*0.9, (variation-0.5)*0.32
		vertices[offset+6], vertices[offset+7], vertices[offset+8] = 0.24+0.76*x, 0.16+0.7*y, 1-0.58*x+0.16*y
	}
	context.BindBuffer(webgl.ArrayBuffer, renderer.buffer)
	context.BufferDataFloat32(webgl.ArrayBuffer, vertices, webgl.StaticDraw)
	canvas.AddEventListener(wasmdraw.EventType_MouseMove, func(event js.Value) (result any) {
		var width, height float64 = canvas.ElementSize()
		if width > 0 && height > 0 {
			renderer.targetX = event.Get("clientX").Float() / width
			renderer.targetY = 1 - event.Get("clientY").Float()/height
		}
		return
	})
	return
}

// Draw updates only the mouse/time uniforms and renders the permanent particle grid.
func (r *swarmRenderer) Draw(dt, width, height float64) {
	r.elapsed += dt
	var smoothing float64 = 1 - math.Exp(-dt*12)
	r.mouseX += (r.targetX - r.mouseX) * smoothing
	r.mouseY += (r.targetY - r.mouseY) * smoothing
	r.context.UseProgram(r.program)
	r.context.BindBuffer(webgl.ArrayBuffer, r.buffer)
	r.context.EnableVertexAttribArray(r.origin)
	r.context.VertexAttribPointer(r.origin, 2, webgl.Float, false, 36, 0)
	r.context.EnableVertexAttribArray(r.velocity)
	r.context.VertexAttribPointer(r.velocity, 2, webgl.Float, false, 36, 8)
	r.context.EnableVertexAttribArray(r.behavior)
	r.context.VertexAttribPointer(r.behavior, 2, webgl.Float, false, 36, 16)
	r.context.EnableVertexAttribArray(r.color)
	r.context.VertexAttribPointer(r.color, 3, webgl.Float, false, 36, 24)
	r.context.Uniform2f(r.mouseLocation, r.mouseX, r.mouseY)
	r.context.Uniform1f(r.timeLocation, r.elapsed)
	r.context.DrawArrays(webgl.Points, 0, swarmParticleCount)
}
