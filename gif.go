//go:build js && wasm

package wasmdraw

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	gifimage "image/gif"
	"syscall/js"
)

// GIF loads and plays a decoded GIF through a browser-owned canvas source.
type GIF struct {
	Source        Source
	Width, Height int
	OnLoad        func()
	OnError       func(error)

	frames        []*image.RGBA
	delays        []float64
	currentFrame  int
	frameRevision uint64
	elapsed       float64
	lastTimestamp float64
	speed         float64
	direction     int
	playing       bool
	closed        bool
	canvas        js.Value
	context       js.Value
	done          js.Func
	failed        js.Func
}

// LoadGIF fetches and decodes a GIF into a controllable animation source.
func LoadGIF(src string) (animation *GIF) {
	animation = &GIF{
		Source:    newSource(js.Undefined(), false),
		speed:     1,
		direction: 1,
		playing:   true,
	}

	var promise js.Value = js.Global().Call("fetch", src).Call("then", js.Global().Get("Function").New("response", "if (!response.ok) throw new Error('HTTP '+response.status); return response.arrayBuffer();"))
	animation.done = js.FuncOf(func(this js.Value, args []js.Value) (result any) {
		if !animation.closed {
			var (
				encoded js.Value = js.Global().Get("Uint8Array").New(args[0])
				data    []byte   = make([]byte, encoded.Length())
			)

			js.CopyBytesToGo(data, encoded)

			var (
				decoded *gifimage.GIF
				err     error
			)

			if decoded, err = gifimage.DecodeAll(bytes.NewReader(data)); err != nil {
				animation.reportError(err)
			} else if err = animation.initialize(decoded); err != nil {
				animation.reportError(err)
			} else if animation.OnLoad != nil {
				animation.OnLoad()
			}
		}

		animation.releaseCallbacks()
		return
	})

	animation.failed = js.FuncOf(func(this js.Value, args []js.Value) (result any) {
		var message string = "failed to load GIF"
		if len(args) > 0 && !args[0].Get("message").IsUndefined() {
			message = args[0].Get("message").String()
		}
		animation.reportError(fmt.Errorf("%s", message))
		animation.releaseCallbacks()
		return
	})

	promise.Call("then", animation.done).Call("catch", animation.failed)
	return
}

// initialize prepares composited frames and a drawable browser canvas.
func (g *GIF) initialize(decoded *gifimage.GIF) (err error) {
	if len(decoded.Image) == 0 || decoded.Config.Width <= 0 || decoded.Config.Height <= 0 {
		err = fmt.Errorf("GIF has no drawable frames")
		return
	}

	g.Width, g.Height = decoded.Config.Width, decoded.Config.Height
	g.frames, g.delays = coalesceGIF(decoded)
	g.canvas, g.context = newGIFCanvas(g.Width, g.Height)
	g.Source.value, g.Source.ready = g.canvas, true
	g.Source.prepare = g.prepare
	g.paintFrame()
	return
}

// coalesceGIF expands partial GIF frames into complete RGBA snapshots.
func coalesceGIF(decoded *gifimage.GIF) (frames []*image.RGBA, delays []float64) {
	var (
		bounds           image.Rectangle = image.Rect(0, 0, decoded.Config.Width, decoded.Config.Height)
		canvas           *image.RGBA     = image.NewRGBA(bounds)
		previousBounds   image.Rectangle
		previousDisposal byte
		restore          *image.RGBA
	)

	frames, delays = make([]*image.RGBA, 0, len(decoded.Image)), make([]float64, 0, len(decoded.Image))
	for index, frame := range decoded.Image {
		if index > 0 {
			switch previousDisposal {
			case gifimage.DisposalBackground:
				draw.Draw(canvas, previousBounds, image.Transparent, image.Point{}, draw.Src)
			case gifimage.DisposalPrevious:
				if restore != nil {
					copy(canvas.Pix, restore.Pix)
				}
			}
		}

		var prior *image.RGBA
		if index < len(decoded.Disposal) && decoded.Disposal[index] == gifimage.DisposalPrevious {
			prior = cloneGIFFrame(canvas)
		}

		draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
		frames = append(frames, cloneGIFFrame(canvas))
		previousBounds, previousDisposal, restore = frame.Bounds(), gifimage.DisposalNone, prior

		if index < len(decoded.Disposal) {
			previousDisposal = decoded.Disposal[index]
		}

		var delay float64 = 100
		if index < len(decoded.Delay) && decoded.Delay[index] > 0 {
			delay = max(20, float64(decoded.Delay[index])*10)
		}

		delays = append(delays, delay)
	}

	return
}

// cloneGIFFrame copies one fully composited frame.
func cloneGIFFrame(frame *image.RGBA) (copyFrame *image.RGBA) {
	copyFrame = image.NewRGBA(frame.Bounds())
	copy(copyFrame.Pix, frame.Pix)
	return
}

// newGIFCanvas creates a canvas source supported by Canvas 2D and WebGL.
func newGIFCanvas(width, height int) (canvas, context js.Value) {
	var constructor js.Value = js.Global().Get("OffscreenCanvas")
	if constructor.IsUndefined() || constructor.IsNull() {
		canvas = js.Global().Get("document").Call("createElement", "canvas")
		canvas.Set("width", width)
		canvas.Set("height", height)
	} else {
		canvas = constructor.New(width, height)
	}

	context = canvas.Call("getContext", "2d")
	return
}

// prepare advances playback and publishes a changed frame to renderers.
func (g *GIF) prepare() {
	if !g.Source.ready || len(g.frames) == 0 {
		return
	}

	var (
		now     float64 = js.Global().Get("performance").Call("now").Float()
		changed bool
	)

	if g.playing && g.lastTimestamp > 0 {
		g.elapsed += (now - g.lastTimestamp) * g.speed
		for g.elapsed >= g.delays[g.currentFrame] && len(g.frames) > 1 {
			g.elapsed -= g.delays[g.currentFrame]
			g.currentFrame = (g.currentFrame + g.direction + len(g.frames)) % len(g.frames)
			changed = true
		}
	}

	g.lastTimestamp = now
	if changed {
		g.paintFrame()
	}
}

// paintFrame copies the current decoded pixels into the browser canvas.
func (g *GIF) paintFrame() {
	var (
		frame *image.RGBA = g.frames[g.currentFrame]
		data  js.Value    = g.context.Call("createImageData", g.Width, g.Height)
	)

	js.CopyBytesToJS(data.Get("data"), frame.Pix)
	g.context.Call("putImageData", data, 0, 0)
	g.frameRevision++
}

// reportError reports an asynchronous fetch or decode failure.
func (g *GIF) reportError(err error) {
	g.Source.ready = false
	if g.OnError != nil {
		g.OnError(err)
	}
}

// releaseCallbacks frees JavaScript promise callbacks after loading completes.
func (g *GIF) releaseCallbacks() {
	g.done.Release()
	g.failed.Release()
}

// WasmDrawSource returns the current frame as a browser drawable source.
func (g *GIF) WasmDrawSource() (src Source) {
	src = g.Source
	return
}

// Play resumes playback from the current frame.
func (g *GIF) Play() {
	if g.closed {
		return
	}

	g.playing = true
	g.lastTimestamp = 0
}

// Playing reports whether playback is active.
func (g *GIF) Playing() (playing bool) {
	playing = g.playing
	return
}

// Pause stops playback while keeping the current frame visible.
func (g *GIF) Pause() {
	g.prepare()
	g.playing = false
	g.lastTimestamp = 0
}

// Reverse changes the playback direction.
func (g *GIF) Reverse() {
	g.prepare()
	g.direction *= -1
	g.elapsed = 0
}

// SetSpeed changes playback speed; nonpositive values are ignored.
func (g *GIF) SetSpeed(speed float64) {
	if speed <= 0 {
		return
	}

	g.prepare()
	g.speed = speed
}

// SeekFrame selects a frame index, clamped to the available animation frames.
func (g *GIF) SeekFrame(index int) {
	if len(g.frames) == 0 {
		return
	}

	g.currentFrame = max(0, min(index, len(g.frames)-1))
	g.elapsed = 0
	g.paintFrame()
}

// CurrentFrame returns the zero-based displayed frame index.
func (g *GIF) CurrentFrame() (index int) {
	index = g.currentFrame
	return
}

// FrameCount returns the number of decoded frames.
func (g *GIF) FrameCount() (count int) {
	count = len(g.frames)
	return
}

// FrameRevision changes whenever playback publishes a different frame.
func (g *GIF) FrameRevision() (revision uint64) {
	revision = g.frameRevision
	return
}

// Close stops playback and marks the drawable source unavailable.
func (g *GIF) Close() {
	g.closed = true
	g.playing = false
	g.Source.ready = false
	g.Source.value = js.Undefined()
	g.Source.prepare = nil
	g.frames = nil
	g.delays = nil
	g.canvas = js.Undefined()
	g.context = js.Undefined()
	g.OnLoad = nil
	g.OnError = nil
}
