//go:build js && wasm

package examples

import (
	"math"

	"github.com/z46-dev/wasmdraw/ctx2d"
	"github.com/z46-dev/wasmdraw/ctx2d/path2d"
)

const checkerSize = 64.0

var (
	patternWidth, patternHeight        float64
	checkerA, checkerB                 *path2d.Path2D
	checkerAGradient, checkerBGradient *ctx2d.CanvasGradient
)

func initPattern(width, height float64) {
	patternWidth, patternHeight = width, height
	checkerA, checkerB = path2d.New(), path2d.New()

	var columns, rows int = int(math.Ceil(width / checkerSize)), int(math.Ceil(height / checkerSize))
	for row := range rows {
		for column := range columns {
			var (
				x, y                  float64 = float64(column) * checkerSize, float64(row) * checkerSize
				cellWidth, cellHeight         = math.Min(checkerSize, width-x), math.Min(checkerSize, height-y)
			)

			if (row+column)%2 == 0 {
				checkerA.Rect(x, y, cellWidth, cellHeight)
			} else {
				checkerB.Rect(x, y, cellWidth, cellHeight)
			}
		}
	}

	checkerAGradient = ctx.CreateLinearGradient(0, 0, width, height).
		AddColorStop(0.00, "#ff0000").
		AddColorStop(0.17, "#ff8800").
		AddColorStop(0.33, "#ffff00").
		AddColorStop(0.50, "#00d96f").
		AddColorStop(0.67, "#0088ff").
		AddColorStop(0.83, "#6633cc").
		AddColorStop(1.00, "#ff33aa")

	var (
		centerX, centerY float64 = width / 2, height / 2
		radius           float64 = math.Hypot(math.Max(centerX, width-centerX), math.Max(centerY, height-centerY))
	)

	checkerBGradient = ctx.CreateRadialGradient(centerX, centerY, 0, centerX, centerY, radius).
		AddColorStop(0, "#000000").
		AddColorStop(1, "#ffffff")
}

func PatternExample(dt, width, height float64) {
	if checkerA == nil || width != patternWidth || height != patternHeight {
		initPattern(width, height)
	}

	ctx.FillStyle = checkerAGradient
	ctx.Fill(checkerA)
	ctx.FillStyle = checkerBGradient
	ctx.Fill(checkerB)
}
