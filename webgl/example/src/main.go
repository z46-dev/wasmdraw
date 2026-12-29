//go:build js && wasm

package main

import (
	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/webgl"
	"github.com/z46-dev/wasmdraw/webgl/example/app"
)

func main() {
	var (
		canvas      *wasmdraw.CanvasElement
		context     *webgl.Context
		cube, model app.Example
		err         error
	)
	if canvas, err = wasmdraw.GetCanvasById("canvas", wasmdraw.DefaultOptions()); err != nil {
		panic(err)
	}
	if context, err = webgl.GetContext(canvas, webgl.DefaultOptions().WithAlpha(false).WithPreserveDrawingBuffer(true)); err != nil {
		panic(err)
	}
	if cube, err = app.NewCubeExample(canvas, context); err != nil {
		panic(err)
	}
	if model, err = app.NewGLBExample(canvas, context); err != nil {
		panic(err)
	}
	if _, err = app.New(canvas, context, cube, model); err != nil {
		panic(err)
	}
	select {}
}
