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
	"strings"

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

	if !covers(b.heavy, name) {
		name = username
	}
	size, lines := b.wrap(name)
	capHeight, lineHeight := size*0.708, size*1.08
	block := capHeight + lineHeight*float64(len(lines)-1)
	top := int(208 - block/2)
	write(canvas, orange, face(b.bold, 28), 448, top, 183, "WELCOME TO NANO")
	for i, line := range lines {
		y := float64(top+43) + capHeight + lineHeight*float64(i)
		write(canvas, cream, face(b.heavy, size), 448, int(y), fixed.Int26_6(-size*1.86), line)
	}
	write(canvas, sand, face(b.demi, 29), 446, int(float64(top+102)+block), 0, "Member #"+humanize.Comma(int64(number)))

	var out bytes.Buffer
	err := png.Encode(&out, canvas)
	return out.Bytes(), err
}

func (b *Banner) wrap(name string) (float64, []string) {
	for size := 92.0; ; size -= 4 {
		lines := split(face(b.heavy, size), name)
		if len(lines) == 1 || len(lines) == 2 && size <= 72 || size <= 24 {
			return size, lines
		}
	}
}

func split(f font.Face, name string) []string {
	var lines []string
	runes := []rune(strings.TrimSpace(name))
	for len(runes) > 0 {
		n := len(runes)
		for n > 1 && font.MeasureString(f, string(runes[:n])).Ceil() > nameWidth {
			n--
		}
		if n < len(runes) {
			for i := n; i > 0; i-- {
				if runes[i] == ' ' || strings.ContainsRune("_.-", runes[i-1]) {
					n = i
					break
				}
			}
		}
		lines = append(lines, strings.TrimSpace(string(runes[:n])))
		runes = []rune(strings.TrimSpace(string(runes[n:])))
	}
	return lines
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
