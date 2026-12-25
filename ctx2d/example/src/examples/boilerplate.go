//go:build js && wasm

package examples

import (
	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d"
)

var (
	canvas *wasmdraw.CanvasElement
	ctx    *ctx2d.Context
)

func ProvideContext(cvs *wasmdraw.CanvasElement, c *ctx2d.Context) {
	canvas = cvs
	ctx = c
}

var (
	Examples     = []func(float64, float64, float64){TriangleExample, SnowExample, FireworksExample, PatternExample, ParticlesExample, RaytracedExample, GIFExample}
	ExampleNames = []string{"Triangle", "Snow", "Fireworks", "Pattern", "Particles", "Raytraced Solar System", "Animated GIF"}
)
