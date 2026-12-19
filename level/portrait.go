package level

import (
	"image"
	"image/draw"
	"math"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// portrait lays the photo and handle onto the template's tilted polaroid, under its tape.
func portrait(card *image.RGBA, avatar image.Image, name, username string) {
	mount := image.NewRGBA(image.Rect(0, 0, 352, 386))
	photo := image.Rect(16, 16, 336, 336)
	if avatar != nil {
		xdraw.CatmullRom.Scale(mount, photo, avatar, square(avatar), xdraw.Src, nil)
	} else {
		draw.Draw(mount, photo, rgb(0xd9dff0), image.Point{}, draw.Src)
		write(mount, bold, 186, blue, 176, 176, center, strings.ToUpper(string([]rune(name)[:1])))
	}
	handle, size := fit(script, 32, 22, 304, "@"+username)
	write(mount, script, size, blue, 21, 361, left, handle)

	sin, cos := math.Sincos(-.049)
	layer := image.NewRGBA(card.Bounds())
	xdraw.CatmullRom.Transform(layer, f64.Aff3{cos, -sin, 385 - cos*176 + sin*193, sin, cos, 273 - sin*176 - cos*193}, mount, mount.Bounds(), xdraw.Over, nil)
	tape(layer)
	draw.Draw(card, card.Bounds(), layer, image.Point{}, draw.Over)
}

// tape tints the part of the layer under the strip the template already has.
func tape(layer *image.RGBA) {
	sin, cos := math.Sincos(.037)
	for y := 55; y < 110; y++ {
		for x := 285; x < 465; x++ {
			dx, dy := float64(x)+.5-373, float64(y)+.5-81
			u, v := dx*cos+dy*sin, dy*cos-dx*sin
			cover := max(0, min(1, 18.5-math.Abs(v), 81.5-math.Abs(u)))
			i := layer.PixOffset(x, y)
			alpha := .48 * cover
			for c, tint := range [3]float64{230, 202, 149} {
				layer.Pix[i+c] = uint8(float64(layer.Pix[i+c])*(1-alpha) + tint*alpha*float64(layer.Pix[i+3])/255)
			}
		}
	}
}
