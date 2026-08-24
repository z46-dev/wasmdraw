//go:build js && wasm

package app

import (
	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d"
	"github.com/z46-dev/wasmdraw/webgl"
)

type textTexture struct {
	canvas        *wasmdraw.OffscreenCanvas
	context       *ctx2d.Context
	texture       *webgl.Texture
	width, height float64
	cached        string
}

func newTextTexture(context *webgl.Context, width, height float64) (result *textTexture, err error) {
	result = &textTexture{canvas: wasmdraw.NewOffscreenCanvas(width, height), width: width, height: height}
	if result.context, err = ctx2d.GetOffscreenContext(result.canvas, ctx2d.DefaultOptions()); err != nil {
		return
	}
	result.texture = context.CreateTexture()
	context.BindTexture(webgl.Texture2D, result.texture)
	context.TexParameteri(webgl.Texture2D, webgl.TextureMinFilter, webgl.Linear)
	context.TexParameteri(webgl.Texture2D, webgl.TextureMagFilter, webgl.Linear)
	context.TexParameteri(webgl.Texture2D, webgl.TextureWrapS, webgl.ClampToEdge)
	context.TexParameteri(webgl.Texture2D, webgl.TextureWrapT, webgl.ClampToEdge)
	return
}

func createShowcaseTexture(context *webgl.Context) (result *textTexture, err error) {
	var gradient *ctx2d.CanvasGradient
	if result, err = newTextTexture(context, 1024, 256); err != nil {
		return
	}
	gradient = result.context.CreateLinearGradient(80, 0, 944, 0)
	gradient.AddColorStop(0, "#ff3978").AddColorStop(0.5, "#6df7ff").AddColorStop(1, "#ffd166")
	result.context.Font = "700 96px system-ui, sans-serif"
	result.context.TextAlign = ctx2d.TextAlignCenter
	result.context.TextBaseline = ctx2d.TextBaselineMiddle
	result.context.FillStyle = gradient
	result.context.ShadowColor = "rgba(70, 190, 255, 0.7)"
	result.context.ShadowBlur = 22
	result.context.FillText("Canvas 2D -> WebGL", 512, 112)
	result.context.Font = "28px system-ui, sans-serif"
	result.context.FillStyle = "#ffffff"
	result.context.ShadowBlur = 0
	result.context.FillText("browser-owned texture - zero pixel copies into Go", 512, 196)
	result.upload(context)
	return
}

func (t *textTexture) upload(context *webgl.Context) {
	context.BindTexture(webgl.Texture2D, t.texture)
	context.TexImage2DSource(webgl.Texture2D, 0, webgl.RGBA, webgl.RGBA, webgl.UnsignedByte, t.canvas)
}

// UpdateMetrics redraws and uploads the overlay only when its text changes.
func (t *textTexture) UpdateMetrics(context *webgl.Context, metrics string) {
	if metrics == t.cached {
		return
	}
	t.cached = metrics
	t.context.Font = "12px sans-serif"
	var size ctx2d.TextMetrics = t.context.MeasureText(metrics)
	t.width = size.Width + 4
	t.height = size.ActualBoundingBoxAscent + size.ActualBoundingBoxDescent + 4
	t.canvas.SetSize(t.width, t.height)
	t.context.Font = "12px sans-serif"
	t.context.FillStyle = "#000000"
	t.context.FillRect(0, 0, t.width, t.height)
	t.context.FillStyle = "#ffffff"
	t.context.TextAlign = ctx2d.TextAlignLeft
	t.context.TextBaseline = ctx2d.TextBaselineTop
	t.context.FillText(metrics, 2, 2)
	t.upload(context)
}
