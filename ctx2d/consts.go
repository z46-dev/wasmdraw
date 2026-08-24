//go:build js && wasm

package ctx2d

const (
	ColorSpaceSRGB      ColorSpace = "srgb"
	ColorSpaceDisplayP3 ColorSpace = "display-p3"
)

const ErrorNoContextFound = "failed to get 2D context from canvas"

const (
	TextAlignLeft   = "left"
	TextAlignRight  = "right"
	TextAlignCenter = "center"
	TextAlignStart  = "start"
	TextAlignEnd    = "end"

	TextBaselineTop         = "top"
	TextBaselineHanging     = "hanging"
	TextBaselineMiddle      = "middle"
	TextBaselineAlphabetic  = "alphabetic"
	TextBaselineIdeographic = "ideographic"
	TextBaselineBottom      = "bottom"

	DirectionInherit = "inherit"
	DirectionLTR     = "ltr"
	DirectionRTL     = "rtl"

	LineCapButt   = "butt"
	LineCapRound  = "round"
	LineCapSquare = "square"
	LineJoinRound = "round"
	LineJoinBevel = "bevel"
	LineJoinMiter = "miter"

	FillRuleNonZero = "nonzero"
	FillRuleEvenOdd = "evenodd"

	ImageSmoothingQualityLow    = "low"
	ImageSmoothingQualityMedium = "medium"
	ImageSmoothingQualityHigh   = "high"
)
