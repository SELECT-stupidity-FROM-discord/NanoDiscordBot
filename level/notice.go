package level

import (
	"image"
	"image/draw"
	"math"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
)

// notice is the level-up card, 664 to 976 wide to suit the name.
func notice(avatar image.Image, name string, level int) *image.RGBA {
	const intro, narrowest, widest = "Reached ", 664, 976
	reached := "level " + strconv.Itoa(level)
	start := width(bold, 41, intro)
	wanted := math.Max(236+width(bold, 58, name), 238+start+width(bold, 41, reached)) + 88
	w := int(math.Min(widest, math.Max(narrowest, math.Ceil(wanted/4)*4)))
	room := float64(w - 326)
	title, size := fit(bold, 58, 39, room, name)

	right := func(size float64, s string) float64 {
		bounds, _ := font.BoundString(canvas.Face(bold, size), s)
		return math.Min(room, float64(bounds.Max.X)/64)
	}
	edge := math.Max(236+right(size, title), 238+start+right(41, reached))
	shift := int(math.Round((float64(w) - 48 - edge) / 2))

	img := image.NewRGBA(image.Rect(0, 0, w, 240))
	draw.Draw(img, img.Bounds(), rgb(0xfaf4e9), image.Point{}, draw.Src)
	spot := image.Rect(48, 45, 198, 195).Add(image.Pt(shift, 0))
	fill(img, rgb(0xeadfcf), spot, 75)
	if avatar != nil {
		face := image.NewRGBA(image.Rect(0, 0, 150, 150))
		xdraw.CatmullRom.Scale(face, face.Bounds(), avatar, square(avatar), xdraw.Src, nil)
		draw.DrawMask(img, spot, face, image.Point{}, canvas.Round{W: 150, H: 150, R: 75}, image.Point{}, draw.Over)
	} else {
		write(img, bold, 80, ink, float64(123+shift), 120, center, initial(name))
	}
	x := float64(shift)
	write(img, bold, size, ink, x+236, 89, left, title)
	write(img, bold, 41, rgb(0x605a53), x+238, 157, left, intro)
	write(img, bold, 41, rgb(0xd84920), x+238+start, 157, left, reached)
	return img
}

func square(img image.Image) image.Rectangle {
	b := img.Bounds()
	d := min(b.Dx(), b.Dy())
	return image.Rect(0, 0, d, d).Add(b.Min).Add(image.Pt((b.Dx()-d)/2, (b.Dy()-d)/2))
}

func initial(name string) string {
	return strings.ToUpper(string([]rune(name)[:1]))
}
