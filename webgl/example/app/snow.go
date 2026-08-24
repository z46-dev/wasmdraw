//go:build js && wasm

package app

import (
	"math/rand/v2"

	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
)

const snowflakeLimit = 8192

type snowRenderer struct {
	context                          *webgl.Context
	program                          *webgl.Program
	buffer                           *webgl.Buffer
	resolution                       *webgl.UniformLocation
	position, radius, color          uint32
	x, y, size, velocityX, velocityY []float64
	vertices                         []float32
}

func newSnowRenderer(context *webgl.Context) (renderer *snowRenderer, err error) {
	renderer = &snowRenderer{context: context, buffer: context.CreateBuffer()}
	if renderer.program, err = compileProgram(context, shaders.ParticleVertex, shaders.ParticleFragment); err != nil {
		return
	}
	renderer.position = uint32(context.GetAttribLocation(renderer.program, "position"))
	renderer.radius = uint32(context.GetAttribLocation(renderer.program, "radius"))
	renderer.color = uint32(context.GetAttribLocation(renderer.program, "color"))
	renderer.resolution = context.GetUniformLocation(renderer.program, "resolution")
	return
}

func (r *snowRenderer) reset(index int, width float64) {
	r.x[index] = rand.Float64() * width
	r.y[index] = -10
	r.size[index] = float64(rand.IntN(3) + 1)
	r.velocityX[index] = float64(rand.IntN(20) - 10)
	r.velocityY[index] = float64(rand.IntN(50) + 50)
}

// Draw updates and renders the Canvas-parity snow simulation.
func (r *snowRenderer) Draw(dt, width, height float64) {
	if len(r.x) < snowflakeLimit && rand.Float64() < 0.1 {
		r.x, r.y, r.size = append(r.x, 0), append(r.y, 0), append(r.size, 0)
		r.velocityX, r.velocityY = append(r.velocityX, 0), append(r.velocityY, 0)
		r.reset(len(r.x)-1, width)
	}
	r.vertices = r.vertices[:0]
	for index := range r.x {
		r.x[index] += r.velocityX[index] * dt
		r.y[index] += r.velocityY[index] * dt
		if r.y[index]+r.size[index] > height {
			r.reset(index, width)
		}
		r.vertices = append(r.vertices, float32(r.x[index]), float32(r.y[index]), float32(r.size[index]), 1, 1, 1)
	}
	r.context.UseProgram(r.program)
	r.context.BindBuffer(webgl.ArrayBuffer, r.buffer)
	r.context.BufferDataFloat32(webgl.ArrayBuffer, r.vertices, webgl.StreamDraw)
	r.context.EnableVertexAttribArray(r.position)
	r.context.VertexAttribPointer(r.position, 2, webgl.Float, false, 24, 0)
	r.context.EnableVertexAttribArray(r.radius)
	r.context.VertexAttribPointer(r.radius, 1, webgl.Float, false, 24, 8)
	r.context.EnableVertexAttribArray(r.color)
	r.context.VertexAttribPointer(r.color, 3, webgl.Float, false, 24, 12)
	r.context.Uniform2f(r.resolution, width, height)
	r.context.DrawArrays(webgl.Points, 0, len(r.x))
}
