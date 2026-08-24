//go:build js && wasm

// Package path2d provides retained canvas paths with an API mirroring the
// browser's Path2D object. Paths are recorded in WASM and materialized in
// JavaScript only when first drawn.
package path2d

import (
	"sync/atomic"

	"github.com/z46-dev/wasmdraw/ctx2d/command"
)

type Path2D struct {
	id       uint32
	commands *command.Buffer
	version  int
}

var nextID atomic.Uint32

func New() (p *Path2D) {
	p = &Path2D{
		id:       nextID.Add(1),
		commands: command.New(256),
	}

	return
}

func (p *Path2D) MoveTo(x, y float64) (self *Path2D) {
	p.op(command.MoveTo, x, y)

	self = p
	return
}

func (p *Path2D) LineTo(x, y float64) (self *Path2D) {
	p.op(command.LineTo, x, y)
	self = p
	return
}

func (p *Path2D) BezierCurveTo(cp1x, cp1y, cp2x, cp2y, x, y float64) (self *Path2D) {
	p.op(command.BezierCurveTo, cp1x, cp1y, cp2x, cp2y, x, y)

	self = p
	return
}

func (p *Path2D) QuadraticCurveTo(cpx, cpy, x, y float64) (self *Path2D) {
	p.op(command.QuadraticCurveTo, cpx, cpy, x, y)

	self = p
	return
}

func (p *Path2D) Rect(x, y, width, height float64) (self *Path2D) {
	p.op(command.Rect, x, y, width, height)

	self = p
	return
}

func (p *Path2D) RoundRect(x, y, width, height, radius float64) (self *Path2D) {
	p.op(command.RoundRect, x, y, width, height, radius)

	self = p
	return
}

func (p *Path2D) Arc(x, y, radius, startAngle, endAngle float64, counterclockwise ...bool) (self *Path2D) {
	p.op(command.Arc, x, y, radius, startAngle, endAngle)
	p.commands.Bool(len(counterclockwise) != 0 && counterclockwise[0])

	self = p
	return
}

func (p *Path2D) ArcTo(x1, y1, x2, y2, radius float64) (self *Path2D) {
	p.op(command.ArcTo, x1, y1, x2, y2, radius)

	self = p
	return
}

func (p *Path2D) Ellipse(x, y, radiusX, radiusY, rotation, startAngle, endAngle float64, counterclockwise ...bool) (self *Path2D) {
	p.op(command.Ellipse, x, y, radiusX, radiusY, rotation, startAngle, endAngle)
	p.commands.Bool(len(counterclockwise) != 0 && counterclockwise[0])

	self = p
	return
}

func (p *Path2D) ClosePath() (self *Path2D) {
	p.commands.Op(command.ClosePath)
	p.version++

	self = p
	return
}

func (p *Path2D) op(op command.Op, values ...float64) (self *Path2D) {
	p.commands.Op(op)
	p.commands.F64(values...)
	p.version++

	self = p
	return
}

// ID and CommandBytes are the internal bridge used by ctx2d. Applications normally only use the canvas-like path methods above.
func (p *Path2D) ID() uint32 {
	return p.id
}

// ID and CommandBytes are the internal bridge used by ctx2d. Applications normally only use the canvas-like path methods above.
func (p *Path2D) CommandBytes() []byte {
	return p.commands.Bytes
}

func (p *Path2D) Version() int {
	return p.version
}

func (p *Path2D) Generate(fn func(self *Path2D)) (self *Path2D) {
	fn(p)
	self = p
	return
}
