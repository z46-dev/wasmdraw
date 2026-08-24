//go:build js && wasm

package app

import (
	"math"

	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
)

const pathSamples = 320

type polygonRenderer struct {
	context            *webgl.Context
	program            *webgl.Program
	buffer             *webgl.Buffer
	resolutionLocation *webgl.UniformLocation
	positionLocation   uint32
	colorLocation      uint32
	points             []float64
	vertices           []float32
	elapsed            float64
}

func polygonRadius(shape int, angle float64) (radius float64) {
	switch shape {
	case 0:
		radius = 1
	case 1:
		radius = math.Cos(math.Pi/3) / math.Cos(math.Mod(angle+math.Pi/3, 2*math.Pi/3)-math.Pi/3)
	case 2:
		var phase float64 = math.Mod(angle+math.Pi/10, math.Pi/5) / (math.Pi / 5)
		radius = 0.55 + 0.45*math.Abs(phase*2-1)
	case 3:
		radius = math.Cos(math.Pi/6) / math.Cos(math.Mod(angle+math.Pi/6, math.Pi/3)-math.Pi/6)
	default:
		var phase float64 = math.Mod(angle+math.Pi/16, math.Pi/8) / (math.Pi / 8)
		radius = 0.6 + 0.4*math.Abs(phase*2-1)
	}
	return
}

// newPolygonRenderer creates a thick arbitrary-path stroke renderer.
func newPolygonRenderer(context *webgl.Context) (renderer *polygonRenderer, err error) {
	renderer = &polygonRenderer{
		context:  context,
		buffer:   context.CreateBuffer(),
		points:   make([]float64, (pathSamples+1)*2),
		vertices: make([]float32, 0, (pathSamples+1)*12),
	}
	if renderer.program, err = compileProgram(context, shaders.PathVertex, shaders.ColorFragment); err != nil {
		return
	}
	renderer.positionLocation = uint32(context.GetAttribLocation(renderer.program, "position"))
	renderer.colorLocation = uint32(context.GetAttribLocation(renderer.program, "color"))
	renderer.resolutionLocation = context.GetUniformLocation(renderer.program, "resolution")
	return
}

func (r *polygonRenderer) updatePath(width, height float64) {
	var (
		cycle      float64 = math.Mod(r.elapsed*0.35, 5)
		shapeA     int     = int(cycle)
		shapeB     int     = (shapeA + 1) % 5
		blend      float64 = cycle - float64(shapeA)
		centerX    float64 = width * 0.5
		centerY    float64 = height * 0.5
		baseRadius float64 = math.Min(width, height) * 0.3
	)
	blend = blend * blend * (3 - 2*blend)
	for index := range pathSamples + 1 {
		var (
			angle  float64 = float64(index%pathSamples)*2*math.Pi/pathSamples + r.elapsed*0.18
			radius float64 = polygonRadius(shapeA, angle)*(1-blend) + polygonRadius(shapeB, angle)*blend
		)
		r.points[index*2] = centerX + math.Cos(angle)*radius*baseRadius
		r.points[index*2+1] = centerY + math.Sin(angle)*radius*baseRadius
	}
}

func (r *polygonRenderer) updateStroke() {
	r.vertices = r.vertices[:0]
	for index := range pathSamples + 1 {
		var (
			previous int     = (index - 1 + pathSamples) % pathSamples
			next     int     = (index + 1) % pathSamples
			tangentX float64 = r.points[next*2] - r.points[previous*2]
			tangentY float64 = r.points[next*2+1] - r.points[previous*2+1]
			length   float64 = math.Hypot(tangentX, tangentY)
			normalX  float64 = -tangentY / length * 9
			normalY  float64 = tangentX / length * 9
			hue      float64 = float64(index)/pathSamples + r.elapsed*0.08
			red      float32 = float32(0.5 + 0.5*math.Cos(hue*2*math.Pi))
			green    float32 = float32(0.5 + 0.5*math.Cos(hue*2*math.Pi+4.18879))
			blue     float32 = float32(0.5 + 0.5*math.Cos(hue*2*math.Pi+2.09439))
		)
		r.vertices = append(r.vertices,
			float32(r.points[index*2]+normalX), float32(r.points[index*2+1]+normalY), red, green, blue, 1,
			float32(r.points[index*2]-normalX), float32(r.points[index*2+1]-normalY), blue, red, green, 1,
		)
	}
}

// Draw morphs and renders the arbitrary closed path.
func (r *polygonRenderer) Draw(dt, width, height float64) {
	r.elapsed += dt
	r.updatePath(width, height)
	r.updateStroke()
	r.context.UseProgram(r.program)
	r.context.BindBuffer(webgl.ArrayBuffer, r.buffer)
	r.context.BufferDataFloat32(webgl.ArrayBuffer, r.vertices, webgl.StreamDraw)
	r.context.EnableVertexAttribArray(r.positionLocation)
	r.context.VertexAttribPointer(r.positionLocation, 2, webgl.Float, false, 24, 0)
	r.context.EnableVertexAttribArray(r.colorLocation)
	r.context.VertexAttribPointer(r.colorLocation, 4, webgl.Float, false, 24, 8)
	r.context.Uniform2f(r.resolutionLocation, width, height)
	r.context.DrawArrays(webgl.TriangleStrip, 0, len(r.vertices)/6)
}
