//go:build js && wasm

package examples

import (
	"fmt"
	"math"
	"math/rand/v2"
)

var (
	fireworkID uint64               = 0
	fireworks  map[uint64]*Firework = make(map[uint64]*Firework)
)

func newFirework(x, y, r float64) (f *Firework) {
	f = &Firework{
		ID:       fireworkID,
		X:        x,
		Y:        y,
		R:        r,
		Vx:       0,
		Vy:       0,
		Vr:       0,
		Explodes: false,
	}

	fireworkID++
	fireworks[f.ID] = f
	return
}

type Firework struct {
	ID         uint64
	X, R, Y    float64
	Vx, Vy, Vr float64
	Color      string
	Explodes   bool
}

func (f *Firework) UpdateAndDraw(dt, width, height float64) {
	f.X += f.Vx * dt
	f.Y += f.Vy * dt
	f.R += f.Vr * dt

	// Gravity
	f.Vy += 9.81 * dt * 2

	if f.Explodes && f.Vy > 0 {
		delete(fireworks, f.ID)

		var n int = 6 + rand.IntN(48)
		for i := range n {
			var (
				angle float64 = float64(i) * math.Pi * 2 / float64(n)
				speed float64 = 32 + rand.Float64()*8
			)

			var p *Firework = newFirework(f.X, f.Y, 1+rand.Float64()*2)
			p.Vx = math.Cos(angle) * speed
			p.Vy = math.Sin(angle) * speed
			p.Vr = -1 * (.5 + .5*rand.Float64())
			p.Color = f.Color
		}
	}

	if f.R <= 0 {
		delete(fireworks, f.ID)
		return
	}

	ctx.FillStyle = f.Color
	ctx.BeginPath()
	ctx.Arc(f.X, f.Y, f.R, 0, 2*math.Pi)
	ctx.Fill()
}

func FireworksExample(dt, width, height float64) {
	if rand.Float64() < .025 {
		var f *Firework = newFirework(float64(rand.IntN(int(width))), height, 2+rand.Float64()*2)
		f.Vx = float64(rand.IntN(20)-10) * 2
		f.Vy = -float64(rand.IntN(50)+50) * 2
		f.Color = fmt.Sprintf("#%06x", rand.IntN(0xFFFFFF))
		f.Explodes = true
	}

	ctx.GlobalAlpha = 0.1
	ctx.FillStyle = "#000000"
	ctx.FillRect(0, 0, width, height)

	ctx.GlobalAlpha = 1.0
	for _, f := range fireworks {
		f.UpdateAndDraw(dt, width, height)
	}
}
