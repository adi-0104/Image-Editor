// Package png allows for loading png images and applying
// image flitering effects on them.
package png

import (
	"image/color"
)

// Grayscale applies a grayscale filtering effect to the image
func (img *Image) Grayscale() {

	// Bounds returns defines the dimensions of the image. Always
	// use the bounds Min and Max fields to get out the width
	// and height for the image
	bounds := img.out.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			//Returns the pixel (i.e., RGBA) value at a (x,y) position
			// Note: These get returned as int32 so based on the math you'll
			// be performing you'll need to do a conversion to float64(..)
			r, g, b, a := img.in.At(x, y).RGBA()

			//Note: The values for r,g,b,a for this assignment will range between [0, 65535].
			//For certain computations (i.e., convolution) the values might fall outside this
			// range so you need to clamp them between those values.
			greyC := clamp(float64(r+g+b) / 3)

			//Note: The values need to be stored back as uint16 (I know weird..but there's valid reasons
			// for this that I won't get into right now).
			img.out.Set(x, y, color.RGBA64{greyC, greyC, greyC, uint16(a)})
		}
	}
}

var (
	sharpenKernel = [9]float64{0, -1, 0, -1, 5, -1, 0, -1, 0}
	edgeKernel    = [9]float64{-1, -1, -1, -1, 8, -1, -1, -1, -1}
	blurKernel    = [9]float64{1.0 / 9, 1.0 / 9, 1.0 / 9, 1.0 / 9, 1.0 / 9, 1.0 / 9, 1.0 / 9, 1.0 / 9, 1.0 / 9}
)

// convolve applies the given 3x3 kernel to img.in and writes results to img.out.
// It only processes rows from startY to endY
func (img *Image) convolve(kernel [9]float64, startY, endY int) {
	bounds := img.in.Bounds()
	kDim := 3

	for y := startY; y < endY; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// calculate with centerd kernel
			var rSum, gSum, bSum float64
			// extract channel a
			_, _, _, a := img.in.At(x, y).RGBA()
			for ky := -1; ky <= 1; ky++ {
				for kx := -1; kx <= 1; kx++ {
					nx, ny := x+kx, y+ky
					//  skip out of bounds
					if nx < bounds.Min.X || nx >= bounds.Max.X || ny < bounds.Min.Y || ny >= bounds.Max.Y {
						// skip padded pixels
						continue
					}
					// extract and process rgb channels
					r, g, b, _ := img.in.At(nx, ny).RGBA()
					weight := kernel[(ky+1)*kDim+(kx+1)]
					rSum += float64(r) * weight
					gSum += float64(g) * weight
					bSum += float64(b) * weight
				}
			}
			img.out.Set(x, y, color.RGBA64{clamp(rSum), clamp(gSum), clamp(bSum), uint16(a)})
		}
	}
}

// effects
func (img *Image) Sharpen() {
	bounds := img.in.Bounds()
	img.convolve(sharpenKernel, bounds.Min.Y, bounds.Max.Y)
}
func (img *Image) Edge() {
	bounds := img.in.Bounds()
	img.convolve(edgeKernel, bounds.Min.Y, bounds.Max.Y)
}
func (img *Image) Blur() {
	bounds := img.in.Bounds()
	img.convolve(blurKernel, bounds.Min.Y, bounds.Max.Y)
}
