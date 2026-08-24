//go:build js && wasm

package ctx2d

import (
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d/command"
)

type (
	ColorSpace string

	Context struct {
		canvas         canvasSurface
		context        js.Value
		executor       js.Value
		jsBuffer       js.Value
		commands       *command.Buffer
		frameLoop      *wasmdraw.FrameLoop
		canvasRevision uint64
		targetID       uint32
		offscreen      bool
		pathVersions   map[uint32]int
		stateStack     []drawingState
		emitted        drawingState

		// Settable properties
		FillStyle                any
		StrokeStyle              any
		LineWidth                float64
		GlobalAlpha              float64
		Font                     string
		Direction                string
		Filter                   string
		FontKerning              string
		FontStretch              string
		FontVariantCaps          string
		GlobalCompositeOperation string
		ImageSmoothingEnabled    bool
		ImageSmoothingQuality    string
		LetterSpacing            string
		LineCap                  string
		LineDashOffset           float64
		LineJoin                 string
		MiterLimit               float64
		ShadowBlur               float64
		ShadowColor              string
		ShadowOffsetX            float64
		ShadowOffsetY            float64
		TextAlign                string
		TextBaseline             string
		TextRendering            string
		WordSpacing              string
		lineDash                 []float64

		// OnFrame is called by requestAnimationFrame. dt is measured in seconds.
		// The command buffer is submitted automatically when it returns.
		OnFrame func(dt, width, height float64)
	}

	canvasSurface interface {
		Size() (float64, float64)
		Revision() uint64
	}

	drawingState struct {
		fillStyle, strokeStyle                                       any
		lineWidth, globalAlpha                                       float64
		font                                                         string
		direction, filter, fontKerning, fontStretch, fontVariantCaps string
		globalCompositeOperation                                     string
		imageSmoothingEnabled                                        bool
		imageSmoothingQuality, letterSpacing, lineCap                string
		lineDashOffset                                               float64
		lineJoin                                                     string
		miterLimit, shadowBlur                                       float64
		shadowColor                                                  string
		shadowOffsetX, shadowOffsetY                                 float64
		textAlign, textBaseline, textRendering, wordSpacing          string
		lineDash                                                     []float64
	}

	TextMetrics struct {
		Width                    float64
		ActualBoundingBoxLeft    float64
		ActualBoundingBoxRight   float64
		ActualBoundingBoxAscent  float64
		ActualBoundingBoxDescent float64
		FontBoundingBoxAscent    float64
		FontBoundingBoxDescent   float64
		EmHeightAscent           float64
		EmHeightDescent          float64
		HangingBaseline          float64
		AlphabeticBaseline       float64
		IdeographicBaseline      float64
	}

	DOMMatrix struct {
		A, B, C, D, E, F float64
	}

	ContextAttributes struct {
		Alpha, Desynchronized, WillReadFrequently bool
		ColorSpace                                string
	}

	CanvasGradient struct {
		id    uint32
		value js.Value
	}

	CanvasPattern struct {
		id    uint32
		value js.Value
	}

	ImageData struct {
		id                        uint32
		value, data, executor     js.Value
		byteLength, Width, Height int
	}

	Options struct {
		alpha, desynchronized, willReadFrequently *bool
		colorSpace                                *ColorSpace
		commandCapacity                           int
	}
)
