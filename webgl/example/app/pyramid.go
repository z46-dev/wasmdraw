//go:build js && wasm

package app

import (
	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
	"github.com/z46-dev/wasmdraw/webgl/example/scene"
)

type pyramidRenderer struct {
	context      *webgl.Context
	program      *webgl.Program
	vertexBuffer *webgl.Buffer
	textures     [5]*webgl.Texture
	images       [4]*wasmdraw.Image
	baseGIF      *wasmdraw.GIF
	camera       *scene.OrbitCamera
	transform    *webgl.UniformLocation
	image        *webgl.UniformLocation
	position, uv uint32
	uploaded     [4]bool
}

// NewPyramidExample creates a textured pyramid with four sides and a base.
func NewPyramidExample(canvas *wasmdraw.CanvasElement, context *webgl.Context) (example Example, err error) {
	var renderer *pyramidRenderer = &pyramidRenderer{
		context:      context,
		vertexBuffer: context.CreateBuffer(),
		camera:       scene.NewOrbitCamera(canvas),
	}

	if renderer.program, err = compileProgram(context, shaders.PyramidVertex, shaders.PyramidFragment); err != nil {
		return
	}

	renderer.position = uint32(context.GetAttribLocation(renderer.program, "position"))
	renderer.uv = uint32(context.GetAttribLocation(renderer.program, "textureCoordinate"))
	renderer.transform = context.GetUniformLocation(renderer.program, "transform")
	renderer.image = context.GetUniformLocation(renderer.program, "image")
	context.BindBuffer(webgl.ArrayBuffer, renderer.vertexBuffer)
	context.BufferDataFloat32(webgl.ArrayBuffer, []float32{
		0, 1.35, 0, 0.5, 1, 1, -1, 1, 0, 0, -1, -1, 1, 1, 0,
		0, 1.35, 0, 0.5, 1, -1, -1, 1, 0, 0, -1, -1, -1, 1, 0,
		0, 1.35, 0, 0.5, 1, -1, -1, -1, 0, 0, 1, -1, -1, 1, 0,
		0, 1.35, 0, 0.5, 1, 1, -1, -1, 0, 0, 1, -1, 1, 1, 0,
		1, -1, 1, 1, 1, -1, -1, 1, 0, 1, -1, -1, -1, 0, 0,
		1, -1, 1, 1, 1, -1, -1, -1, 0, 0, 1, -1, -1, 1, 0,
	}, webgl.StaticDraw)

	for index, path := range [...]string{
		"../../../assets/forest.jpg",
		"../../../assets/coast.jpg",
		"../../../assets/mountains.jpg",
		"../../../assets/desert.jpg",
	} {
		renderer.images[index] = wasmdraw.LoadImage(path)
		renderer.textures[index] = context.CreateTexture()
	}
	renderer.baseGIF = wasmdraw.LoadGIF("../../../assets/pikachu.gif")
	renderer.textures[4] = context.CreateTexture()

	example = Example{Name: "photo pyramid + animated GIF base", Draw: renderer.Draw}
	return
}

func (r *pyramidRenderer) Draw(dt, width, height float64, entered bool) {
	var transform scene.Matrix = r.camera.Matrix(dt, width, height, 5.5)
	r.context.Enable(webgl.DepthTest)
	r.context.Clear(webgl.DepthBufferBit)
	r.context.UseProgram(r.program)
	r.context.BindBuffer(webgl.ArrayBuffer, r.vertexBuffer)
	r.context.EnableVertexAttribArray(r.position)
	r.context.VertexAttribPointer(r.position, 3, webgl.Float, false, 20, 0)
	r.context.EnableVertexAttribArray(r.uv)
	r.context.VertexAttribPointer(r.uv, 2, webgl.Float, false, 20, 12)
	r.context.UniformMatrix4fv(r.transform, false, transform[:])
	r.context.Uniform1i(r.image, 0)
	r.context.ActiveTexture(webgl.Texture0)
	for index, image := range r.images {
		if !image.Source.Ready() {
			continue
		}

		r.context.BindTexture(webgl.Texture2D, r.textures[index])
		if !r.uploaded[index] {
			r.context.TexParameteri(webgl.Texture2D, webgl.TextureMinFilter, webgl.Linear)
			r.context.TexParameteri(webgl.Texture2D, webgl.TextureMagFilter, webgl.Linear)
			r.context.TexParameteri(webgl.Texture2D, webgl.TextureWrapS, webgl.ClampToEdge)
			r.context.TexParameteri(webgl.Texture2D, webgl.TextureWrapT, webgl.ClampToEdge)
			r.context.TexImage2DSource(webgl.Texture2D, 0, webgl.RGBA, webgl.RGBA, webgl.UnsignedByte, image)
			r.uploaded[index] = true
		}
		r.context.DrawArrays(webgl.Triangles, int(index*3), 3)
	}
	if r.baseGIF.Source.Ready() {
		r.context.UpdateGIFTexture(r.textures[4], r.baseGIF)
		r.context.DrawArrays(webgl.Triangles, 12, 6)
	}

	r.context.Disable(webgl.DepthTest)
}
