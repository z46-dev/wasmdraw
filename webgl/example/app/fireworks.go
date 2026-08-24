//go:build js && wasm

package app

import (
	"math"
	"math/rand/v2"

	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
)

type fireworksRenderer struct {
	context                                            *webgl.Context
	particleProgram, fadeProgram                       *webgl.Program
	particleBuffer, fadeBuffer                         *webgl.Buffer
	particleResolution, fadeResolution                 *webgl.UniformLocation
	particlePosition, particleRadius, particleColor    uint32
	fadePosition, fadeColor                            uint32
	x, y, radius, velocityX, velocityY, velocityRadius []float64
	red, green, blue                                   []float32
	explodes                                           []bool
	vertices                                           []float32
	fadeWidth, fadeHeight                              float64
	fadeAlpha                                          float32
}

// newFireworksRenderer creates the GPU renderer for Canvas-parity fireworks.
func newFireworksRenderer(context *webgl.Context) (renderer *fireworksRenderer, err error) {
	renderer = &fireworksRenderer{context: context, particleBuffer: context.CreateBuffer(), fadeBuffer: context.CreateBuffer()}
	if renderer.particleProgram, err = compileProgram(context, shaders.ParticleVertex, shaders.ParticleFragment); err != nil {
		return
	}
	if renderer.fadeProgram, err = compileProgram(context, shaders.PathVertex, shaders.ColorFragment); err != nil {
		return
	}
	renderer.particlePosition = uint32(context.GetAttribLocation(renderer.particleProgram, "position"))
	renderer.particleRadius = uint32(context.GetAttribLocation(renderer.particleProgram, "radius"))
	renderer.particleColor = uint32(context.GetAttribLocation(renderer.particleProgram, "color"))
	renderer.particleResolution = context.GetUniformLocation(renderer.particleProgram, "resolution")
	renderer.fadePosition = uint32(context.GetAttribLocation(renderer.fadeProgram, "position"))
	renderer.fadeColor = uint32(context.GetAttribLocation(renderer.fadeProgram, "color"))
	renderer.fadeResolution = context.GetUniformLocation(renderer.fadeProgram, "resolution")
	return
}

func (r *fireworksRenderer) add(x, y, radius, velocityX, velocityY, velocityRadius float64, red, green, blue float32, explodes bool) {
	r.x = append(r.x, x)
	r.y = append(r.y, y)
	r.radius = append(r.radius, radius)
	r.velocityX = append(r.velocityX, velocityX)
	r.velocityY = append(r.velocityY, velocityY)
	r.velocityRadius = append(r.velocityRadius, velocityRadius)
	r.red = append(r.red, red)
	r.green = append(r.green, green)
	r.blue = append(r.blue, blue)
	r.explodes = append(r.explodes, explodes)
}

func (r *fireworksRenderer) remove(index int) {
	var last int = len(r.x) - 1
	r.x[index], r.y[index], r.radius[index] = r.x[last], r.y[last], r.radius[last]
	r.velocityX[index], r.velocityY[index], r.velocityRadius[index] = r.velocityX[last], r.velocityY[last], r.velocityRadius[last]
	r.red[index], r.green[index], r.blue[index], r.explodes[index] = r.red[last], r.green[last], r.blue[last], r.explodes[last]
	r.x, r.y, r.radius = r.x[:last], r.y[:last], r.radius[:last]
	r.velocityX, r.velocityY, r.velocityRadius = r.velocityX[:last], r.velocityY[:last], r.velocityRadius[:last]
	r.red, r.green, r.blue, r.explodes = r.red[:last], r.green[:last], r.blue[:last], r.explodes[:last]
}

func (r *fireworksRenderer) explode(index int) {
	var count int = 6 + rand.IntN(48)
	for particle := range count {
		var (
			angle float64 = float64(particle) * math.Pi * 2 / float64(count)
			speed float64 = 32 + rand.Float64()*8
		)
		r.add(r.x[index], r.y[index], 1+rand.Float64()*2, math.Cos(angle)*speed, math.Sin(angle)*speed, -(0.5 + 0.5*rand.Float64()), r.red[index], r.green[index], r.blue[index], false)
	}
}

func (r *fireworksRenderer) update(dt, width, height float64) {
	if rand.Float64() < 0.025 {
		r.add(rand.Float64()*width, height, 2+rand.Float64()*2, float64(rand.IntN(20)-10)*2, -float64(rand.IntN(50)+50)*2, 0, rand.Float32(), rand.Float32(), rand.Float32(), true)
	}
	for index := len(r.x) - 1; index >= 0; index-- {
		r.x[index] += r.velocityX[index] * dt
		r.y[index] += r.velocityY[index] * dt
		r.radius[index] += r.velocityRadius[index] * dt
		r.velocityY[index] += 9.81 * dt * 2
		if r.explodes[index] && r.velocityY[index] > 0 {
			r.explode(index)
			r.remove(index)
		} else if r.radius[index] <= 0 {
			r.remove(index)
		}
	}
}

func (r *fireworksRenderer) drawFade(width, height float64, reset bool) {
	var alpha float32 = 0.1
	if reset || width != r.fadeWidth || height != r.fadeHeight {
		alpha = 1
	}
	r.context.UseProgram(r.fadeProgram)
	r.context.BindBuffer(webgl.ArrayBuffer, r.fadeBuffer)
	if width != r.fadeWidth || height != r.fadeHeight || alpha != r.fadeAlpha {
		r.context.BufferDataFloat32(webgl.ArrayBuffer, []float32{
			0, 0, 0, 0, 0, alpha, float32(width), 0, 0, 0, 0, alpha, 0, float32(height), 0, 0, 0, alpha,
			0, float32(height), 0, 0, 0, alpha, float32(width), 0, 0, 0, 0, alpha, float32(width), float32(height), 0, 0, 0, alpha,
		}, webgl.StaticDraw)
		r.fadeWidth, r.fadeHeight, r.fadeAlpha = width, height, alpha
	}
	r.context.EnableVertexAttribArray(r.fadePosition)
	r.context.VertexAttribPointer(r.fadePosition, 2, webgl.Float, false, 24, 0)
	r.context.EnableVertexAttribArray(r.fadeColor)
	r.context.VertexAttribPointer(r.fadeColor, 4, webgl.Float, false, 24, 8)
	r.context.Uniform2f(r.fadeResolution, width, height)
	r.context.DrawArrays(webgl.Triangles, 0, 6)
}

// Draw updates and renders the same launch/explosion particles as Canvas 2D.
func (r *fireworksRenderer) Draw(dt, width, height float64, reset bool) {
	r.update(dt, width, height)
	r.drawFade(width, height, reset)
	r.vertices = r.vertices[:0]
	for index := range r.x {
		r.vertices = append(r.vertices, float32(r.x[index]), float32(r.y[index]), float32(r.radius[index]), r.red[index], r.green[index], r.blue[index])
	}
	r.context.UseProgram(r.particleProgram)
	r.context.BindBuffer(webgl.ArrayBuffer, r.particleBuffer)
	r.context.BufferDataFloat32(webgl.ArrayBuffer, r.vertices, webgl.StreamDraw)
	r.context.EnableVertexAttribArray(r.particlePosition)
	r.context.VertexAttribPointer(r.particlePosition, 2, webgl.Float, false, 24, 0)
	r.context.EnableVertexAttribArray(r.particleRadius)
	r.context.VertexAttribPointer(r.particleRadius, 1, webgl.Float, false, 24, 8)
	r.context.EnableVertexAttribArray(r.particleColor)
	r.context.VertexAttribPointer(r.particleColor, 3, webgl.Float, false, 24, 12)
	r.context.Uniform2f(r.particleResolution, width, height)
	r.context.DrawArrays(webgl.Points, 0, len(r.x))
}
