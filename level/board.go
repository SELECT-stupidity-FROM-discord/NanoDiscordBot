package level

import (
	"fmt"
	"image"
	"image/draw"
	"strconv"

	"github.com/dustin/go-humanize"
)

type row struct {
	rank, total int
	name        string
	avatar      image.Image
	you         bool
}

// board is the /leaderboard card, shorter when fewer than ten have XP.
func board(rows []row) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 1200, 278+104*max(2, len(rows))))
	draw.Draw(img, img.Bounds(), paper, image.Point{}, draw.Src)
	write(img, bold, 82, ink, 52, 89, left, "Leaderboard")
	write(img, script, 50, blue, 1144, 96, right, "All time")
	rule := func(ink image.Image, y, height int) {
		draw.Draw(img, image.Rect(56, y, 1144, y+height), ink, image.Point{}, draw.Src)
	}
	soft := rgb(0x796d5b)
	rule(ink, 151, 4)
	write(img, mono, 26, soft, 101, 191, center, "RANK")
	write(img, mono, 26, soft, 185, 191, left, "READER")
	write(img, mono, 26, soft, 813, 191, center, "LEVEL")
	write(img, mono, 26, soft, 1144, 191, right, "TOTAL XP")
	rule(ink, 222, 2)

	for i, r := range rows {
		y := 276 + i*104
		if r.you {
			draw.Draw(img, image.Rect(44, y-51, 1156, y+51), rgb(0xfbdabb), image.Point{}, draw.Src)
			draw.Draw(img, image.Rect(44, y-51, 50, y+51), red, image.Point{}, draw.Src)
		}
		rule(rgb(0xd8c9af), y+51, 2)

		colour := ink
		if r.rank <= 3 {
			colour = rgb(0xbe3719)
		}
		write(img, condensed, 47, colour, 101, float64(y), center, fmt.Sprintf("%02d", r.rank))
		circle(img, r.avatar, image.Pt(221, y), 72, rgb(0xe8d8be), 36, r.name)

		room := 438.0
		if r.you {
			room -= 83
		}
		name, size := fit(bold, 40, 32, room, r.name)
		write(img, bold, size, ink, 283, float64(y), left, name)
		if r.you {
			write(img, mono, 24, rgb(0xa32d12), 283+width(bold, size, name)+18, float64(y+1), left, "YOU")
		}

		level, _, _ := progress(r.total)
		write(img, condensed, fitted(condensed, 46, 124, strconv.Itoa(level)), ink, 813, float64(y), center, strconv.Itoa(level))
		total := humanize.Comma(int64(r.total))
		if r.total >= 100_000_000 {
			total = short(r.total)
		}
		write(img, mono, fitted(mono, 35, 221, total), ink, 1144, float64(y), right, total)
	}
	return img
}
