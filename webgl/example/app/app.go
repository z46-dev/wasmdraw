//go:build js && wasm

package app

import (
	"fmt"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
)

var baseExampleNames = [...]string{"equilateral triangle", "snow", "fireworks", "checker gradients", "mouse swarm particles", "Canvas 2D text texture", "morphing arbitrary path", "stock-photo textured pyramid"}

type (
	Example struct {
		Name   string
		Draw   func(dt, width, height float64, entered bool)
		Status func() string
	}

	Application struct {
		context                                           *webgl.Context
		program                                           *webgl.Program
		buffer                                            *webgl.Buffer
		showcase, metrics                                 *textTexture
		polygon                                           *polygonRenderer
		fireworks                                         *fireworksRenderer
		snow                                              *snowRenderer
		swarm                                             *swarmRenderer
		pyramid                                           Example
		positionLocation                                  uint32
		exampleLocation, resolutionLocation, rectLocation *webgl.UniformLocation
		imageLocation                                     *webgl.UniformLocation
		example, previousExample                          int
		metricsElapsed                                    float64
		additional                                        []Example
		names                                             []string
	}
)

// New creates the shared WebGL showcase and appends renderer-specific examples.
func New(canvas *wasmdraw.CanvasElement, context *webgl.Context, additional ...Example) (app *Application, err error) {
	app = &Application{context: context, previousExample: -1, additional: additional, names: append([]string{}, baseExampleNames[:]...)}
	for _, example := range additional {
		app.names = append(app.names, example.Name)
	}

	if app.program, err = compileProgram(context, shaders.FullscreenVertex, shaders.FullscreenFragment); err != nil {
		return
	}

	app.buffer = context.CreateBuffer()
	context.BindBuffer(webgl.ArrayBuffer, app.buffer)
	context.BufferDataFloat32(webgl.ArrayBuffer, []float32{-1, -1, 1, -1, -1, 1, -1, 1, 1, -1, 1, 1}, webgl.StaticDraw)
	app.positionLocation = uint32(context.GetAttribLocation(app.program, "position"))
	app.exampleLocation = context.GetUniformLocation(app.program, "example")
	app.resolutionLocation = context.GetUniformLocation(app.program, "resolution")
	app.rectLocation = context.GetUniformLocation(app.program, "textureRect")
	app.imageLocation = context.GetUniformLocation(app.program, "image")

	if app.showcase, err = createShowcaseTexture(context); err != nil {
		return
	}

	if app.metrics, err = newTextTexture(context, 1, 1); err != nil {
		return
	}

	if app.polygon, err = newPolygonRenderer(context); err != nil {
		return
	}

	if app.fireworks, err = newFireworksRenderer(context); err != nil {
		return
	}

	if app.snow, err = newSnowRenderer(context); err != nil {
		return
	}

	if app.pyramid, err = NewPyramidExample(canvas, context); err != nil {
		return
	}

	app.swarm, err = newSwarmRenderer(canvas, context)
	context.Enable(webgl.Blend)
	context.BlendFunc(webgl.SrcAlpha, webgl.OneMinusSrcAlpha)
	context.ClearColor(0, 0, 0, 1)
	canvas.AddEventListener(wasmdraw.EventType_KeyDown, func(event js.Value) (result any) {
		if event.Get("code").String() == "Tab" {
			app.example = (app.example + 1) % len(app.names)
			app.metricsElapsed = 0.25
			event.Call("preventDefault")
		}
		return
	})
	context.OnFrame = func(dt, width, height float64) {
		context.Viewport(0, 0, int(width), int(height))
		app.Draw(dt, width, height)
	}
	return
}

func (a *Application) drawFullscreen(example int, texture *webgl.Texture, width, height float64) {
	a.context.UseProgram(a.program)
	a.context.BindBuffer(webgl.ArrayBuffer, a.buffer)
	a.context.EnableVertexAttribArray(a.positionLocation)
	a.context.VertexAttribPointer(a.positionLocation, 2, webgl.Float, false, 0, 0)
	a.context.ActiveTexture(webgl.Texture0)
	a.context.BindTexture(webgl.Texture2D, texture)
	a.context.Uniform1i(a.imageLocation, 0)
	a.context.Uniform1i(a.exampleLocation, example)
	a.context.Uniform2f(a.resolutionLocation, width, height)
	a.context.DrawArrays(webgl.Triangles, 0, 6)
}

func (a *Application) drawMetrics(width, height float64) {
	a.context.UseProgram(a.program)
	a.context.BindBuffer(webgl.ArrayBuffer, a.buffer)
	a.context.EnableVertexAttribArray(a.positionLocation)
	a.context.VertexAttribPointer(a.positionLocation, 2, webgl.Float, false, 0, 0)
	a.context.ActiveTexture(webgl.Texture0)
	a.context.BindTexture(webgl.Texture2D, a.metrics.texture)
	a.context.Uniform1i(a.imageLocation, 0)
	a.context.Uniform1i(a.exampleLocation, 3)
	a.context.Uniform2f(a.resolutionLocation, width, height)
	a.context.Uniform4f(a.rectLocation, 1, height-a.metrics.height-1, a.metrics.width, a.metrics.height)
	a.context.DrawArrays(webgl.Triangles, 0, 6)
}

func (a *Application) Draw(dt, width, height float64) {
	a.metricsElapsed += dt
	if a.metricsElapsed >= 0.25 || a.metrics.cached == "" {
		var mean, minimum, maximum float64 = a.context.GetMSPerFrame()
		a.metrics.UpdateMetrics(a.context, fmt.Sprintf("FPS: %d, ms/frame: %.2f (min: %.2f, max: %.2f), %s Example (TAB to switch)", a.context.GetFPS(), mean, minimum, maximum, a.currentExampleName()))
		a.metricsElapsed = 0
	}
	if a.example != 2 || a.previousExample != 2 {
		a.context.Clear(webgl.ColorBufferBit)
	}
	switch a.example {
	case 0:
		a.drawFullscreen(0, a.showcase.texture, width, height)
	case 1:
		a.snow.Draw(dt, width, height)
	case 2:
		a.fireworks.Draw(dt, width, height, a.previousExample != 2)
	case 3:
		a.drawFullscreen(2, a.showcase.texture, width, height)
	case 4:
		a.swarm.Draw(dt, width, height)
	case 5:
		a.drawFullscreen(1, a.showcase.texture, width, height)
	case 6:
		a.polygon.Draw(dt, width, height)
	case 7:
		a.pyramid.Draw(dt, width, height, a.previousExample != a.example)
	default:
		var example Example = a.additional[a.example-len(baseExampleNames)]
		example.Draw(dt, width, height, a.previousExample != a.example)
	}
	a.drawMetrics(width, height)
	a.previousExample = a.example
}

func (a *Application) currentExampleName() (name string) {
	name = a.names[a.example]
	if a.example >= len(baseExampleNames) {
		var example Example = a.additional[a.example-len(baseExampleNames)]
		if example.Status != nil {
			name = example.Status()
		}
	}
	return
}
