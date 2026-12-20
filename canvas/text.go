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

func Drawable(f *opentype.Font, s string) string {
	var buf sfnt.Buffer
	kept := strings.Map(func(r rune) rune {
		if glyph, err := f.GlyphIndex(&buf, r); err != nil || glyph == 0 {
			return -1
		}
		return r
	}, s)
	kept = strings.Join(strings.Fields(strings.ReplaceAll(kept, "()", "")), " ")
	return strings.ReplaceAll(kept, " ,", ",")
}

func Clamp(f font.Face, s string, width, limit int) []string {
	if r := []rune(s); len(r) > 120 {
		s = string(r[:120])
	}
	lines := Wrap(f, strings.Join(strings.Fields(s), " "), width)
	if len(lines) == 0 {
		return []string{""}
	}
	if len(lines) > limit {
		last := []rune(lines[limit-1])
		for len(last) > 0 && font.MeasureString(f, string(last)+"…").Ceil() > width {
			last = last[:len(last)-1]
		}
		lines = append(lines[:limit-1], strings.TrimSpace(string(last))+"…")
	}
	return lines
}
