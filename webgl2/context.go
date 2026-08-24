//go:build js && wasm

package webgl2

import (
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/webgl"
)

type (
	Context struct {
		*webgl.Context
		bridge *webgl.Bridge
	}

	Options               = webgl.Options
	Enum                  = webgl.Enum
	Bitfield              = webgl.Bitfield
	Buffer                = webgl.Buffer
	Framebuffer           = webgl.Framebuffer
	Program               = webgl.Program
	Renderbuffer          = webgl.Renderbuffer
	Shader                = webgl.Shader
	Texture               = webgl.Texture
	UniformLocation       = webgl.UniformLocation
	ActiveInfo            = webgl.ActiveInfo
	ShaderPrecisionFormat = webgl.ShaderPrecisionFormat
	Extension             = webgl.Extension
	Size                  = webgl.Size
	Offset                = webgl.Offset

	VertexArray struct {
		value js.Value
		id    uint32
	}

	TransformFeedback struct {
		value js.Value
		id    uint32
	}

	Query struct {
		value js.Value
		id    uint32
	}

	Sampler struct {
		value js.Value
		id    uint32
	}

	Sync struct {
		value js.Value
	}
)

func DefaultOptions() (options *Options) {
	options = webgl.DefaultOptions()
	return
}

// GetContext creates a WebGL2 context with the complete WebGL1-compatible API promoted from webgl.Context.
func GetContext(canvas *wasmdraw.CanvasElement, options *Options) (context *Context, err error) {
	var base *webgl.Context
	if base, err = webgl.NewContext(canvas, "webgl2", options); err == nil {
		context = &Context{Context: base, bridge: webgl.NewBridge(base)}
	}

	return
}
