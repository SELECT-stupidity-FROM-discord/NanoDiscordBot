package catalogue

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"strings"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

const posterW, posterCover = 1200, 400

// Leaves out what the embedded fonts can't draw, such as Korean.
func drawable(f *opentype.Font, s string) string {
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

// The cover whole, with the details beside it.
func poster(got series, personal bool) ([]byte, error) {
	title, body, tag := canvas.Face(semiBold, 58), canvas.Face(regular, 34), canvas.Face(regular, 28)

	art := decodeCover(got.Cover)
	left, coverH := edge, 0
	if art != nil {
		size := art.Bounds().Size()
		coverH = min(posterCover*size.Y/size.X, 2*posterCover)
		left += posterCover + 40
	}
	width := posterW - left - edge

	names := clamp(title, drawable(semiBold, got.Title), width, 3)
	var facts []string
	for _, fact := range []string{got.Source, got.Status, got.Author} {
		if fact = drawable(regular, fact); fact != "" {
			facts = append(facts, fact)
		}
	}
	about := clamp(body, strings.Join(facts, " · "), width, 2)

	var tags []image.Rectangle
	var words []string
	x, rows := 0, 0
	for _, genre := range got.Genres[:min(len(got.Genres), 8)] {
		word := clamp(tag, drawable(regular, genre), width-36, 1)[0]
		if word == "" {
			continue
		}
		w := font.MeasureString(tag, word).Ceil() + 36
		if x+w > width {
			x, rows = 0, rows+1
		}
		if rows == 3 {
			break
		}
		tags, words = append(tags, image.Rect(x, rows*60, x+w, rows*60+48)), append(words, word)
		x += w + 12
	}

	progress := []string{fmt.Sprintf("%d chapters", got.Chapters)}
	if latest := drawable(regular, got.Latest); latest != "" {
		progress[0] += " · latest: " + latest
	}
	if at := drawable(regular, got.At); personal && at != "" {
		line := "You're at " + at
		if got.Unread > 0 {
			line += fmt.Sprintf(" · %d new", got.Unread)
		}
		progress = append(progress, line)
	}

	tagsAt := len(names)*70 + len(about)*44 + 42
	textH := tagsAt + 36 + len(progress)*48
	if len(tags) > 0 {
		textH += tags[len(tags)-1].Max.Y
	}
	inner := max(coverH, textH)
	img := image.NewRGBA(image.Rect(0, 0, posterW, inner+2*edge))
	draw.Draw(img, img.Bounds(), ground, image.Point{}, draw.Src)

	if art != nil {
		cover := image.NewRGBA(image.Rect(0, 0, posterCover, coverH))
		xdraw.CatmullRom.Scale(cover, cover.Bounds(), art, art.Bounds(), xdraw.Src, nil)
		draw.DrawMask(img, cover.Bounds().Add(image.Pt(edge, edge)), cover, image.Point{}, rounded{cover.Bounds(), 10}, image.Point{}, draw.Over)
	}
	for n, line := range names {
		canvas.Write(img, text, title, left, edge+56+n*70, 0, line)
	}
	for n, line := range about {
		canvas.Write(img, muted, body, left, edge+len(names)*70+44+n*44, 0, line)
	}
	for n, box := range tags {
		at := box.Add(image.Pt(left, edge+tagsAt))
		draw.DrawMask(img, at, surface, image.Point{}, rounded{image.Rectangle{Max: box.Size()}, 24}, image.Point{}, draw.Over)
		canvas.Write(img, text, tag, at.Min.X+18, at.Min.Y+33, 0, words[n])
	}
	// Progress sits at the foot, level with the bottom of the cover.
	for n, line := range progress {
		ink := text
		if n > 0 {
			ink = accent
		}
		y := edge + inner - 10 - (len(progress)-1-n)*48
		canvas.Write(img, ink, body, left, y, 0, clamp(body, line, width, 1)[0])
	}

	var out bytes.Buffer
	err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 92})
	return out.Bytes(), err
}
