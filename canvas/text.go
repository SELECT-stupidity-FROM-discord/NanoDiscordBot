package canvas

import (
	"image"
	"image/draw"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

func Face(f *opentype.Font, size float64) font.Face {
	face, _ := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72})
	return face
}

func Write(dst draw.Image, ink image.Image, f font.Face, x, y int, tracking fixed.Int26_6, s string) {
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

func Wrap(f font.Face, s string, width int) []string {
	var lines []string
	runes := []rune(strings.TrimSpace(s))
	for len(runes) > 0 {
		n := len(runes)
		for n > 1 && font.MeasureString(f, string(runes[:n])).Ceil() > width {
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

func Covers(f *opentype.Font, s string) bool {
	var buf sfnt.Buffer
	for _, r := range s {
		if i, err := f.GlyphIndex(&buf, r); err != nil || i == 0 {
			return false
		}
	}
	return true
}
