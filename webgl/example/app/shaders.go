//go:build js && wasm

package app

import (
	"strings"

	"github.com/z46-dev/wasmdraw/webgl"
)

// compileProgram compiles and links a shader pair.
func compileProgram(context *webgl.Context, vertexSource, fragmentSource string) (program *webgl.Program, err error) {
	var vertexShader, fragmentShader *webgl.Shader
	if context.Version() >= 2 {
		vertexSource = "#version 300 es\n" + strings.ReplaceAll(strings.ReplaceAll(vertexSource, "attribute", "in"), "varying", "out")
		fragmentSource = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(fragmentSource, "varying", "in"), "gl_FragColor", "fragmentColor"), "texture2D", "texture")
		fragmentSource = "#version 300 es\n" + strings.Replace(fragmentSource, "precision mediump float;", "precision mediump float;\nout vec4 fragmentColor;", 1)
	}
	if vertexShader, err = context.CompileShader(webgl.VertexShader, vertexSource); err != nil {
		return
	}
	if fragmentShader, err = context.CompileShader(webgl.FragmentShader, fragmentSource); err != nil {
		context.DeleteShader(vertexShader)
		return
	}
	program, err = context.LinkProgram(vertexShader, fragmentShader)
	context.DeleteShader(vertexShader)
	context.DeleteShader(fragmentShader)
	return
}
