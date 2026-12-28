//go:build js && wasm

package ctx2d

// SetFillStyle sets the fill style for subsequent drawing operations.
func (c *Context) SetFillStyle(style any) (self *Context) {
	c.FillStyle = style
	self = c
	return
}

// SetStrokeStyle sets the stroke style for subsequent drawing operations.
func (c *Context) SetStrokeStyle(style any) (self *Context) {
	c.StrokeStyle = style
	self = c
	return
}

// SetLineWidth sets the line width for subsequent drawing operations.
func (c *Context) SetLineWidth(width float64) (self *Context) {
	c.LineWidth = width
	self = c
	return
}

// SetGlobalAlpha sets the alpha for subsequent drawing operations.
func (c *Context) SetGlobalAlpha(alpha float64) (self *Context) {
	c.GlobalAlpha = alpha
	self = c
	return
}

// SetFont sets the font for subsequent text operations.
func (c *Context) SetFont(font string) (self *Context) {
	c.Font = font
	self = c
	return
}

// SetDirection sets the text direction for subsequent text operations.
func (c *Context) SetDirection(direction string) (self *Context) {
	c.Direction = direction
	self = c
	return
}

// SetFilter sets the filter for subsequent drawing operations.
func (c *Context) SetFilter(filter string) (self *Context) {
	c.Filter = filter
	self = c
	return
}

// SetFontKerning sets the font kerning for subsequent text operations.
func (c *Context) SetFontKerning(kerning string) (self *Context) {
	c.FontKerning = kerning
	self = c
	return
}

// SetFontStretch sets the font stretch for subsequent text operations.
func (c *Context) SetFontStretch(stretch string) (self *Context) {
	c.FontStretch = stretch
	self = c
	return
}

// SetFontVariantCaps sets the font variant caps for subsequent text operations.
func (c *Context) SetFontVariantCaps(variant string) (self *Context) {
	c.FontVariantCaps = variant
	self = c
	return
}

// SetGlobalCompositeOperation sets the compositing operation for subsequent drawing operations.
func (c *Context) SetGlobalCompositeOperation(operation string) (self *Context) {
	c.GlobalCompositeOperation = operation
	self = c
	return
}

// SetImageSmoothingEnabled sets whether image smoothing is enabled.
func (c *Context) SetImageSmoothingEnabled(enabled bool) (self *Context) {
	c.ImageSmoothingEnabled = enabled
	self = c
	return
}

// SetImageSmoothingQuality sets the image smoothing quality.
func (c *Context) SetImageSmoothingQuality(quality string) (self *Context) {
	c.ImageSmoothingQuality = quality
	self = c
	return
}

// SetLetterSpacing sets the letter spacing for subsequent text operations.
func (c *Context) SetLetterSpacing(spacing string) (self *Context) {
	c.LetterSpacing = spacing
	self = c
	return
}

// SetLineCap sets the line cap for subsequent stroke operations.
func (c *Context) SetLineCap(cap string) (self *Context) {
	c.LineCap = cap
	self = c
	return
}

// SetLineDashOffset sets the line dash offset for subsequent stroke operations.
func (c *Context) SetLineDashOffset(offset float64) (self *Context) {
	c.LineDashOffset = offset
	self = c
	return
}

// SetLineJoin sets the line join for subsequent stroke operations.
func (c *Context) SetLineJoin(join string) (self *Context) {
	c.LineJoin = join
	self = c
	return
}

// SetMiterLimit sets the miter limit for subsequent stroke operations.
func (c *Context) SetMiterLimit(limit float64) (self *Context) {
	c.MiterLimit = limit
	self = c
	return
}

// SetShadowBlur sets the shadow blur for subsequent drawing operations.
func (c *Context) SetShadowBlur(blur float64) (self *Context) {
	c.ShadowBlur = blur
	self = c
	return
}

// SetShadowColor sets the shadow color for subsequent drawing operations.
func (c *Context) SetShadowColor(color string) (self *Context) {
	c.ShadowColor = color
	self = c
	return
}

// SetShadowOffsetX sets the horizontal shadow offset for subsequent drawing operations.
func (c *Context) SetShadowOffsetX(offset float64) (self *Context) {
	c.ShadowOffsetX = offset
	self = c
	return
}

// SetShadowOffsetY sets the vertical shadow offset for subsequent drawing operations.
func (c *Context) SetShadowOffsetY(offset float64) (self *Context) {
	c.ShadowOffsetY = offset
	self = c
	return
}

// SetTextAlign sets the text alignment for subsequent text operations.
func (c *Context) SetTextAlign(align string) (self *Context) {
	c.TextAlign = align
	self = c
	return
}

// SetTextBaseline sets the text baseline for subsequent text operations.
func (c *Context) SetTextBaseline(baseline string) (self *Context) {
	c.TextBaseline = baseline
	self = c
	return
}

// SetTextRendering sets the text rendering mode for subsequent text operations.
func (c *Context) SetTextRendering(rendering string) (self *Context) {
	c.TextRendering = rendering
	self = c
	return
}

// SetWordSpacing sets the word spacing for subsequent text operations.
func (c *Context) SetWordSpacing(spacing string) (self *Context) {
	c.WordSpacing = spacing
	self = c
	return
}
