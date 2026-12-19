package catalogue

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strings"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

var (
	//go:embed fonts/IBMPlexSans-SemiBold.ttf
	semiBoldFile []byte
	//go:embed fonts/IBMPlexSans-Regular.ttf
	regularFile []byte
	//go:embed fonts/IBMPlexMono-Medium.ttf
	monoFile []byte

	semiBold, regular, mono = parse(semiBoldFile), parse(regularFile), parse(monoFile)

	ground  = ink(0x0d0c0b, 0xff)
	surface = ink(0x1a1816, 0xff)
	text    = ink(0xede6d8, 0xff)
	muted   = ink(0xa39c90, 0xff)
	accent  = ink(0xff4a2b, 0xff)
	shade   = ink(0x0d0c0b, 0x99)
)

const (
	columns, perPage = 5, 10
	coverW, coverH   = 240, 360
	edge, gap        = 32, 28
	// Discord caps a picture's height, so it has to be this wide to fill the card.
	spread = 64
)

func parse(file []byte) *opentype.Font {
	f, err := opentype.Parse(file)
	if err != nil {
		panic(err)
	}
	return f
}

func ink(rgb uint32, alpha uint8) *image.Uniform {
	return image.NewUniform(color.NRGBA{uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb), alpha})
}

func render(items []item) ([]byte, error) {
	title, sub, label := canvas.Face(semiBold, 21), canvas.Face(regular, 17), canvas.Face(mono, 14)
	names := make([][]string, len(items))
	var tops []int
	bottom := edge
	for first := 0; first < len(items); first += columns {
		lines := 1
		for i := first; i < min(first+columns, len(items)); i++ {
			names[i] = clamp(title, items[i].Title, coverW, 2)
			lines = max(lines, len(names[i]))
		}
		tops = append(tops, bottom)
		bottom += coverH + 30 + 27*lines + gap
	}
	img := image.NewRGBA(image.Rect(0, 0, 2*edge+columns*coverW+(columns-1)*spread, bottom-gap+edge))
	draw.Draw(img, img.Bounds(), ground, image.Point{}, draw.Src)
	for i, it := range items {
		at := image.Pt(edge+i%columns*(coverW+spread), tops[i/columns])
		drawCover(img, image.Rectangle{at, at.Add(image.Pt(coverW, coverH))}, it, title, label)
		y := at.Y + coverH + 30
		for _, line := range names[i] {
			canvas.Write(img, text, title, at.X, y, 0, line)
			y += 27
		}
		note := it.Source
		if it.CaughtUp {
			note = "Caught up · " + it.Source
		} else if it.Unread > 0 {
			note = fmt.Sprintf("%d new · %s", it.Unread, it.Source)
		}
		if it.Note != "" {
			note = it.Note
		}
		canvas.Write(img, muted, sub, at.X, y, 0, clamp(sub, note, coverW, 1)[0])
	}
	var out bytes.Buffer
	err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 90})
	return out.Bytes(), err
}

func clamp(f font.Face, s string, width, limit int) []string {
	if r := []rune(s); len(r) > 120 {
		s = string(r[:120])
	}
	lines := canvas.Wrap(f, strings.Join(strings.Fields(s), " "), width)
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

func drawCover(img *image.RGBA, spot image.Rectangle, it item, title, label font.Face) {
	card := image.NewRGBA(image.Rect(0, 0, coverW, coverH))
	draw.Draw(card, card.Bounds(), surface, image.Point{}, draw.Src)
	if art := decodeCover(it.Cover); art != nil {
		xdraw.CatmullRom.Scale(card, card.Bounds(), art, art.Bounds(), xdraw.Src, nil)
	} else {
		lines := clamp(title, it.Title, coverW-32, 4)
		for i, line := range lines {
			canvas.Write(card, text, title, 16, coverH-22-27*(len(lines)-1-i), 0, line)
		}
	}
	if it.CaughtUp {
		draw.Draw(card, card.Bounds(), shade, image.Point{}, draw.Over)
	}

	read := it.Read
	if it.CaughtUp && read == nil {
		full := 1.0
		read = &full
	}
	if read != nil {
		word, back, front := "READING", accent, ground
		if it.CaughtUp {
			word, back, front = "CAUGHT UP", ground, text
		}
		pill(card, 11, 11, word, label, back, front)
		draw.Draw(card, image.Rect(0, coverH-5, coverW, coverH), shade, image.Point{}, draw.Over)
		filled := int(float64(coverW) * max(0, min(1, *read)))
		draw.Draw(card, image.Rect(0, coverH-5, filled, coverH), accent, image.Point{}, draw.Src)
	}
	if it.Unread > 0 {
		count := fmt.Sprint(it.Unread)
		pill(card, coverW-11-pillWidth(label, count), 11, count, label, ground, text)
	}
	draw.DrawMask(img, spot, card, image.Point{}, rounded{card.Bounds(), 6}, image.Point{}, draw.Over)
}

func decodeCover(data []byte) image.Image {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width > 1000 || config.Height > 1500 {
		return nil
	}
	art, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return art
}

func pillWidth(f font.Face, s string) int {
	return max(32, font.MeasureString(f, s).Ceil()+22)
}

func pill(dst draw.Image, x, y int, s string, f font.Face, back, front *image.Uniform) {
	w := pillWidth(f, s)
	draw.DrawMask(dst, image.Rect(x, y, x+w, y+32), back, image.Point{}, rounded{image.Rect(0, 0, w, 32), 16}, image.Point{}, draw.Over)
	canvas.Write(dst, front, f, x+(w-font.MeasureString(f, s).Ceil())/2, y+21, 0, s)
}

type rounded struct {
	box    image.Rectangle
	radius int
}

func (rounded) ColorModel() color.Model { return color.AlphaModel }

func (r rounded) Bounds() image.Rectangle { return r.box }

func (r rounded) At(x, y int) color.Color {
	dx := max(r.radius-x, x-(r.box.Max.X-1-r.radius), 0)
	dy := max(r.radius-y, y-(r.box.Max.Y-1-r.radius), 0)
	if dx*dx+dy*dy > r.radius*r.radius {
		return color.Alpha{}
	}
	return color.Alpha{255}
}
