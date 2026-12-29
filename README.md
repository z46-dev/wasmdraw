![Tests](https://img.shields.io/github/actions/workflow/status/z46-dev/wasmdraw/ci.yml?branch=main&event=push&label=CI)
![Made with Golang](https://img.shields.io/badge/-Made_with_Golang-007d9c?logo=go&logoColor=white)

# wasmdraw

`wasmdraw` provides a Go API shaped like the browser's Canvas 2D API while
batching rendering work across the WASM/JavaScript boundary.

Canvas calls made inside `Context.OnFrame` are recorded into a reusable binary
command buffer. When the callback returns, the library copies that buffer to a
persistent JavaScript typed array once and executes the complete batch. There
is no public frame or flush lifecycle.

```go
ctx.OnFrame = func(dt, width, height float64) {
	ctx.ClearRect(0, 0, width, height)
	ctx.FillStyle = "#ff22aa"
	ctx.FillRect(20, 20, 100, 100)
}

// A Go WASM program must remain alive for browser callbacks.
select {}
```

Retained paths live in the `path2d` package:

```go
triangle := path2d.New()
triangle.MoveTo(0, -1)
triangle.LineTo(1, 1)
triangle.LineTo(-1, 1)
triangle.ClosePath()

ctx.Fill(triangle)
```

A path is materialized as a native JavaScript `Path2D` the first time it is
drawn. Later frames send only its numeric handle unless the path changes.

## API coverage

Coverage is described by feature area rather than as a percentage. Browser
APIs contain overloads, legacy aliases, optional extensions, and newer
experimental members, so a raw method count would give a misleading result.

| API | Coverage | Included | Not currently covered |
| --- | --- | --- | --- |
| Canvas 2D | Broad core coverage | Drawing state, transforms, paths and retained `Path2D`, fills/strokes/clipping, text and metrics, gradients/patterns, images, pixel data, hit testing, compositing, shadows, filtering, reset, context attributes, and offscreen canvases | Focus-ring helpers; `Path2D` copy/string constructors and `addPath`; multiple or per-corner `roundRect` radii; and color-space/pixel-format options on image-data operations |
| WebGL | Near-complete WebGL 1 core | Context options and lifecycle, shaders/programs, buffers, attributes, uniforms, textures, framebuffers/renderbuffers, render state, drawing, queries, readback, and extension access | Some JavaScript overload shapes are represented by typed Go methods instead of one-to-one overloads; newer canvas color-management properties are not exposed |
| WebGL2 | Broad WebGL 2 coverage, plus the complete WebGL 1 surface | Vertex arrays, instancing, transform feedback, queries, samplers, uniform buffers, multiple render targets, framebuffer blits/invalidation, multisampling, 3D and immutable textures, unsigned uniforms, non-square matrices, and sync objects | Less-common reflection/indexed-query methods, integer constant vertex-attribute setters, and several typed/source overloads for 3D texture upload and pixel readback |
| GLB | glTF 2.0 scene loading and playback | GLB/glTF buffers and accessors, scenes and node transforms, triangle/line/point primitives, metallic/roughness PBR materials and their textures, embedded/external images, samplers, alpha modes, double-sided materials, skins, morph targets, STEP/LINEAR/CUBICSPLINE animation, and `KHR_texture_transform` | Rendering uses a caller-provided view-projection matrix; material texture slots share the base-color texture coordinate set and transform |

The table tracks API availability, not browser support. A covered call can still
depend on the browser, GPU, texture format, or WebGL extension in use. Frame-time
operations are batched where the binary protocol supports them; synchronous
queries and data transfers deliberately act as ordering barriers.

## Images

Images load and decode in the browser. WASM stores only a numeric resource
handle, so decoded pixels are never copied into Go.

```go
player := wasmdraw.LoadImage("/assets/player.png")
player.OnError = func(err error) { fmt.Println(err) }

ctx.OnFrame = func(dt, width, height float64) {
	// Drawing an image that is not ready yet is a no-op.
	ctx.DrawImage(player, 20, 20)
	ctx.DrawImage(player, 100, 20, 64, 64)
	ctx.DrawImage(player, 0, 0, 32, 32, 200, 20, 64, 64)
}
```

For a decoded, transferable browser resource, use
`wasmdraw.LoadImageBitmap`. Call `Close` when the bitmap is no longer needed.

WebGL and WebGL2 consume the same image sources as textures. Bind a texture,
then upload the browser-owned image without copying its pixels through Go:

```go
var image *wasmdraw.Image = wasmdraw.NewImage()
var texture *webgl.Texture = gl.CreateTexture()
gl.BindTexture(webgl.Texture2D, texture)
gl.TexParameteri(webgl.Texture2D, webgl.TextureMinFilter, webgl.Linear)
gl.TexParameteri(webgl.Texture2D, webgl.TextureMagFilter, webgl.Linear)

image.OnLoad = func() {
	gl.BindTexture(webgl.Texture2D, texture)
	gl.TexImage2DSource(webgl.Texture2D, 0, webgl.RGBA, webgl.RGBA, webgl.UnsignedByte, image)
}

image.SetSrc("/assets/landscape.jpg")
```

The resulting texture can be sampled by a shader on any geometry. The WebGL
and WebGL2 examples include a mouse-orbit pyramid with a different stock photo
on each side. Those four images are stored in `assets/` so the examples work
without fetching image files at runtime; their Unsplash sources are listed in
[`assets/README.md`](assets/README.md).

The Canvas 2D example cycle also includes an animated GIF. The WebGL and WebGL2
pyramid bases use that GIF as an animated texture. `wasmdraw.GIF` decodes and
composites its frames once, then publishes the current frame through a shared
browser canvas source. The sprite is downloaded from
[Pokémon Showdown](https://play.pokemonshowdown.com/sprites/ani/pikachu.gif);
see [`assets/README.md`](assets/README.md) for asset notes.

```go
var animation *wasmdraw.GIF = wasmdraw.LoadGIF("/assets/animation.gif")

ctx.OnFrame = func(dt, width, height float64) {
	ctx.DrawImage(animation, 40, 40, 160, 160)
}

animation.Pause()
animation.Play()
animation.Reverse()
animation.SetSpeed(1.5)
animation.SeekFrame(12)
```

Canvas 2D drawing advances the shared source automatically. WebGL callers can
use `UpdateGIFTexture` once per frame; it allocates the texture on first use
and uploads only when the selected GIF frame changes. GIF URLs must be
same-origin or permit CORS because decoding uses `fetch`.

## OffscreenCanvas

An offscreen context records commands without starting its own animation
loop. When an offscreen canvas is passed to `DrawImage`, its pending commands
are inserted at that exact point in the visible frame's command stream.

```go
layer := wasmdraw.NewOffscreenCanvas(256, 256)
layerCtx, err := ctx2d.GetOffscreenContext(layer, nil)
if err != nil {
	panic(err)
}

layerCtx.FillStyle = "#2255ff"
layerCtx.FillRect(0, 0, 256, 256)

ctx.OnFrame = func(dt, width, height float64) {
	ctx.DrawImage(layer, 0, 0)
}
```

Offscreen and visible commands still use one typed-array copy and one
JavaScript executor call for the complete visible frame.

## Canvas 2D state and queries

Canvas-style properties include text alignment and baseline, compositing,
filtering, shadows, smoothing, line joins/caps/dashes, and advanced text state:

```go
ctx.Font = "600 24px sans-serif"
ctx.TextAlign = ctx2d.TextAlignCenter
ctx.TextBaseline = ctx2d.TextBaselineMiddle
ctx.ShadowColor = "rgba(0, 0, 0, .4)"
ctx.ShadowBlur = 8

metrics := ctx.MeasureText("batched canvas")
ctx.FillText("batched canvas", width/2, height/2)
```

`MeasureText`, hit testing, `GetTransform`, and `GetImageData` are synchronous
browser queries. They submit queued commands first so their results observe the
correct state. Normal drawing remains automatically batched.

`FillStyle` and `StrokeStyle` accept CSS color strings, `CanvasGradient`, and
`CanvasPattern`. ImageData remains browser-owned until `Data` or `SetData`
explicitly copies pixels across the WASM boundary.

## Examples

Each renderer owns an independent example application:

```text
ctx2d/example
webgl/example
webgl2/example
```

Build every application from any working directory with either:

```powershell
./scripts/build.ps1
```

```bash
./scripts/build.bash
```

The Go WASM runtime is stored once at `js/wasm_exec.js`. Serve the repository
root so each example page can load that shared file. The example URLs are:

```text
/ctx2d/example/public/
/webgl/example/public/
/webgl2/example/public/
```

The Canvas 2D application contains the existing example suite plus an
allocation-free, ImageData-based raytraced solar system inspired by the
[original Raytracing Test](https://ray.eparker.dev/). The WebGL application
mirrors the Canvas 2D examples and adds native GPU demos such as a cube, while
WebGL2 extends those examples with WebGL2-only techniques.

## WebGL

The `webgl` package provides the WebGL1-compatible foundation shared by
`webgl2`. It includes context attributes and lifecycle control, browser-owned
resource wrappers, shader diagnostics, programs, buffers, vertex attributes,
uniforms and matrices, textures, framebuffer/renderbuffer operations, render
state, draw calls, extensions, and pixel readback.

```go
gl, err := webgl.GetContext(canvas, webgl.DefaultOptions())
if err != nil {
	panic(err)
}

vertexShader, err := gl.CompileShader(webgl.VertexShader, vertexSource)
fragmentShader, err := gl.CompileShader(webgl.FragmentShader, fragmentSource)
program, err := gl.LinkProgram(vertexShader, fragmentShader)

gl.OnFrame = func(dt, width, height float64) {
	gl.Viewport(0, 0, int(width), int(height))
	gl.Clear(webgl.ColorBufferBit | webgl.DepthBufferBit)
	gl.DrawArrays(webgl.Triangles, 0, 3)
}
```

WebGL calls made inside `OnFrame` use a compact binary command stream for the
frame-time hot path. Viewport/clear/draw calls, resource bindings, scalar
uniforms, and matrices cross from WASM to JavaScript in one copy and one call.
Resource creation, data uploads, compilation, and queries remain synchronous,
which keeps browser errors and returned values correct while moving recurring
work off the expensive boundary.

## GLB models

The `glb` package loads glTF 2.0 `.glb` and `.gltf` files, samples animation
clips, and renders a scene through the WebGL 1 API shared by WebGL 2:

```go
model, err := glb.Load(modelBytes)
if err != nil {
	panic(err)
}

renderer, err := glb.NewRenderer(gl, model)
if err != nil {
	panic(err)
}

renderer.SetAnimation(9) // clip index; use AnimationNames to inspect names
var elapsed float32
gl.OnFrame = func(dt, width, height float64) {
	elapsed += float32(dt)
	if err := renderer.Update(elapsed); err != nil {
		panic(err)
	}
	gl.Viewport(0, 0, int(width), int(height))
	gl.Clear(webgl.ColorBufferBit | webgl.DepthBufferBit)
	renderer.Draw(viewProjection)
}
```

`glb.Open(url)` fetches a glTF or GLB and resolves external buffers and images
relative to that URL. In a browser, a path such as `/assets/model.glb` loads from
the current site; cross-origin assets must allow browser access with CORS. Use
`glb.Load(modelBytes)` when the data is already available. `viewProjection` is a
column-major matrix supplied by the application because glTF cameras and
application camera controls are kept separate. For WebGL2, pass the embedded
base context as `gl.Context` to `glb.NewRenderer`. Call `renderer.Dispose()` when
the model is no longer needed.

The repository's [Pikachu GLB](assets/Pikachu.glb) exercises rigged meshes,
textures, and its 17 animation clips. Its source and the catalogue's
educational-use terms are listed in [`assets/README.md`](assets/README.md).
Both WebGL example pages include this model. Drag to orbit, shift-drag or
right-drag to pan, and use the wheel to zoom; the demo advances through every
animation clip automatically.

The WebGL example uses TAB to switch between a resolution-independent
equilateral triangle, Canvas 2D text composited as a GPU texture, checker
gradients, a thick arbitrary path morphing through circles/polygons/stars, and
GPU-rendered fireworks on an explicitly opaque black surface that retain the
Canvas example's launch, gravity, explosion, and trail behavior. The WebGL
cycle also includes Canvas-parity snow and a 500,000-particle mouse swarm whose
permanent grid is simulated in the vertex shader. A cached Canvas 2D texture
displays FPS and frame-time metrics in the top-left. Text sources automatically
commit pending 2D commands when WebGL consumes them and upload without copying
pixels through Go.

The additional 3D cube uses indexed geometry and depth testing. Dragging the
mouse orbits the camera; releasing it resumes a gentle idle rotation.

All fixed-size frame mutations use the binary proxy. Data uploads and
synchronous queries are ordering barriers: they submit preceding commands,
perform the direct browser call, and allow later frame calls to resume
recording. `webgl2.Context` embeds this context, so all WebGL1-compatible
methods and resource types are immediately available without duplicate
wrappers. WebGL2-only methods and resources live on `webgl2.Context`; a small
low-level bridge shares the executor and resource registry without exposing
unsupported methods on the WebGL1 context.

## WebGL2

`webgl2.Context` promotes the complete WebGL1 surface and adds vertex arrays,
instanced drawing, transform feedback, queries, samplers, uniform-buffer
bindings, multiple draw buffers, framebuffer blits, multisample storage,
3D/array and immutable textures, unsigned uniforms, non-square matrices, and
GPU synchronization. VAO and instanced-draw hot paths use the same binary
executor rather than a second bridge.

The WebGL2 application reuses the full WebGL1 parity suite and cube, then adds
an interactive 3D solar-system diorama that draws its sun, planets, and major
moons from one instanced sphere mesh, 50,000 instanced aurora shards, and a
100,000-point procedural star tunnel. The solar-system camera stays fixed
until dragged so camera motion cannot visually reverse the outer orbits.
