//go:build js && wasm

package examples

import (
	"math"

	"github.com/z46-dev/wasmdraw"
	"github.com/z46-dev/wasmdraw/ctx2d"
)

const (
	raySphereCount      = 5
	rayMaximumDimension = 512
)

var (
	rayCanvas                        *wasmdraw.OffscreenCanvas
	rayContext                       *ctx2d.Context
	rayImage                         *ctx2d.ImageData
	rayPixels                        []byte
	rayDirections                    [3][]float32
	rayWidth, rayHeight              int
	rayElapsed, rayRenderAccumulator float64
	raySphereX                       [raySphereCount]float32
	raySphereY                       [raySphereCount]float32
	raySphereZ                       [raySphereCount]float32
	raySphereRadius                  = [raySphereCount]float32{2.5, 0.3, 0.48, 0.72, 0.95}
	raySphereRadiusSquared           = [raySphereCount]float32{6.25, 0.09, 0.2304, 0.5184, 0.9025}
	raySphereRed                     = [raySphereCount]float32{233, 124, 23, 80, 140}
	raySphereGreen                   = [raySphereCount]float32{180, 124, 180, 80, 23}
	raySphereBlue                    = [raySphereCount]float32{80, 124, 140, 23, 80}
)

func normalize3(x, y, z float64) (normalX, normalY, normalZ float64) {
	var length float64 = math.Sqrt(x*x + y*y + z*z)
	if length > 0 {
		normalX, normalY, normalZ = x/length, y/length, z/length
	}
	return
}

func initializeRaytracer(width, height float64) {
	var scale float64 = math.Min(1, rayMaximumDimension/math.Max(width, height))
	var nextWidth, nextHeight int = max(1, int(math.Round(width*scale))), max(1, int(math.Round(height*scale)))
	if nextWidth == rayWidth && nextHeight == rayHeight {
		return
	}
	rayWidth, rayHeight = nextWidth, nextHeight
	if rayCanvas == nil {
		rayCanvas = wasmdraw.NewOffscreenCanvas(float64(rayWidth), float64(rayHeight))
		var err error
		if rayContext, err = ctx2d.GetOffscreenContext(rayCanvas, ctx2d.DefaultOptions().WithAlpha(false)); err != nil {
			panic(err)
		}
	} else {
		rayCanvas.SetSize(float64(rayWidth), float64(rayHeight))
		rayImage.Close()
	}
	rayImage = rayContext.CreateImageData(float64(rayWidth), float64(rayHeight))
	rayPixels = make([]byte, rayWidth*rayHeight*4)
	for axis := range 3 {
		rayDirections[axis] = make([]float32, rayWidth*rayHeight)
	}

	var eyeX, eyeY, eyeZ float64 = normalize3(-15, 25, -15)
	var rightX, rightY, rightZ float64 = normalize3(-eyeZ, 0, eyeX)
	var upX, upY, upZ float64 = normalize3(rightY*eyeZ-rightZ*eyeY, rightZ*eyeX-rightX*eyeZ, rightX*eyeY-rightY*eyeX)
	var halfWidth float64 = math.Tan(75 * math.Pi / 360)
	var halfHeight float64 = float64(rayHeight) / float64(rayWidth) * halfWidth
	for y := range rayHeight {
		var vertical float64 = (float64(y)/float64(max(rayHeight-1, 1))*2 - 1) * halfHeight
		for x := range rayWidth {
			var horizontal float64 = (float64(x)/float64(max(rayWidth-1, 1))*2 - 1) * halfWidth
			var directionX, directionY, directionZ float64 = normalize3(
				eyeX+rightX*horizontal+upX*vertical,
				eyeY+rightY*horizontal+upY*vertical,
				eyeZ+rightZ*horizontal+upZ*vertical,
			)
			var index int = y*rayWidth + x
			rayDirections[0][index], rayDirections[1][index], rayDirections[2][index] = float32(directionX), float32(directionY), float32(directionZ)
		}
	}
}

func updateRaySpheres(elapsed float64) {
	raySphereX[0], raySphereY[0], raySphereZ[0] = 0, 0, 0
	var radii [4]float64 = [4]float64{6, 8, 10, 12}
	var speeds [4]float64 = [4]float64{1, 0.5, 0.32, 0.2}
	for index := range 4 {
		var angle float64 = elapsed * speeds[index]
		raySphereX[index+1] = float32(math.Sin(angle) * radii[index])
		raySphereY[index+1] = float32(math.Sin(angle) * 1.4)
		raySphereZ[index+1] = float32(math.Cos(angle) * radii[index])
	}
}

func intersectRay(originX, originY, originZ, directionX, directionY, directionZ float32, ignored int) (distance float32, sphere int) {
	distance, sphere = float32(math.Inf(1)), -1
	for index := range raySphereCount {
		if index == ignored {
			continue
		}
		var offsetX, offsetY, offsetZ float32 = raySphereX[index] - originX, raySphereY[index] - originY, raySphereZ[index] - originZ
		var projection float32 = offsetX*directionX + offsetY*directionY + offsetZ*directionZ
		var discriminant float32 = raySphereRadiusSquared[index] - (offsetX*offsetX + offsetY*offsetY + offsetZ*offsetZ) + projection*projection
		if discriminant > 0 {
			var candidate float32 = projection - float32(math.Sqrt(float64(discriminant)))
			if candidate > 0.001 && candidate < distance {
				distance, sphere = candidate, index
			}
		}
	}
	return
}

// rayOccluded reports whether another planet blocks a finite ray toward the sun.
func rayOccluded(originX, originY, originZ, directionX, directionY, directionZ, maximumDistance float32, ignored int) (occluded bool) {
	for index := 1; index < raySphereCount; index++ {
		if index == ignored {
			continue
		}
		var offsetX, offsetY, offsetZ float32 = raySphereX[index] - originX, raySphereY[index] - originY, raySphereZ[index] - originZ
		var projection float32 = offsetX*directionX + offsetY*directionY + offsetZ*directionZ
		var discriminant float32 = raySphereRadiusSquared[index] - (offsetX*offsetX + offsetY*offsetY + offsetZ*offsetZ) + projection*projection
		if discriminant > 0 {
			var candidate float32 = projection - float32(math.Sqrt(float64(discriminant)))
			if candidate > 0.001 && candidate < maximumDistance {
				occluded = true
				return
			}
		}
	}
	return
}

func shadeRay(originX, originY, originZ, directionX, directionY, directionZ float32) (red, green, blue float32) {
	var distance float32
	var sphere int
	distance, sphere = intersectRay(originX, originY, originZ, directionX, directionY, directionZ, -1)
	if sphere < 0 {
		return
	}
	if sphere == 0 {
		red, green, blue = raySphereRed[0], raySphereGreen[0], raySphereBlue[0]
		return
	}
	var pointX, pointY, pointZ float32 = originX + directionX*distance, originY + directionY*distance, originZ + directionZ*distance
	var normalX, normalY, normalZ float32 = (pointX - raySphereX[sphere]) / raySphereRadius[sphere], (pointY - raySphereY[sphere]) / raySphereRadius[sphere], (pointZ - raySphereZ[sphere]) / raySphereRadius[sphere]
	var lightDistance float32 = float32(math.Sqrt(float64(pointX*pointX + pointY*pointY + pointZ*pointZ)))
	var lightX, lightY, lightZ float32 = -pointX / lightDistance, -pointY / lightDistance, -pointZ / lightDistance
	var lambert float32 = max(0, normalX*lightX+normalY*lightY+normalZ*lightZ)
	if rayOccluded(pointX+normalX*0.01, pointY+normalY*0.01, pointZ+normalZ*0.01, lightX, lightY, lightZ, lightDistance-raySphereRadius[0], sphere) {
		lambert = 0
	}
	var brightness float32 = 0.12 + lambert*0.72
	red, green, blue = raySphereRed[sphere]*brightness, raySphereGreen[sphere]*brightness, raySphereBlue[sphere]*brightness

	var reflectionDot float32 = directionX*normalX + directionY*normalY + directionZ*normalZ
	var reflectionX, reflectionY, reflectionZ float32 = directionX - 2*reflectionDot*normalX, directionY - 2*reflectionDot*normalY, directionZ - 2*reflectionDot*normalZ
	var reflectedSphere int
	_, reflectedSphere = intersectRay(pointX+normalX*0.01, pointY+normalY*0.01, pointZ+normalZ*0.01, reflectionX, reflectionY, reflectionZ, sphere)
	if reflectedSphere >= 0 {
		red += raySphereRed[reflectedSphere] * 0.12
		green += raySphereGreen[reflectedSphere] * 0.12
		blue += raySphereBlue[reflectedSphere] * 0.12
	}
	return
}

func renderRaytracedFrame() {
	for index := range rayWidth * rayHeight {
		var red, green, blue float32 = shadeRay(15, -25, 15, rayDirections[0][index], rayDirections[1][index], rayDirections[2][index])
		var pixel int = index * 4
		rayPixels[pixel], rayPixels[pixel+1], rayPixels[pixel+2], rayPixels[pixel+3] = byte(min(red, 255)), byte(min(green, 255)), byte(min(blue, 255)), 255
	}
	rayImage.SetData(rayPixels)
	rayContext.PutImageData(rayImage, 0, 0)
}

// RaytracedExample renders the old ray-sphere scene through an allocation-free Canvas 2D pixel pipeline.
func RaytracedExample(dt, width, height float64) {
	initializeRaytracer(width, height)
	rayElapsed += dt
	rayRenderAccumulator += dt
	if rayRenderAccumulator >= 1.0/30.0 {
		updateRaySpheres(rayElapsed)
		renderRaytracedFrame()
		rayRenderAccumulator = math.Mod(rayRenderAccumulator, 1.0/30.0)
	}
	ctx.FillStyle = "#000000"
	ctx.FillRect(0, 0, width, height)
	ctx.ImageSmoothingEnabled = true
	ctx.ImageSmoothingQuality = ctx2d.ImageSmoothingQualityHigh
	ctx.DrawImage(rayCanvas, 0, 0, width, height)
}
