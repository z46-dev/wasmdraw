//go:build js && wasm

package main

import (
	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/webgl/example/app"
	"github.com/z46-dev/wasmdraw/webgl2"
)

func main() {
	var (
		canvas               *wasmdraw.CanvasElement
		context              *webgl2.Context
		cube, solar, model   app.Example
		procedural, examples []app.Example
		err                  error
	)

	if canvas, err = wasmdraw.GetCanvasById("canvas", wasmdraw.DefaultOptions()); err != nil {
		panic(err)
	}

	if context, err = webgl2.GetContext(canvas, webgl2.DefaultOptions().WithAlpha(false).WithPreserveDrawingBuffer(true)); err != nil {
		panic(err)
	}

	if cube, err = app.NewCubeExample(canvas, context.Context); err != nil {
		panic(err)
	}

	if solar, err = newSolarExample(canvas, context); err != nil {
		panic(err)
	}
	if model, err = app.NewGLBExample(canvas, context.Context); err != nil {
		panic(err)
	}

	if procedural, err = newProceduralExamples(context); err != nil {
		panic(err)
	}

	examples = append(examples, cube, solar, model)
	examples = append(examples, procedural...)

	if _, err = app.New(canvas, context.Context, examples...); err != nil {
		panic(err)
	}

	select {}
}
