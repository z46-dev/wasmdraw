//go:build js && wasm

package examples

import (
	"fmt"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
)

var (
	pikachuGIF *wasmdraw.GIF
	gifError   string
)

// GIFExample shows the shared GIF playback controls on Canvas 2D.
func GIFExample(dt, width, height float64) {
	if pikachuGIF == nil {
		pikachuGIF = wasmdraw.LoadGIF("../../../assets/pikachu.gif")
		pikachuGIF.OnError = func(err error) {
			gifError = err.Error()
		}
		canvas.AddEventListener(wasmdraw.EventType_KeyDown, func(event js.Value) (result any) {
			switch event.Get("code").String() {
			case "Space":
				if pikachuGIF.Playing() {
					pikachuGIF.Pause()
				} else {
					pikachuGIF.Play()
				}
				event.Call("preventDefault")
			case "KeyR":
				pikachuGIF.Reverse()
			}
			return
		})
	}

	ctx.FillStyle = "#111827"
	ctx.FillRect(0, 0, width, height)
	var status string = "Loading GIF..."
	if pikachuGIF.Source.Ready() {
		var size float64 = min(240, min(width, height)*0.55)
		ctx.DrawImage(pikachuGIF, (width-size)/2, (height-size)/2, size, size)
		var playback string = "Paused"
		if pikachuGIF.Playing() {
			playback = "Playing"
		}
		status = fmt.Sprintf("Frame %d/%d | %s | Space pause/play | R reverse", pikachuGIF.CurrentFrame()+1, pikachuGIF.FrameCount(), playback)
	} else if gifError != "" {
		status = "GIF error: " + gifError
	}
	ctx.FillStyle = "#ffffff"
	ctx.Font = "16px sans-serif"
	ctx.TextAlign = "center"
	ctx.TextBaseline = "bottom"
	ctx.FillText(status, width/2, height-24)
}
