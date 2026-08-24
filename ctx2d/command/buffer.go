package command

import internal "github.com/z46-dev/wasmdraw/internal/command"

type (
	Op     = internal.Op
	Buffer = internal.Buffer
)

const (
	ClearRect Op = iota + 1
	Save
	Restore
	Translate
	Scale
	Rotate
	Transform
	SetTransform
	ResetTransform
	BeginPath
	ClosePath
	MoveTo
	LineTo
	BezierCurveTo
	QuadraticCurveTo
	Rect
	RoundRect
	Arc
	ArcTo
	Ellipse
	FillStyle
	StrokeStyle
	LineWidth
	GlobalAlpha
	Font
	Fill
	Stroke
	FillRect
	StrokeRect
	FillText
	StrokeText
	DefinePath
	FillPath
	StrokePath
	SelectTarget
	DrawImage
	Direction
	Filter
	FontKerning
	FontStretch
	FontVariantCaps
	GlobalCompositeOperation
	ImageSmoothingEnabled
	ImageSmoothingQuality
	LetterSpacing
	LineCap
	LineDashOffset
	LineJoin
	MiterLimit
	ShadowBlur
	ShadowColor
	ShadowOffsetX
	ShadowOffsetY
	TextAlign
	TextBaseline
	TextRendering
	WordSpacing
	SetLineDash
	Clip
	ClipPath
	Reset
	FillRule
	FillPathRule
	FillStyleResource
	StrokeStyleResource
	PutImageData
)

// New creates a reusable 2D command buffer.
func New(capacity int) (buffer *Buffer) {
	buffer = internal.New(capacity)
	return
}
