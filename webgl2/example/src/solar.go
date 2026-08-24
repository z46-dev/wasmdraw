//go:build js && wasm

package main

import (
	"math"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
	"github.com/z46-dev/wasmdraw/webgl/example/app"
	"github.com/z46-dev/wasmdraw/webgl/example/scene"
	"github.com/z46-dev/wasmdraw/webgl2"
)

type solarRenderer struct {
	context                                   *webgl2.Context
	program                                   *webgl.Program
	orbitProgram                              *webgl.Program
	array                                     *webgl2.VertexArray
	vertexBuffer, indexBuffer, instanceBuffer *webgl.Buffer
	orbitBuffer                               *webgl.Buffer
	viewProjection, time                      *webgl.UniformLocation
	orbitViewProjection                       *webgl.UniformLocation
	camera                                    *scene.OrbitCamera
	indexCount                                int
	orbitVertexCount                          int
	bodyCount                                 int
	elapsed                                   float64
}

func compileWebGL2(context *webgl2.Context, vertexSource, fragmentSource string) (program *webgl.Program, err error) {
	var vertex, fragment *webgl.Shader
	if vertex, err = context.CompileShader(webgl.VertexShader, vertexSource); err != nil {
		return
	}
	if fragment, err = context.CompileShader(webgl.FragmentShader, fragmentSource); err != nil {
		context.DeleteShader(vertex)
		return
	}
	program, err = context.LinkProgram(vertex, fragment)
	context.DeleteShader(vertex)
	context.DeleteShader(fragment)
	return
}

func sphereMesh(columns, rows int) (vertices []float32, indices []uint16) {
	for row := range rows + 1 {
		var latitude float64 = float64(row) * math.Pi / float64(rows)
		for column := range columns + 1 {
			var longitude float64 = float64(column) * 2 * math.Pi / float64(columns)
			var x, y, z float32 = float32(math.Sin(latitude) * math.Cos(longitude)), float32(math.Cos(latitude)), float32(math.Sin(latitude) * math.Sin(longitude))
			vertices = append(vertices, x, y, z, x, y, z)
		}
	}
	for row := range rows {
		for column := range columns {
			var first uint16 = uint16(row*(columns+1) + column)
			var second uint16 = first + uint16(columns+1)
			indices = append(indices, first, second, first+1, second, second+1, first+1)
		}
	}
	return
}

func newSolarExample(canvas *wasmdraw.CanvasElement, context *webgl2.Context) (example app.Example, err error) {
	var renderer *solarRenderer = &solarRenderer{context: context, array: context.CreateVertexArray(), vertexBuffer: context.CreateBuffer(), indexBuffer: context.CreateBuffer(), instanceBuffer: context.CreateBuffer(), orbitBuffer: context.CreateBuffer(), camera: scene.NewOrbitCamera(canvas).WithIdleRotation(false)}
	if renderer.program, err = compileWebGL2(context, shaders.SolarVertex, shaders.SolarFragment); err != nil {
		return
	}
	if renderer.orbitProgram, err = compileWebGL2(context, shaders.OrbitVertex, shaders.OrbitFragment); err != nil {
		return
	}
	renderer.viewProjection = context.GetUniformLocation(renderer.program, "viewProjection")
	renderer.time = context.GetUniformLocation(renderer.program, "time")
	renderer.orbitViewProjection = context.GetUniformLocation(renderer.orbitProgram, "viewProjection")
	var vertices []float32
	var indices []uint16
	vertices, indices = sphereMesh(28, 18)
	renderer.indexCount = len(indices)
	context.BindVertexArray(renderer.array)
	context.BindBuffer(webgl.ArrayBuffer, renderer.vertexBuffer)
	context.BufferDataFloat32(webgl.ArrayBuffer, vertices, webgl.StaticDraw)
	context.EnableVertexAttribArray(0).VertexAttribPointer(0, 3, webgl.Float, false, 24, 0)
	context.EnableVertexAttribArray(1).VertexAttribPointer(1, 3, webgl.Float, false, 24, 12)
	context.BindBuffer(webgl.ElementArrayBuffer, renderer.indexBuffer)
	context.BufferDataUint16(webgl.ElementArrayBuffer, indices, webgl.StaticDraw)
	context.BindBuffer(webgl.ArrayBuffer, renderer.instanceBuffer)
	var bodyData []float32 = []float32{
		// Local orbit, color/size, and parent orbit. Planets have no parent orbit.
		0, 0, 0, 0, 1, 0.62, 0.12, 1.35, 0, 0, 0, 0,
		2.1, 1.7, 0.3, 0.025, 0.55, 0.52, 0.48, 0.22, 0, 0, 0, 0,
		3, 1.25, 1.1, 0.04, 0.95, 0.56, 0.22, 0.31, 0, 0, 0, 0,
		4, 1, 2.3, 0.02, 0.18, 0.46, 1, 0.34, 0, 0, 0, 0,
		5.1, 0.8, 3.4, 0.035, 0.92, 0.28, 0.12, 0.27, 0, 0, 0, 0,
		6.6, 0.54, 0.7, 0.055, 0.86, 0.57, 0.31, 0.72, 0, 0, 0, 0,
		8.4, 0.4, 2, 0.045, 0.86, 0.75, 0.42, 0.61, 0, 0, 0, 0,
		10, 0.22, 4.3, 0.03, 0.32, 0.72, 0.92, 0.48, 0, 0, 0, 0,
		11.4, 0.18, 5.2, 0.05, 0.22, 0.34, 0.88, 0.45, 0, 0, 0, 0,
		// Prominent moons inherit their planet's orbit and use strongly tilted local planes.
		0.72, 3.2, 0.4, 0.75, 0.78, 0.8, 0.86, 0.13, 4, 1, 2.3, 0.02,
		0.48, 5.4, 1.2, 1.15, 0.74, 0.63, 0.5, 0.1, 5.1, 0.8, 3.4, 0.035,
		0.7, 3.5, 2.7, -0.65, 0.62, 0.66, 0.7, 0.09, 5.1, 0.8, 3.4, 0.035,
		0.92, 2.8, 0.1, 0.3, 1, 0.76, 0.32, 0.14, 6.6, 0.54, 0.7, 0.055,
		1.22, 2.1, 2.2, -0.4, 0.72, 0.76, 0.82, 0.16, 6.6, 0.54, 0.7, 0.055,
		1.56, 1.55, 4.4, 0.9, 0.66, 0.58, 0.45, 0.2, 6.6, 0.54, 0.7, 0.055,
		1.08, 1.3, 1.8, 0.22, 0.9, 0.68, 0.38, 0.2, 8.4, 0.4, 2, 0.045,
		0.92, 1.7, 3.1, 1.35, 0.68, 0.72, 0.8, 0.15, 10, 0.22, 4.3, 0.03,
		0.86, 1.45, 5.4, -0.8, 0.62, 0.68, 0.76, 0.15, 11.4, 0.18, 5.2, 0.05,
	}
	renderer.bodyCount = len(bodyData) / 12
	context.BufferDataFloat32(webgl.ArrayBuffer, bodyData, webgl.StaticDraw)
	context.EnableVertexAttribArray(2).VertexAttribPointer(2, 4, webgl.Float, false, 48, 0)
	context.VertexAttribDivisor(2, 1)
	context.EnableVertexAttribArray(3).VertexAttribPointer(3, 4, webgl.Float, false, 48, 16)
	context.VertexAttribDivisor(3, 1)
	context.EnableVertexAttribArray(4).VertexAttribPointer(4, 4, webgl.Float, false, 48, 32)
	context.VertexAttribDivisor(4, 1)
	context.BindVertexArray(nil)
	var orbitVertices []float32
	var orbitData [][2]float64 = [][2]float64{{2.1, 0.025}, {3, 0.04}, {4, 0.02}, {5.1, 0.035}, {6.6, 0.055}, {8.4, 0.045}, {10, 0.03}, {11.4, 0.05}}
	for _, orbit := range orbitData {
		for segment := range 192 {
			var angleA float64 = float64(segment) * 2 * math.Pi / 192
			var angleB float64 = float64(segment+1) * 2 * math.Pi / 192
			orbitVertices = append(orbitVertices,
				float32(math.Cos(angleA)*orbit[0]), float32(math.Sin(angleA)*orbit[0]*math.Sin(orbit[1])), float32(math.Sin(angleA)*orbit[0]*math.Cos(orbit[1])),
				float32(math.Cos(angleB)*orbit[0]), float32(math.Sin(angleB)*orbit[0]*math.Sin(orbit[1])), float32(math.Sin(angleB)*orbit[0]*math.Cos(orbit[1])),
			)
		}
	}
	renderer.orbitVertexCount = len(orbitVertices) / 3
	context.BindBuffer(webgl.ArrayBuffer, renderer.orbitBuffer)
	context.BufferDataFloat32(webgl.ArrayBuffer, orbitVertices, webgl.StaticDraw)
	example = app.Example{Name: "WebGL2 instanced solar-system diorama", Draw: renderer.Draw}
	return
}

func (r *solarRenderer) Draw(dt, width, height float64, entered bool) {
	r.elapsed += dt
	var transform scene.Matrix = r.camera.Matrix(dt, width, height, 19)
	r.context.Enable(webgl.DepthTest).Clear(webgl.DepthBufferBit)
	r.context.DepthMask(false)
	r.context.UseProgram(r.orbitProgram)
	r.context.BindBuffer(webgl.ArrayBuffer, r.orbitBuffer)
	r.context.EnableVertexAttribArray(0).VertexAttribPointer(0, 3, webgl.Float, false, 12, 0)
	r.context.UniformMatrix4fv(r.orbitViewProjection, false, transform[:])
	r.context.DrawArrays(webgl.Lines, 0, r.orbitVertexCount)
	r.context.DepthMask(true)
	r.context.UseProgram(r.program)
	r.context.BindVertexArray(r.array)
	r.context.UniformMatrix4fv(r.viewProjection, false, transform[:]).Uniform1f(r.time, r.elapsed)
	r.context.DrawElementsInstanced(webgl.Triangles, r.indexCount, webgl.UnsignedShort, 0, r.bodyCount)
	r.context.BindVertexArray(nil).Disable(webgl.DepthTest)
}
