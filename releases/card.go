package releases

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"strings"
	"time"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
)

const (
	cardW, artW, artH, edge = 1000, 200, 300, 28
	gutter                  = 32
)

var (
	ground = ink(0x0d0c0b)
	paper  = ink(0xede6d8)
	muted  = ink(0xa39c90)
	accent = ink(0xff4a2b)
)

func ink(rgb uint32) *image.Uniform {
	return image.NewUniform(color.NRGBA{uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb), 0xff})
}

func crop(art image.Image) image.Rectangle {
	box := art.Bounds()
	w, h := box.Dx(), box.Dy()
	if w*artH > h*artW {
		w = h * artW / artH
	} else {
		h = w * artH / artW
	}
	x, y := box.Min.X+(box.Dx()-w)/2, box.Min.Y
	return image.Rect(x, y, x+w, y+h)
}

func face(f font.Face, s string, width, limit int) []string {
	return canvas.Clamp(f, s, width, limit)
}

func card(r release, info *series, art image.Image) ([]byte, error) {
	label, title, chap, body := canvas.Face(canvas.Mono, 20), canvas.Face(canvas.SemiBold, 54), canvas.Face(canvas.SemiBold, 44), canvas.Face(canvas.Regular, 28)
	left := edge
	if art != nil {
		left += artW + gutter
	}
	width := cardW - left - edge

	names := face(title, canvas.Drawable(canvas.SemiBold, plainTitle(r, info)), width, 2)
	groups := face(body, canvas.Drawable(canvas.Regular, groupNames(r.Groups)), width, 2)
	meta := ""
	if info != nil {
		meta = canvas.Drawable(canvas.Regular, details(info))
	}

	textH := 20 + 22 + len(names)*62 + 58 + len(groups)*38
	if meta != "" {
		textH += 46
	}
	inner := max(artH, textH)
	img := image.NewRGBA(image.Rect(0, 0, cardW, inner+2*edge))
	draw.Draw(img, img.Bounds(), ground, image.Point{}, draw.Src)

	if art != nil {
		cover := image.NewRGBA(image.Rect(0, 0, artW, artH))
		xdraw.CatmullRom.Scale(cover, cover.Bounds(), art, crop(art), xdraw.Src, nil)
		draw.DrawMask(img, cover.Bounds().Add(image.Pt(edge, edge+(inner-artH)/2)), cover, image.Point{}, canvas.Round{W: artW, H: artH, R: 10}, image.Point{}, draw.Over)
	}
	y := edge + (inner-textH)/2 + 20
	canvas.Write(img, accent, label, left, y, 0, heading(r))
	y += 22
	for _, line := range names {
		y += 62
		canvas.Write(img, paper, title, left, y-10, 0, line)
	}
	y += 58
	canvas.Write(img, accent, chap, left, y-8, 0, canvas.Clamp(chap, canvas.Drawable(canvas.SemiBold, chapter(r)), width, 1)[0])
	for _, line := range groups {
		y += 38
		canvas.Write(img, paper, body, left, y-2, 0, line)
	}
	if meta != "" {
		canvas.Write(img, muted, body, left, y+44, 0, canvas.Clamp(body, meta, width, 1)[0])
	}

	var out bytes.Buffer
	err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 92})
	return out.Bytes(), err
}

func shrink(r io.Reader) ([]byte, error) {
	art, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}
	size := art.Bounds().Size()
	if size.X < 1 || size.Y < 1 {
		return nil, errors.New("empty cover")
	}
	small := image.NewRGBA(image.Rect(0, 0, 2*artW, min(2*artW*size.Y/size.X, 4*artW)))
	xdraw.CatmullRom.Scale(small, small.Bounds(), art, art.Bounds(), xdraw.Src, nil)
	var out bytes.Buffer
	err = jpeg.Encode(&out, small, &jpeg.Options{Quality: 88})
	return out.Bytes(), err
}

func heading(r release) string {
	day, err := time.Parse("2006-01-02", r.Date)
	if err != nil {
		return "NEW CHAPTER"
	}
	return "NEW CHAPTER · " + strings.ToUpper(day.Format("2 Jan 2006"))
}

func plainTitle(r release, info *series) string {
	if info != nil && info.Title != "" {
		return info.Title
	}
	return r.Title
}

func groupNames(groups []group) string {
	var names []string
	for _, g := range groups {
		names = append(names, g.Name)
	}
	return strings.Join(names, ", ")
}
