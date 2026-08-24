//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d"
	"github.com/z46-dev/wasmdraw/ctx2d/example/src/examples"
)

var (
	metricsCanvas *wasmdraw.OffscreenCanvas
	metricsCtx    *ctx2d.Context
	cachedMetrics string
)

func drawMetrics(metrics string) {
	if metrics == cachedMetrics {
		return
	}

	cachedMetrics = metrics

	metricsCtx.Font = "12px sans-serif"
	metricsCtx.FillStyle = "#FFFFFF"
	metricsCtx.TextAlign = ctx2d.TextAlignLeft
	metricsCtx.TextBaseline = ctx2d.TextBaselineTop

	var (
		textSize      ctx2d.TextMetrics = metricsCtx.MeasureText(metrics)
		width, height float64           = textSize.Width + 2, textSize.ActualBoundingBoxAscent + textSize.ActualBoundingBoxDescent + 2
	)

	metricsCanvas.SetSize(width, height)
	metricsCtx.ClearRect(0, 0, width, height)
	metricsCtx.FillText(metrics, 1, 1)
}

func main() {
	var (
		canvas *wasmdraw.CanvasElement
		ctx    *ctx2d.Context
		err    error
	)

	if canvas, err = wasmdraw.GetCanvasById("canvas", wasmdraw.DefaultOptions()); err != nil {
		panic(err)
	}

	var width, height float64 = canvas.Size()
	fmt.Printf("Canvas is reporting (%.2fx%.2f)\n", width, height)

	if ctx, err = ctx2d.GetContext(canvas, ctx2d.DefaultOptions()); err != nil {
		panic(err)
	}

	metricsCanvas = wasmdraw.NewOffscreenCanvas(width, height)
	if metricsCtx, err = ctx2d.GetOffscreenContext(metricsCanvas, ctx2d.DefaultOptions()); err != nil {
		panic(err)
	}

	var idx int = 0
	canvas.AddEventListener(wasmdraw.EventType_KeyDown, func(e js.Value) (o any) {
		var keyCode = e.Get("code").String()
		fmt.Printf("KeyDown: %s\n", keyCode)

		if keyCode == "Tab" {
			idx++
			idx %= len(examples.Examples)

			e.Call("preventDefault")
		}

		return
	})

	ctx.OnFrame = func(dt, width, height float64) {
		examples.ProvideContext(canvas, ctx)
		examples.Examples[idx](dt, width, height)

		var meanMs, minMs, maxMs float64 = ctx.GetMSPerFrame()
		drawMetrics(fmt.Sprintf("FPS: %d, ms/frame: %.2f (min: %.2f, max: %.2f), %s Example (TAB to switch)", ctx.GetFPS(), meanMs, minMs, maxMs, examples.ExampleNames[idx]))
		var mWidth, mHeight float64 = metricsCanvas.Size()
		ctx.FillStyle = "#000000"
		ctx.FillRect(1, 1, mWidth, mHeight)
		ctx.DrawImage(metricsCanvas, 1, 1)
	}

	select {}
}
