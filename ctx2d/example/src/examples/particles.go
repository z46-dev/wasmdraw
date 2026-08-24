//go:build js && wasm

package examples

import (
	"math"
	"syscall/js"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d"
)

const (
	particleCount = 500_000
	particleScale = 1
)

const (
	particleX = iota
	particleY
	particleVX
	particleVY
	particleAttraction
	particleCurl
	particleFields
)

var (
	// Structure-of-arrays storage keeps each simulation field contiguous and avoids hundreds of thousands of heap-visible particle structs.
	particleData   [particleFields][]float32
	particleColor  []uint32
	particlePixels []byte

	particleCanvas                 *wasmdraw.OffscreenCanvas
	particleCtx                    *ctx2d.Context
	particleImage                  *ctx2d.ImageData
	particleWidth, particleHeight  int
	particleMouseX, particleMouseY float32 = 0.5, 0.5
	particleMouseMove              *wasmdraw.EventHandlerHandle
	particleResizeWidth            int
	particleResizeHeight           int
	particleResizeStable           float64
)

func spawnParticleGrid() {
	var (
		aspect              float64 = float64(particleWidth) / float64(particleHeight)
		columns             int     = max(1, int(math.Ceil(math.Sqrt(float64(particleCount)*aspect))))
		rows                int     = int(math.Ceil(float64(particleCount) / float64(columns)))
		invColumns, invRows float32 = 1 / float32(columns), 1 / float32(rows)
	)

	for i := range particleCount {
		var (
			column, row int     = i % columns, i / columns
			x, y        float32 = (float32(column) + 0.5) * invColumns, (float32(row) + 0.5) * invRows
		)

		particleData[particleX][i] = x * float32(particleWidth)
		particleData[particleY][i] = y * float32(particleHeight)

		var hash uint32 = uint32(i) * uint32(2654435761)
		particleData[particleVX][i] = (float32(hash&1023)/1023 - 0.5) * 8
		particleData[particleVY][i] = (0.5 - float32((hash*uint32(2246822519))&1023)/1023) * 8

		var variation float32 = float32(i&255) * (1.0 / 255.0)
		particleData[particleAttraction][i] = 0.75 + variation*0.9
		particleData[particleCurl][i] = (variation - 0.5) * 0.32

		var r, g, b uint32 = 60 + uint32(195*x), 40 + uint32(180*y), 255 - uint32(150*x) + uint32(40*y)
		particleColor[i] = r | g<<8 | b<<16
	}
}

func initParticles(width, height float64) {
	if particleMouseMove == nil {
		particleMouseMove = canvas.AddEventListener(wasmdraw.EventType_MouseMove, func(e js.Value) (o any) {
			var (
				clientX, clientY      float64 = e.Get("clientX").Float(), e.Get("clientY").Float()
				drawWidth, drawHeight float64 = canvas.ElementSize()
			)

			if drawWidth <= 0 || drawHeight <= 0 {
				return
			}

			particleMouseX = float32(clientX / drawWidth)
			particleMouseY = float32(clientY / drawHeight)
			return
		})
	}

	for field := range particleFields {
		particleData[field] = make([]float32, particleCount)
	}

	particleColor = make([]uint32, particleCount)
	particleWidth = max(1, int(math.Ceil(width*particleScale)))
	particleHeight = max(1, int(math.Ceil(height*particleScale)))

	if particleCanvas == nil {
		particleCanvas = wasmdraw.NewOffscreenCanvas(float64(particleWidth), float64(particleHeight))

		var err error
		if particleCtx, err = ctx2d.GetOffscreenContext(particleCanvas, nil); err != nil {
			panic(err)
		}
	} else {
		particleCanvas.SetSize(float64(particleWidth), float64(particleHeight))
	}

	particleImage = particleCtx.CreateImageData(float64(particleWidth), float64(particleHeight))
	particlePixels = make([]byte, particleWidth*particleHeight*4)
	spawnParticleGrid()
}

func resizeParticles(width, height int) {
	var (
		oldWidth, oldHeight int     = particleWidth, particleHeight
		scaleX              float32 = float32(width) / float32(oldWidth)
		scaleY              float32 = float32(height) / float32(oldHeight)
		xData                       = particleData[particleX]
		yData                       = particleData[particleY]
		vxData                      = particleData[particleVX]
		vyData                      = particleData[particleVY]
	)

	for i := range particleCount {
		xData[i] *= scaleX
		yData[i] *= scaleY
		vxData[i] *= scaleX
		vyData[i] *= scaleY
	}

	particleWidth, particleHeight = width, height
	particleCanvas.SetSize(float64(width), float64(height))
	particleImage.Close()
	particleImage = particleCtx.CreateImageData(float64(width), float64(height))

	var requiredPixels int = width * height * 4
	if cap(particlePixels) >= requiredPixels {
		particlePixels = particlePixels[:requiredPixels]
		clear(particlePixels)
	} else {
		particlePixels = make([]byte, requiredPixels)
	}
}

func saturatingAdd(value byte, addition uint32) (r byte) {
	var result uint32 = uint32(value) + addition
	if result > 255 {
		return 255
	}

	r = byte(result)
	return
}

func updateAndRasterParticles(dt float64) {
	var (
		step             float32 = float32(min(dt, 1.0/30.0))
		width, height    float32 = float32(particleWidth), float32(particleHeight)
		targetX, targetY float32 = particleMouseX * width, particleMouseY * height
		xData                    = particleData[particleX]
		yData                    = particleData[particleY]
		vxData                   = particleData[particleVX]
		vyData                   = particleData[particleVY]
		attractionData           = particleData[particleAttraction]
		curlData                 = particleData[particleCurl]
		pixels                   = particlePixels
		colors                   = particleColor
		pixelWidth               = particleWidth
		pixelHeight              = particleHeight
	)

	clear(pixels)

	for i := range particleCount {
		var (
			x, y             float32 = xData[i], yData[i]
			vx, vy           float32 = vxData[i], vyData[i]
			dx, dy           float32 = targetX - x, targetY - y
			attraction, curl float32 = attractionData[i], curlData[i]
		)

		vx += (dx*attraction - dy*curl) * step
		vy += (dy*attraction + dx*curl) * step
		vx *= 0.9992
		vy *= 0.9992
		x += vx * step
		y += vy * step

		xData[i], yData[i] = x, y
		vxData[i], vyData[i] = vx, vy

		var px, py int = int(x), int(y)
		if uint(px) >= uint(pixelWidth) || uint(py) >= uint(pixelHeight) {
			continue
		}

		var (
			pixel int    = (py*pixelWidth + px) * 4
			color uint32 = colors[i]
		)

		pixels[pixel] = saturatingAdd(pixels[pixel], color&255)
		pixels[pixel+1] = saturatingAdd(pixels[pixel+1], (color>>8)&255)
		pixels[pixel+2] = saturatingAdd(pixels[pixel+2], (color>>16)&255)
		pixels[pixel+3] = 255
	}

	particleImage.SetData(particlePixels)
	particleCtx.PutImageData(particleImage, 0, 0)
}

func ParticlesExample(dt, width, height float64) {
	if particleImage == nil {
		initParticles(width, height)
	}

	ctx.FillStyle = "black"
	ctx.FillRect(0, 0, width, height)

	var newWidth, newHeight int = max(1, int(math.Ceil(width*particleScale))), max(1, int(math.Ceil(height*particleScale)))
	if newWidth != particleWidth || newHeight != particleHeight {
		if newWidth != particleResizeWidth || newHeight != particleResizeHeight {
			particleResizeWidth, particleResizeHeight = newWidth, newHeight
			particleResizeStable = 0
		} else {
			particleResizeStable += dt
			if particleResizeStable >= 0.12 {
				resizeParticles(newWidth, newHeight)
				particleResizeStable = 0
			}
		}
	} else {
		particleResizeWidth, particleResizeHeight = newWidth, newHeight
		particleResizeStable = 0
	}

	updateAndRasterParticles(dt)

	ctx.ImageSmoothingEnabled = false
	ctx.DrawImage(particleCanvas, 0, 0, width, height)
}
