//go:build js && wasm

package wasmdraw

import (
	"math"
	"syscall/js"
	"time"
)

type (
	FrameSurface interface {
		Size() (float64, float64)
	}

	FrameCallback func(dt, width, height float64)

	FrameLoop struct {
		surface       FrameSurface
		callback      FrameCallback
		frameFunc     js.Func
		lastTimestamp float64
		running       bool
		started       bool
		fps           int
		msPerFrame    [3]float64
		frameInterval float64
	}
)

// NewFrameLoop creates a reusable requestAnimationFrame lifecycle driver.
func NewFrameLoop(surface FrameSurface, callback FrameCallback) (loop *FrameLoop) {
	loop = &FrameLoop{surface: surface, callback: callback}
	loop.frameFunc = js.FuncOf(loop.frame)
	return
}

// Start begins scheduling frames when the loop is not already running.
func (l *FrameLoop) Start() (self *FrameLoop) {
	if !l.running {
		l.running = true
		l.started = false
		js.Global().Call("requestAnimationFrame", l.frameFunc)
	}

	self = l
	return
}

// Stop prevents the loop from scheduling another frame.
func (l *FrameLoop) Stop() (self *FrameLoop) {
	l.running = false
	self = l
	return
}

// Dispose stops the loop and releases its JavaScript callback.
func (l *FrameLoop) Dispose() {
	l.Stop()
	l.frameFunc.Release()
}

func (l *FrameLoop) frame(this js.Value, args []js.Value) (o any) {
	if !l.running {
		return
	}

	var (
		timestamp, dt float64   = args[0].Float(), 0
		start         time.Time = time.Now()
		width, height float64
	)

	if l.started {
		dt = (timestamp - l.lastTimestamp) / 1000
	}

	l.started, l.lastTimestamp = true, timestamp
	width, height = l.surface.Size()
	l.callback(dt, width, height)
	l.recordFrame(float64(time.Since(start))/float64(time.Millisecond), dt)

	if l.running {
		js.Global().Call("requestAnimationFrame", l.frameFunc)
	}

	return
}

func (l *FrameLoop) recordFrame(milliseconds, dt float64) {
	// Exponential smoothing avoids retaining and scanning a per-second slice.
	if l.msPerFrame[0] == 0 {
		l.msPerFrame = [3]float64{milliseconds, milliseconds, milliseconds}
	} else {
		l.msPerFrame[0] += (milliseconds - l.msPerFrame[0]) * 0.08
		l.msPerFrame[1] = min(l.msPerFrame[1], milliseconds)
		l.msPerFrame[2] = max(l.msPerFrame[2], milliseconds)
	}

	if dt > 0 {
		if l.frameInterval == 0 {
			l.frameInterval = dt
		} else {
			l.frameInterval += (dt - l.frameInterval) * 0.08
		}

		l.fps = int(math.Round(1 / l.frameInterval))
	}
}

func (l *FrameLoop) GetFPS() (fps int) {
	fps = l.fps
	return
}

func (l *FrameLoop) GetMSPerFrame() (mean, minValue, maxValue float64) {
	mean, minValue, maxValue = l.msPerFrame[0], l.msPerFrame[1], l.msPerFrame[2]
	return
}
