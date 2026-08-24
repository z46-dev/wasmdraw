//go:build js && wasm

package app

import (
	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
	"github.com/z46-dev/wasmdraw/webgl/example/scene"
)

type cubeRenderer struct {
	context         *webgl.Context
	program         *webgl.Program
	vertexBuffer    *webgl.Buffer
	indexBuffer     *webgl.Buffer
	camera          *scene.OrbitCamera
	transform       *webgl.UniformLocation
	position, color uint32
}

// NewCubeExample creates the interactive WebGL cube showcase.
func NewCubeExample(canvas *wasmdraw.CanvasElement, context *webgl.Context) (example Example, err error) {
	var renderer *cubeRenderer = &cubeRenderer{context: context, vertexBuffer: context.CreateBuffer(), indexBuffer: context.CreateBuffer(), camera: scene.NewOrbitCamera(canvas)}
	if renderer.program, err = compileProgram(context, shaders.CubeVertex, shaders.CubeFragment); err != nil {
		return
	}
	renderer.position = uint32(context.GetAttribLocation(renderer.program, "position"))
	renderer.color = uint32(context.GetAttribLocation(renderer.program, "color"))
	renderer.transform = context.GetUniformLocation(renderer.program, "transform")
	context.BindBuffer(webgl.ArrayBuffer, renderer.vertexBuffer)
	context.BufferDataFloat32(webgl.ArrayBuffer, []float32{
		-1, -1, 1, 1, 0.2, 0.25, 1, -1, 1, 1, 0.2, 0.25, 1, 1, 1, 1, 0.2, 0.25, -1, 1, 1, 1, 0.2, 0.25,
		1, -1, -1, 0.2, 0.7, 1, -1, -1, -1, 0.2, 0.7, 1, -1, 1, -1, 0.2, 0.7, 1, 1, 1, -1, 0.2, 0.7, 1,
		-1, 1, 1, 0.4, 1, 0.45, 1, 1, 1, 0.4, 1, 0.45, 1, 1, -1, 0.4, 1, 0.45, -1, 1, -1, 0.4, 1, 0.45,
		-1, -1, -1, 1, 0.75, 0.2, 1, -1, -1, 1, 0.75, 0.2, 1, -1, 1, 1, 0.75, 0.2, -1, -1, 1, 1, 0.75, 0.2,
		1, -1, 1, 0.8, 0.3, 1, 1, -1, -1, 0.8, 0.3, 1, 1, 1, -1, 0.8, 0.3, 1, 1, 1, 1, 0.8, 0.3, 1,
		-1, -1, -1, 0.25, 1, 0.9, -1, -1, 1, 0.25, 1, 0.9, -1, 1, 1, 0.25, 1, 0.9, -1, 1, -1, 0.25, 1, 0.9,
	}, webgl.StaticDraw)
	context.BindBuffer(webgl.ElementArrayBuffer, renderer.indexBuffer)
	context.BufferDataUint16(webgl.ElementArrayBuffer, []uint16{0, 1, 2, 0, 2, 3, 4, 5, 6, 4, 6, 7, 8, 9, 10, 8, 10, 11, 12, 13, 14, 12, 14, 15, 16, 17, 18, 16, 18, 19, 20, 21, 22, 20, 22, 23}, webgl.StaticDraw)
	example = Example{Name: "mouse-orbit 3D cube", Draw: renderer.Draw}
	return
}

func (r *cubeRenderer) Draw(dt, width, height float64, entered bool) {
	var transform scene.Matrix = r.camera.Matrix(dt, width, height, 5)
	r.context.Enable(webgl.DepthTest)
	r.context.Clear(webgl.DepthBufferBit)
	r.context.UseProgram(r.program)
	r.context.BindBuffer(webgl.ArrayBuffer, r.vertexBuffer)
	r.context.BindBuffer(webgl.ElementArrayBuffer, r.indexBuffer)
	r.context.EnableVertexAttribArray(r.position)
	r.context.VertexAttribPointer(r.position, 3, webgl.Float, false, 24, 0)
	r.context.EnableVertexAttribArray(r.color)
	r.context.VertexAttribPointer(r.color, 3, webgl.Float, false, 24, 12)
	r.context.UniformMatrix4fv(r.transform, false, transform[:])
	r.context.DrawElements(webgl.Triangles, 36, webgl.UnsignedShort, 0)
	r.context.Disable(webgl.DepthTest)
}
