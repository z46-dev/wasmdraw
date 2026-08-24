//go:build js && wasm

package examples

import (
	"math"
	"math/rand"
)

type Snowflake struct {
	id      uint64
	X, Y, R float64
	Vx, Vy  float64
}

func (s *Snowflake) UpdateAndDraw(dt, width, height float64) {
	s.X += s.Vx * dt
	s.Y += s.Vy * dt

	if s.Y+s.R > height {
		s.X, s.Y = float64(rand.Intn(int(width))), -10
		s.R = float64(rand.Intn(3) + 1)
		s.Vx, s.Vy = float64(rand.Intn(20)-10), float64(rand.Intn(50)+50)
	}

	ctx.FillStyle = "#FFFFFF"
	ctx.BeginPath()
	ctx.Arc(s.X, s.Y, s.R, 0, 2*math.Pi)
	ctx.Fill()
}

var (
	snowflakeID uint64                = 0
	snowflakes  map[uint64]*Snowflake = make(map[uint64]*Snowflake)
)

func SnowExample(dt, width, height float64) {
	if len(snowflakes) < 8192 && rand.Float64() < 0.1 {
		var s *Snowflake = &Snowflake{
			id: snowflakeID,
			Y:  height * 10,
		}

		snowflakeID++
		snowflakes[s.id] = s
	}

	ctx.FillStyle = "#000000"
	ctx.FillRect(0, 0, width, height)

	for _, s := range snowflakes {
		s.UpdateAndDraw(dt, width, height)
	}
}
