package level

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

type align int

const (
	left align = iota
	center
	right
)

func rgb(hex uint32) *image.Uniform {
	return image.NewUniform(color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 0xff})
}

var (
	ink   = rgb(0x211e1a)
	paper = rgb(0xf8eed9)
	red   = rgb(0xed4d27)
	blue  = rgb(0x194789)
)

func width(f *opentype.Font, size float64, s string) float64 {
	return float64(font.MeasureString(canvas.Face(f, size), s)) / 64
}

// write puts the visible middle of s on y.
func write(dst draw.Image, f *opentype.Font, size float64, ink image.Image, x, y float64, a align, s string) {
	face := canvas.Face(f, size)
	bounds, _ := font.BoundString(face, s)
	x -= width(f, size, s) * float64(a) / 2
	y -= float64(bounds.Min.Y+bounds.Max.Y) / 128
	canvas.Write(dst, ink, face, int(math.Round(x)), int(math.Round(y)), 0, s)
}

// fitted is the largest size up to desired at which s fits the room.
func fitted(f *opentype.Font, desired, room float64, s string) float64 {
	return math.Min(desired, math.Floor(desired*room/math.Max(1, width(f, desired, s))))
}

// fit shrinks s to the room, and cuts it short once it is at the smallest size.
func fit(f *opentype.Font, size, smallest, room float64, s string) (string, float64) {
	for size > smallest && width(f, size, s) > room {
		size--
	}
	for runes := []rune(s); len(runes) > 1 && width(f, size, s) > room; {
		runes = runes[:len(runes)-1]
		s = string(runes) + "…"
	}
	return s, size
}

func fill(dst draw.Image, ink image.Image, r image.Rectangle, radius float64) {
	draw.DrawMask(dst, r, ink, image.Point{}, canvas.Round{W: r.Dx(), H: r.Dy(), R: radius}, image.Point{}, draw.Over)
}

// circle draws the photo round, or the first letter of the name without one.
func circle(dst draw.Image, photo image.Image, at image.Point, d int, back image.Image, letter float64, name string) {
	spot := image.Rect(0, 0, d, d).Add(at).Sub(image.Pt(d/2, d/2))
	fill(dst, back, spot, float64(d)/2)
	if photo == nil {
		write(dst, bold, letter, ink, float64(at.X), float64(at.Y), center, strings.ToUpper(string([]rune(name)[:1])))
		return
	}
	scaled := image.NewRGBA(image.Rect(0, 0, d, d))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), photo, square(photo), xdraw.Src, nil)
	draw.DrawMask(dst, spot, scaled, image.Point{}, canvas.Round{W: d, H: d, R: float64(d) / 2}, image.Point{}, draw.Over)
}

func square(img image.Image) image.Rectangle {
	b := img.Bounds()
	d := min(b.Dx(), b.Dy())
	return image.Rect(0, 0, d, d).Add(b.Min).Add(image.Pt((b.Dx()-d)/2, (b.Dy()-d)/2))
}
