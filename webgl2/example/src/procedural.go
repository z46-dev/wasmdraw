//go:build js && wasm

package main

import (
	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
	"github.com/z46-dev/wasmdraw/webgl/example/app"
	"github.com/z46-dev/wasmdraw/webgl2"
)

type proceduralRenderer struct {
	context    *webgl2.Context
	program    *webgl.Program
	time, mode *webgl.UniformLocation
	elapsed    float64
}

func newProceduralExamples(context *webgl2.Context) (examples []app.Example, err error) {
	var renderer *proceduralRenderer = &proceduralRenderer{context: context}
	if renderer.program, err = compileWebGL2(context, shaders.ProceduralVertex, shaders.ProceduralFragment); err != nil {
		return
	}
	renderer.time = context.GetUniformLocation(renderer.program, "time")
	renderer.mode = context.GetUniformLocation(renderer.program, "mode")
	examples = []app.Example{
		{Name: "WebGL2 50k instanced aurora shards", Draw: func(dt, width, height float64, entered bool) { renderer.Draw(dt, 0) }},
		{Name: "WebGL2 100k procedural star tunnel", Draw: func(dt, width, height float64, entered bool) { renderer.Draw(dt, 1) }},
	}
	return
}

func (r *proceduralRenderer) Draw(dt float64, mode int) {
	r.elapsed += dt
	r.context.UseProgram(r.program).Uniform1f(r.time, r.elapsed).Uniform1i(r.mode, mode)
	if mode == 0 {
		r.context.DrawArraysInstanced(webgl.Triangles, 0, 3, 50_000)
	} else {
		r.context.DrawArrays(webgl.Points, 0, 100_000)
	}
}
