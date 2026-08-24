//go:build js && wasm

package webgl

import (
	"fmt"
	"syscall/js"
)

// CompileShader compiles source and returns the browser diagnostic on failure.
func (c *Context) CompileShader(shaderType Enum, source string) (shader *Shader, err error) {
	if shader = c.CreateShader(shaderType); shader == nil {
		err = fmt.Errorf("webgl: browser could not create shader")
		return
	}

	c.ShaderSource(shader, source)
	c.call("compileShader", shader.value)
	if !c.call("getShaderParameter", shader.value, CompileStatus).Bool() {
		err = fmt.Errorf("webgl: shader compilation failed: %s", c.GetShaderInfoLog(shader))
		c.DeleteShader(shader)
		shader = nil
	}

	return
}

func (c *Context) ShaderSource(shader *Shader, source string) (self *Context) {
	c.call("shaderSource", shader.value, source)
	self = c
	return
}

func (c *Context) GetShaderInfoLog(shader *Shader) (log string) {
	log = c.call("getShaderInfoLog", shader.value).String()
	return
}

func (c *Context) AttachShader(program *Program, shader *Shader) (self *Context) {
	c.call("attachShader", program.value, shader.value)
	self = c
	return
}

func (c *Context) DetachShader(program *Program, shader *Shader) (self *Context) {
	c.call("detachShader", program.value, shader.value)
	self = c
	return
}

func (c *Context) BindAttribLocation(program *Program, index uint32, name string) (self *Context) {
	c.call("bindAttribLocation", program.value, index, name)
	self = c
	return
}

// LinkProgram links a program and returns the browser diagnostic on failure.
func (c *Context) LinkProgram(shaders ...*Shader) (program *Program, err error) {
	if program = c.CreateProgram(); program == nil {
		err = fmt.Errorf("webgl: browser could not create program")
		return
	}

	for _, shader := range shaders {
		c.AttachShader(program, shader)
	}

	c.call("linkProgram", program.value)
	if !c.call("getProgramParameter", program.value, LinkStatus).Bool() {
		err = fmt.Errorf("webgl: program linking failed: %s", c.GetProgramInfoLog(program))
		c.DeleteProgram(program)
		program = nil
	}

	return
}

func (c *Context) GetProgramInfoLog(program *Program) (log string) {
	log = c.call("getProgramInfoLog", program.value).String()
	return
}

func (c *Context) UseProgram(program *Program) (self *Context) {
	var value any
	var id uint32
	if program != nil {
		value = program.value
		id = program.id
	}

	if !c.recordU32(byte(opUseProgram), id) {
		c.value.Call("useProgram", value)
	}
	self = c
	return
}

func (c *Context) ValidateProgram(program *Program) (valid bool) {
	c.call("validateProgram", program.value)
	valid = c.call("getProgramParameter", program.value, ValidateStatus).Bool()
	return
}

func (c *Context) GetAttribLocation(program *Program, name string) (location int) {
	location = c.call("getAttribLocation", program.value, name).Int()
	return
}

func (c *Context) GetUniformLocation(program *Program, name string) (location *UniformLocation) {
	var value js.Value = c.call("getUniformLocation", program.value, name)
	if !value.IsNull() {
		location = &UniformLocation{value: value, id: c.registerResource(value)}
	}

	return
}
