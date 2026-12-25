//go:build js && wasm

package ctx2d

import (
	"fmt"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d/command"
	"github.com/z46-dev/wasmdraw/ctx2d/path2d"
)

var (
	contextsBySource  map[uint32]*Context = make(map[uint32]*Context)
	registeredSources map[uint32]bool     = make(map[uint32]bool)
	registeredStyles  map[uint32]bool     = make(map[uint32]bool)
)

func (c *Context) startAnimationLoop() {
	c.frameLoop = wasmdraw.NewFrameLoop(c.canvas, func(dt, width, height float64) {
		if c.OnFrame != nil {
			c.checkRevision()
			c.OnFrame(dt, width, height)
			c.flush()
		}
	})
	c.frameLoop.Start()
}

func (c *Context) flush() {
	if len(c.commands.Bytes) == 0 {
		return
	}

	var batch *command.Buffer = command.New(len(c.commands.Bytes) + 5).Op(command.SelectTarget).U32(c.targetID).Raw(c.commands.Bytes)
	if c.jsBuffer.IsUndefined() || c.jsBuffer.Length() < len(batch.Bytes) {
		c.jsBuffer = js.Global().Get("Uint8Array").New(len(batch.Bytes))
	}

	js.CopyBytesToJS(c.jsBuffer, batch.Bytes)
	c.executor.Call("execute", c.jsBuffer, len(batch.Bytes))
	c.commands.Reset()
}

func (c *Context) op(op command.Op, values ...float64) {
	c.checkRevision()
	c.commands.Op(op).F64(values...)
}

func (c *Context) syncState() {
	c.checkRevision()

	c.syncStyle(command.FillStyle, command.FillStyleResource, c.FillStyle, &c.emitted.fillStyle)
	c.syncStyle(command.StrokeStyle, command.StrokeStyleResource, c.StrokeStyle, &c.emitted.strokeStyle)

	if c.LineWidth != c.emitted.lineWidth {
		c.op(command.LineWidth, c.LineWidth)
		c.emitted.lineWidth = c.LineWidth
	}

	if c.GlobalAlpha != c.emitted.globalAlpha {
		c.op(command.GlobalAlpha, c.GlobalAlpha)
		c.emitted.globalAlpha = c.GlobalAlpha
	}

	if c.Font != c.emitted.font {
		c.commands.Op(command.Font).String(c.Font)
		c.emitted.font = c.Font
	}

	c.syncString(command.Direction, c.Direction, &c.emitted.direction)
	c.syncString(command.Filter, c.Filter, &c.emitted.filter)
	c.syncString(command.FontKerning, c.FontKerning, &c.emitted.fontKerning)
	c.syncString(command.FontStretch, c.FontStretch, &c.emitted.fontStretch)
	c.syncString(command.FontVariantCaps, c.FontVariantCaps, &c.emitted.fontVariantCaps)
	c.syncString(command.GlobalCompositeOperation, c.GlobalCompositeOperation, &c.emitted.globalCompositeOperation)
	c.syncBool(command.ImageSmoothingEnabled, c.ImageSmoothingEnabled, &c.emitted.imageSmoothingEnabled)
	c.syncString(command.ImageSmoothingQuality, c.ImageSmoothingQuality, &c.emitted.imageSmoothingQuality)
	c.syncString(command.LetterSpacing, c.LetterSpacing, &c.emitted.letterSpacing)
	c.syncString(command.LineCap, c.LineCap, &c.emitted.lineCap)
	c.syncFloat(command.LineDashOffset, c.LineDashOffset, &c.emitted.lineDashOffset)
	c.syncString(command.LineJoin, c.LineJoin, &c.emitted.lineJoin)
	c.syncFloat(command.MiterLimit, c.MiterLimit, &c.emitted.miterLimit)
	c.syncFloat(command.ShadowBlur, c.ShadowBlur, &c.emitted.shadowBlur)
	c.syncString(command.ShadowColor, c.ShadowColor, &c.emitted.shadowColor)
	c.syncFloat(command.ShadowOffsetX, c.ShadowOffsetX, &c.emitted.shadowOffsetX)
	c.syncFloat(command.ShadowOffsetY, c.ShadowOffsetY, &c.emitted.shadowOffsetY)
	c.syncString(command.TextAlign, c.TextAlign, &c.emitted.textAlign)
	c.syncString(command.TextBaseline, c.TextBaseline, &c.emitted.textBaseline)
	c.syncString(command.TextRendering, c.TextRendering, &c.emitted.textRendering)
	c.syncString(command.WordSpacing, c.WordSpacing, &c.emitted.wordSpacing)
}

func (c *Context) syncStyle(stringOp, resourceOp command.Op, value any, emitted *any) {
	switch style := value.(type) {
	case string:
		if previous, ok := (*emitted).(string); ok && previous == style {
			return
		}

		c.commands.Op(stringOp).String(style)
	case *CanvasGradient:
		if previous, ok := (*emitted).(*CanvasGradient); ok && previous == style {
			return
		}

		c.registerStyle(style.id, style.value)
		c.commands.Op(resourceOp).U32(style.id)
	case *CanvasPattern:
		if previous, ok := (*emitted).(*CanvasPattern); ok && previous == style {
			return
		}

		c.registerStyle(style.id, style.value)
		c.commands.Op(resourceOp).U32(style.id)
	default:
		panic(fmt.Sprintf("ctx2d: unsupported canvas style %T", value))
	}

	*emitted = value
}

func (c *Context) registerStyle(id uint32, value js.Value) {
	if !registeredStyles[id] {
		c.executor.Call("registerStyle", id, value)
		registeredStyles[id] = true
	}
}

func (c *Context) syncString(op command.Op, value string, emitted *string) {
	if value != *emitted {
		c.commands.Op(op).String(value)
		*emitted = value
	}
}

func (c *Context) syncFloat(op command.Op, value float64, emitted *float64) {
	if value != *emitted {
		c.commands.Op(op).F64(value)
		*emitted = value
	}
}

func (c *Context) syncBool(op command.Op, value bool, emitted *bool) {
	if value != *emitted {
		c.commands.Op(op).Bool(value)
		*emitted = value
	}
}

func (c *Context) checkRevision() {
	var revision uint64 = c.canvas.Revision()
	if revision == c.canvasRevision {
		return
	}

	c.canvasRevision = revision
	c.commands.Reset()
	c.stateStack = c.stateStack[:0]
	c.emitted = drawingState{}
}

func (c *Context) currentState() (state drawingState) {
	state = drawingState{
		fillStyle:                c.FillStyle,
		strokeStyle:              c.StrokeStyle,
		lineWidth:                c.LineWidth,
		globalAlpha:              c.GlobalAlpha,
		font:                     c.Font,
		direction:                c.Direction,
		filter:                   c.Filter,
		fontKerning:              c.FontKerning,
		fontStretch:              c.FontStretch,
		fontVariantCaps:          c.FontVariantCaps,
		globalCompositeOperation: c.GlobalCompositeOperation,
		imageSmoothingEnabled:    c.ImageSmoothingEnabled,
		imageSmoothingQuality:    c.ImageSmoothingQuality,
		letterSpacing:            c.LetterSpacing,
		lineCap:                  c.LineCap,
		lineDashOffset:           c.LineDashOffset,
		lineJoin:                 c.LineJoin,
		miterLimit:               c.MiterLimit,
		shadowBlur:               c.ShadowBlur,
		shadowColor:              c.ShadowColor,
		shadowOffsetX:            c.ShadowOffsetX,
		shadowOffsetY:            c.ShadowOffsetY,
		textAlign:                c.TextAlign,
		textBaseline:             c.TextBaseline,
		textRendering:            c.TextRendering,
		wordSpacing:              c.WordSpacing,
		lineDash:                 append([]float64(nil), c.lineDash...),
	}

	return
}

func (c *Context) ClearRect(x, y, width, height float64) (self *Context) {
	c.op(command.ClearRect, x, y, width, height)

	self = c
	return
}

func (c *Context) Save() (self *Context) {
	c.syncState()
	c.commands.Op(command.Save)
	c.stateStack = append(c.stateStack, c.currentState())

	self = c
	return
}

func (c *Context) Restore() (self *Context) {
	c.checkRevision()

	if len(c.stateStack) == 0 {
		self = c
		return
	}

	c.commands.Op(command.Restore)

	var state drawingState = c.stateStack[len(c.stateStack)-1]
	c.stateStack = c.stateStack[:len(c.stateStack)-1]
	c.FillStyle, c.StrokeStyle = state.fillStyle, state.strokeStyle
	c.LineWidth, c.GlobalAlpha, c.Font = state.lineWidth, state.globalAlpha, state.font
	c.Direction, c.Filter = state.direction, state.filter
	c.FontKerning, c.FontStretch, c.FontVariantCaps = state.fontKerning, state.fontStretch, state.fontVariantCaps
	c.GlobalCompositeOperation = state.globalCompositeOperation
	c.ImageSmoothingEnabled, c.ImageSmoothingQuality = state.imageSmoothingEnabled, state.imageSmoothingQuality
	c.LetterSpacing, c.LineCap, c.LineDashOffset = state.letterSpacing, state.lineCap, state.lineDashOffset
	c.LineJoin, c.MiterLimit = state.lineJoin, state.miterLimit
	c.ShadowBlur, c.ShadowColor = state.shadowBlur, state.shadowColor
	c.ShadowOffsetX, c.ShadowOffsetY = state.shadowOffsetX, state.shadowOffsetY
	c.TextAlign, c.TextBaseline = state.textAlign, state.textBaseline
	c.TextRendering, c.WordSpacing = state.textRendering, state.wordSpacing
	c.lineDash = append(c.lineDash[:0], state.lineDash...)
	c.emitted = state

	self = c
	return
}

func (c *Context) Translate(x, y float64) (self *Context) {
	c.op(command.Translate, x, y)

	self = c
	return
}

func (c *Context) Scale(x, y float64) (self *Context) {
	c.op(command.Scale, x, y)

	self = c
	return
}

func (c *Context) Rotate(angle float64) (self *Context) {
	c.op(command.Rotate, angle)

	self = c
	return
}

func (c *Context) Transform(a, b, cc, d, e, f float64) (self *Context) {
	c.op(command.Transform, a, b, cc, d, e, f)

	self = c
	return
}

func (c *Context) SetTransform(a, b, cc, d, e, f float64) (self *Context) {
	c.op(command.SetTransform, a, b, cc, d, e, f)

	self = c
	return
}

func (c *Context) ResetTransform() (self *Context) {
	c.checkRevision()
	c.commands.Op(command.ResetTransform)

	self = c
	return
}

func (c *Context) BeginPath() (self *Context) {
	c.checkRevision()
	c.commands.Op(command.BeginPath)

	self = c
	return
}

func (c *Context) ClosePath() (self *Context) {
	c.checkRevision()
	c.commands.Op(command.ClosePath)

	self = c
	return
}

func (c *Context) MoveTo(x, y float64) (self *Context) {
	c.op(command.MoveTo, x, y)

	self = c
	return
}

func (c *Context) LineTo(x, y float64) (self *Context) {
	c.op(command.LineTo, x, y)

	self = c
	return
}

func (c *Context) BezierCurveTo(cp1x, cp1y, cp2x, cp2y, x, y float64) (self *Context) {
	c.op(command.BezierCurveTo, cp1x, cp1y, cp2x, cp2y, x, y)

	self = c
	return
}

func (c *Context) QuadraticCurveTo(cpx, cpy, x, y float64) (self *Context) {
	c.op(command.QuadraticCurveTo, cpx, cpy, x, y)

	self = c
	return
}

func (c *Context) Rect(x, y, width, height float64) (self *Context) {
	c.op(command.Rect, x, y, width, height)

	self = c
	return
}

func (c *Context) RoundRect(x, y, width, height, radius float64) (self *Context) {
	c.op(command.RoundRect, x, y, width, height, radius)

	self = c
	return
}

func (c *Context) Arc(x, y, radius, startAngle, endAngle float64, counterclockwise ...bool) (self *Context) {
	c.op(command.Arc, x, y, radius, startAngle, endAngle)
	c.commands.Bool(len(counterclockwise) > 0 && counterclockwise[0])

	self = c
	return
}

func (c *Context) ArcTo(x1, y1, x2, y2, radius float64) (self *Context) {
	c.op(command.ArcTo, x1, y1, x2, y2, radius)

	self = c
	return
}

func (c *Context) Ellipse(x, y, rx, ry, rotation, startAngle, endAngle float64, counterclockwise ...bool) (self *Context) {
	c.op(command.Ellipse, x, y, rx, ry, rotation, startAngle, endAngle)
	c.commands.Bool(len(counterclockwise) > 0 && counterclockwise[0])

	self = c
	return
}

func (c *Context) definePath(path *path2d.Path2D) (self *Context) {
	var (
		data    []byte = path.CommandBytes()
		version int
		ok      bool
	)

	if version, ok = c.pathVersions[path.ID()]; ok && version == path.Version() {
		return
	}

	c.commands.Op(command.DefinePath).U32(path.ID()).U32(uint32(len(data))).Raw(data)
	c.pathVersions[path.ID()] = path.Version()

	self = c
	return
}

func (c *Context) Fill(paths ...*path2d.Path2D) (self *Context) {
	c.syncState()
	if len(paths) == 0 || paths[0] == nil {
		c.commands.Op(command.Fill)
		return
	}

	c.definePath(paths[0])
	c.commands.Op(command.FillPath).U32(paths[0].ID())

	self = c
	return
}

func (c *Context) FillWithRule(fillRule string) (self *Context) {
	c.syncState()
	c.commands.Op(command.FillRule).String(fillRule)
	self = c
	return
}

func (c *Context) FillPath(path *path2d.Path2D, fillRule ...string) (self *Context) {
	c.syncState()
	c.definePath(path)

	var rule string = "nonzero"
	if len(fillRule) > 0 {
		rule = fillRule[0]
	}

	c.commands.Op(command.FillPathRule).U32(path.ID()).String(rule)
	self = c
	return
}

func (c *Context) Stroke(paths ...*path2d.Path2D) (self *Context) {
	c.syncState()

	if len(paths) == 0 || paths[0] == nil {
		c.commands.Op(command.Stroke)
		return
	}

	c.definePath(paths[0])
	c.commands.Op(command.StrokePath).U32(paths[0].ID())

	self = c
	return
}

// Clip intersects the current clipping region with the current path.
func (c *Context) Clip(fillRule ...string) (self *Context) {
	c.checkRevision()

	var rule string = "nonzero"
	if len(fillRule) > 0 {
		rule = fillRule[0]
	}

	c.commands.Op(command.Clip).String(rule)
	self = c
	return
}

// ClipPath is the Path2D overload of CanvasRenderingContext2D.clip.
func (c *Context) ClipPath(path *path2d.Path2D, fillRule ...string) (self *Context) {
	c.checkRevision()
	c.definePath(path)

	var rule string = "nonzero"
	if len(fillRule) > 0 {
		rule = fillRule[0]
	}

	c.commands.Op(command.ClipPath).U32(path.ID()).String(rule)

	self = c
	return
}

func (c *Context) SetLineDash(segments []float64) (self *Context) {
	c.checkRevision()
	c.lineDash = append(c.lineDash[:0], segments...)
	c.emitted.lineDash = append(c.emitted.lineDash[:0], segments...)
	c.commands.Op(command.SetLineDash).U32(uint32(len(segments))).F64(segments...)

	self = c
	return
}

func (c *Context) GetLineDash() (dash []float64) {
	dash = append([]float64(nil), c.lineDash...)
	return
}

// Reset mirrors context.reset and restores drawing state, transforms, paths,
// and clipping to their defaults.
func (c *Context) Reset() (self *Context) {
	c.checkRevision()
	c.commands.Op(command.Reset)

	c.FillStyle, c.StrokeStyle = "#000000", "#000000"
	c.LineWidth, c.GlobalAlpha, c.Font = 1, 1, "10px sans-serif"
	c.Direction, c.Filter = "inherit", "none"
	c.FontKerning, c.FontStretch, c.FontVariantCaps = "auto", "normal", "normal"
	c.GlobalCompositeOperation = "source-over"
	c.ImageSmoothingEnabled, c.ImageSmoothingQuality = true, "low"
	c.LetterSpacing, c.LineCap, c.LineDashOffset = "0px", "butt", 0
	c.LineJoin, c.MiterLimit = "miter", 10
	c.ShadowBlur, c.ShadowColor, c.ShadowOffsetX, c.ShadowOffsetY = 0, "rgba(0, 0, 0, 0)", 0, 0
	c.TextAlign, c.TextBaseline, c.TextRendering, c.WordSpacing = "start", "alphabetic", "auto", "0px"
	c.lineDash = c.lineDash[:0]
	c.stateStack = c.stateStack[:0]
	c.emitted = c.currentState()

	self = c
	return
}

func (c *Context) FillRect(x, y, width, height float64) (self *Context) {
	c.syncState()
	c.op(command.FillRect, x, y, width, height)

	self = c
	return
}

func (c *Context) StrokeRect(x, y, width, height float64) (self *Context) {
	c.syncState()
	c.op(command.StrokeRect, x, y, width, height)

	self = c
	return
}

func (c *Context) FillText(text string, x, y float64, maxWidth ...float64) (self *Context) {
	c.syncState()
	c.commands.Op(command.FillText).String(text).F64(x, y).Bool(len(maxWidth) > 0)

	if len(maxWidth) > 0 {
		c.commands.F64(maxWidth[0])
	}

	self = c
	return
}

func (c *Context) StrokeText(text string, x, y float64, maxWidth ...float64) (self *Context) {
	c.syncState()
	c.commands.Op(command.StrokeText).String(text).F64(x, y).Bool(len(maxWidth) > 0)

	if len(maxWidth) > 0 {
		c.commands.F64(maxWidth[0])
	}

	self = c
	return
}

// DrawImage mirrors CanvasRenderingContext2D.drawImage. After the source,
// valid coordinate counts are 2, 4, and 8.
func (c *Context) DrawImage(source wasmdraw.CanvasImageSource, args ...float64) (self *Context) {
	c.checkRevision()

	if len(args) != 2 && len(args) != 4 && len(args) != 8 {
		panic(fmt.Sprintf("ctx2d.DrawImage: expected 2, 4, or 8 coordinates; got %d", len(args)))
	}

	var resource wasmdraw.Source = source.WasmDrawSource()
	if !resource.Ready() {
		return
	}

	// Execute pending offscreen drawing at this exact point in the frame.
	var dependency *Context
	if dependency = contextsBySource[resource.ID()]; dependency != nil && dependency != c && dependency.offscreen && len(dependency.commands.Bytes) > 0 {
		dependency.checkRevision()
		c.commands.Op(command.SelectTarget).U32(dependency.targetID).Raw(dependency.commands.Bytes)
		dependency.commands.Reset()
		c.commands.Op(command.SelectTarget).U32(c.targetID)
	} else {
		resource.Prepare()
	}

	if !registeredSources[resource.ID()] {
		c.executor.Call("registerSource", resource.ID(), resource.Value())
		registeredSources[resource.ID()] = true
	}

	c.commands.Op(command.DrawImage).U32(resource.ID()).Byte(byte(len(args))).F64(args...)

	self = c
	return
}

// MeasureText is a synchronization point: queued commands are submitted so
// the browser measures with the exact current canvas state.
func (c *Context) MeasureText(text string) (metrics TextMetrics) {
	c.syncState()
	c.flush()

	var value js.Value = c.context.Call("measureText", text)
	metrics = TextMetrics{
		Width:                    readNumber(value, "width"),
		ActualBoundingBoxLeft:    readNumber(value, "actualBoundingBoxLeft"),
		ActualBoundingBoxRight:   readNumber(value, "actualBoundingBoxRight"),
		ActualBoundingBoxAscent:  readNumber(value, "actualBoundingBoxAscent"),
		ActualBoundingBoxDescent: readNumber(value, "actualBoundingBoxDescent"),
		FontBoundingBoxAscent:    readNumber(value, "fontBoundingBoxAscent"),
		FontBoundingBoxDescent:   readNumber(value, "fontBoundingBoxDescent"),
		EmHeightAscent:           readNumber(value, "emHeightAscent"),
		EmHeightDescent:          readNumber(value, "emHeightDescent"),
		HangingBaseline:          readNumber(value, "hangingBaseline"),
		AlphabeticBaseline:       readNumber(value, "alphabeticBaseline"),
		IdeographicBaseline:      readNumber(value, "ideographicBaseline"),
	}

	return
}

func (c *Context) IsPointInPath(x, y float64, fillRule ...string) (inPath bool) {
	c.syncState()
	c.flush()

	if len(fillRule) > 0 {
		inPath = c.context.Call("isPointInPath", x, y, fillRule[0]).Bool()
		return
	}

	inPath = c.context.Call("isPointInPath", x, y).Bool()
	return
}

func (c *Context) IsPointInPath2D(path *path2d.Path2D, x, y float64, fillRule ...string) (inPath bool) {
	c.syncState()
	c.definePath(path)
	c.flush()

	var value js.Value = c.executor.Call("getPath", path.ID())
	if len(fillRule) > 0 {
		inPath = c.context.Call("isPointInPath", value, x, y, fillRule[0]).Bool()
		return
	}

	inPath = c.context.Call("isPointInPath", value, x, y).Bool()
	return
}

func (c *Context) IsPointInStroke(x, y float64) (inStroke bool) {
	c.syncState()
	c.flush()

	inStroke = c.context.Call("isPointInStroke", x, y).Bool()
	return
}

func (c *Context) IsPointInStrokePath(path *path2d.Path2D, x, y float64) (inStroke bool) {
	c.syncState()
	c.definePath(path)
	c.flush()

	inStroke = c.context.Call("isPointInStroke", c.executor.Call("getPath", path.ID()), x, y).Bool()
	return
}

func (c *Context) GetTransform() (matrix DOMMatrix) {
	c.flush()

	var value js.Value = c.context.Call("getTransform")
	matrix = DOMMatrix{
		A: readNumber(value, "a"),
		B: readNumber(value, "b"),
		C: readNumber(value, "c"),
		D: readNumber(value, "d"),
		E: readNumber(value, "e"),
		F: readNumber(value, "f"),
	}

	return
}

func (c *Context) GetContextAttributes() (attributes ContextAttributes) {
	var value js.Value = c.context.Call("getContextAttributes")
	if value.IsUndefined() || value.IsNull() {
		return
	}

	attributes.Alpha = readBool(value, "alpha")
	attributes.Desynchronized = readBool(value, "desynchronized")
	attributes.WillReadFrequently = readBool(value, "willReadFrequently")

	var colorSpace js.Value = value.Get("colorSpace")
	if colorSpace.Type() == js.TypeString {
		attributes.ColorSpace = colorSpace.String()
	}

	return
}

func (c *Context) IsContextLost() (isLost bool) {
	var method js.Value = c.context.Get("isContextLost")
	isLost = method.Type() == js.TypeFunction && c.context.Call("isContextLost").Bool()
	return
}

func readNumber(value js.Value, property string) (number float64) {
	var field js.Value = value.Get(property)
	if field.Type() == js.TypeNumber {
		number = field.Float()
	}

	return
}

func readBool(value js.Value, property string) (boolean bool) {
	var field js.Value = value.Get(property)
	boolean = field.Type() == js.TypeBoolean && field.Bool()

	return
}

func (c *Context) GetFPS() (fps int) {
	fps = c.frameLoop.GetFPS()
	return
}

func (c *Context) GetMSPerFrame() (mean, min, max float64) {
	mean, min, max = c.frameLoop.GetMSPerFrame()
	return
}
