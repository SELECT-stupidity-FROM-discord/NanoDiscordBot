package canvas

import (
	"image"
	"image/color"
	"math"
)

// Round is an anti-aliased rounded rectangle mask; a square with R at half its width is a disc.
type Round struct {
	W, H int
	R    float64
}

func (Round) ColorModel() color.Model { return color.AlphaModel }

func (r Round) Bounds() image.Rectangle { return image.Rect(0, 0, r.W, r.H) }

func (r Round) At(x, y int) color.Color {
	dx := math.Max(0, math.Abs(float64(x)+.5-float64(r.W)/2)-float64(r.W)/2+r.R)
	dy := math.Max(0, math.Abs(float64(y)+.5-float64(r.H)/2)-float64(r.H)/2+r.R)
	return color.Alpha{uint8(255 * max(0, min(1, r.R-math.Hypot(dx, dy)+.5)))}
}
