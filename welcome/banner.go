package welcome

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"

	"github.com/dustin/go-humanize"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

//go:embed template.png
var template []byte

var (
	orange = image.NewUniform(color.RGBA{0xff, 0x69, 0x45, 0xff})
	cream  = image.NewUniform(color.RGBA{0xff, 0xf1, 0xde, 0xff})
	sand   = image.NewUniform(color.RGBA{0xd1, 0xc5, 0xb9, 0xff})
)

const nameWidth = 560

type Banner struct {
	base              image.Image
	bold, heavy, demi *opentype.Font
}

func Load(path string) (*Banner, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	collection, err := opentype.ParseCollection(data)
	if err != nil {
		return nil, err
	}
	fonts := map[string]*opentype.Font{}
	for i := range collection.NumFonts() {
		f, err := collection.Font(i)
		if err != nil {
			return nil, err
		}
		name, err := f.Name(nil, sfnt.NameIDFull)
		if err != nil {
			return nil, err
		}
		fonts[name] = f
	}
	b := &Banner{bold: fonts["Avenir Next Bold"], heavy: fonts["Avenir Next Heavy"], demi: fonts["Avenir Next Demi Bold"]}
	if b.bold == nil || b.heavy == nil || b.demi == nil {
		return nil, fmt.Errorf("%s is not Avenir Next", path)
	}
	b.base, err = png.Decode(bytes.NewReader(template))
	return b, err
}

func (b *Banner) Render(avatar image.Image, name, username string, number int) ([]byte, error) {
	canvas := image.NewRGBA(b.base.Bounds())
	draw.Draw(canvas, canvas.Bounds(), b.base, image.Point{}, draw.Src)

	spot := image.Rect(122, 205, 336, 419)
	scaled := image.NewRGBA(image.Rect(0, 0, spot.Dx(), spot.Dy()))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), avatar, avatar.Bounds(), xdraw.Src, nil)
	draw.DrawMask(canvas, spot, scaled, image.Point{}, disc(spot.Dx()), image.Point{}, draw.Over)

	write(canvas, orange, face(b.bold, 28), 448, 175, 183, "WELCOME TO NANO")
	if !covers(b.heavy, name) {
		name = username
	}
	nameFace, name := b.fit(name)
	write(canvas, cream, nameFace, 448, 283, -171, name)
	write(canvas, sand, face(b.demi, 29), 446, 342, 0, "Member #"+humanize.Comma(int64(number)))

	var out bytes.Buffer
	err := png.Encode(&out, canvas)
	return out.Bytes(), err
}

func (b *Banner) fit(name string) (font.Face, string) {
	size := 92.0
	f := face(b.heavy, size)
	for size > 48 && font.MeasureString(f, name).Ceil() > nameWidth {
		size -= 4
		f = face(b.heavy, size)
	}
	if font.MeasureString(f, name).Ceil() <= nameWidth {
		return f, name
	}
	runes := []rune(name)
	for font.MeasureString(f, string(runes)+"…").Ceil() > nameWidth {
		runes = runes[:len(runes)-1]
	}
	return f, string(runes) + "…"
}

func write(dst draw.Image, ink image.Image, f font.Face, x, y int, tracking fixed.Int26_6, s string) {
	d := font.Drawer{Dst: dst, Src: ink, Face: f, Dot: fixed.P(x, y)}
	prev := rune(-1)
	for _, r := range s {
		if prev >= 0 {
			d.Dot.X += f.Kern(prev, r) + tracking
		}
		d.DrawString(string(r))
		prev = r
	}
}

func face(f *opentype.Font, size float64) font.Face {
	face, _ := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72})
	return face
}

func covers(f *opentype.Font, s string) bool {
	var buf sfnt.Buffer
	for _, r := range s {
		if i, err := f.GlyphIndex(&buf, r); err != nil || i == 0 {
			return false
		}
	}
	return true
}

type disc int

func (disc) ColorModel() color.Model { return color.AlphaModel }

func (d disc) Bounds() image.Rectangle { return image.Rect(0, 0, int(d), int(d)) }

func (d disc) At(x, y int) color.Color {
	r := float64(d) / 2
	edge := r - math.Hypot(float64(x)+.5-r, float64(y)+.5-r) + .5
	return color.Alpha{uint8(255 * max(0, min(1, edge)))}
}
