//go:build js && wasm

package examples

import (
	"math"

	"github.com/z46-dev/wasmdraw/ctx2d"
	"github.com/z46-dev/wasmdraw/ctx2d/path2d"
)

var (
	trianglePath *path2d.Path2D = path2d.New().Generate(func(self *path2d.Path2D) {
		const sides = 3
		for i := range sides {
			var (
				angle float64 = float64(i) * math.Pi * 2 / sides
				x, y  float64 = math.Cos(angle), math.Sin(angle)
			)

			if i == 0 {
				self.MoveTo(x, y)
			} else {
				self.LineTo(x, y)
			}
		}

		self.ClosePath()
	})
	triangleRotation float64 = 0.0
)

func TriangleExample(dt, width, height float64) {
	ctx.FillStyle = "#000000"
	ctx.FillRect(0, 0, width, height)

	triangleRotation += dt * 0.5

	var gradient *ctx2d.CanvasGradient = ctx.CreateRadialGradient(0, 0, 0, 0, 0, 1)
	gradient.AddColorStop(0, "#FF0000")
	gradient.AddColorStop(1, "#0000FF")
	ctx.FillStyle = gradient

	ctx.SetTransform(128*math.Cos(triangleRotation), 128*math.Sin(triangleRotation), -128*math.Sin(triangleRotation), 128*math.Cos(triangleRotation), width/2, height/2)
	ctx.Fill(trianglePath)

	ctx.ResetTransform()
}
