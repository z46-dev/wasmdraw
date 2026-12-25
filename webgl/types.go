//go:build js && wasm

package webgl

import (
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/internal/command"
)

type (
	Enum     = int
	Bitfield = int
	Size     = int
	Offset   = int

	Context struct {
		canvas      *wasmdraw.CanvasElement
		value       js.Value
		frameLoop   *wasmdraw.FrameLoop
		executor    js.Value
		jsBuffer    js.Value
		commands    *command.Buffer
		recording   bool
		nextID      uint32
		version     int
		gifTextures map[uint32]gifTextureState

		OnFrame           func(dt, width, height float64)
		OnContextLost     func()
		OnContextRestored func()
	}

	gifTextureState struct {
		sourceID uint32
		revision uint64
	}

	Options struct {
		alpha                        *bool
		antialias                    *bool
		depth                        *bool
		failIfMajorPerformanceCaveat *bool
		powerPreference              *string
		premultipliedAlpha           *bool
		preserveDrawingBuffer        *bool
		stencil                      *bool
		desynchronized               *bool
	}

	Buffer struct {
		value js.Value
		id    uint32
	}
	Framebuffer struct {
		value js.Value
		id    uint32
	}
	Program struct {
		value js.Value
		id    uint32
	}
	Renderbuffer struct {
		value js.Value
		id    uint32
	}
	Shader struct {
		value js.Value
		id    uint32
	}
	Texture struct {
		value js.Value
		id    uint32
	}
	UniformLocation struct {
		value js.Value
		id    uint32
	}

	ActiveInfo struct {
		Name string
		Size int
		Type Enum
	}

	ShaderPrecisionFormat struct {
		RangeMin  int
		RangeMax  int
		Precision int
	}

	Extension struct {
		value js.Value
	}
)
