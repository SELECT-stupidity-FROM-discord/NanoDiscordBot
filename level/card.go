package level

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"strings"
	"unicode"

	"github.com/dustin/go-humanize"
)

type stats struct {
	level, rank, xp, needed, total, messages int
}

// card is the /rank card.
func card(avatar image.Image, name, username string, s stats) *image.RGBA {
	img := image.NewRGBA(blank.Bounds())
	draw.Draw(img, img.Bounds(), blank, image.Point{}, draw.Src)
	portrait(img, avatar, name, username)

	level := fmt.Sprintf("%02d", s.level)
	size := fitted(condensed, 128, 121, level)
	write(img, condensed, size, paper, 77, 446+math.Max(0, size-90)*.13, center, level)

	rank := "—"
	if s.rank > 0 {
		rank = "#" + humanize.Comma(int64(s.rank))
	}
	size = fitted(condensed, 84, 237, rank)
	reader(img, name, 631-math.Max(90, math.Ceil(width(condensed, size, rank)))-32)
	write(img, condensed, size, ink, 1256, 181, right, rank)

	xp := humanize.Comma(int64(s.xp)) + " / " + humanize.Comma(int64(s.needed)) + " XP"
	if fitted(mono, 31, 486, xp) < 25 {
		xp = short(s.xp) + " / " + short(s.needed) + " XP"
	}
	write(img, mono, fitted(mono, 31, 486, xp), ink, 625, 308, left, xp)
	fraction := math.Min(1, float64(s.xp)/float64(s.needed))
	write(img, bold, 37, rgb(0xb42d11), 1256, 308, right, fmt.Sprintf("%d%%", s.xp*100/s.needed))
	if w := int(math.Round(631 * fraction)); w > 0 {
		fill(img, red, image.Rect(625, 351, 625+w, 383), math.Min(5, float64(w)/2))
	}
	messages := short(s.messages) + " messages"
	if s.messages == 1 {
		messages = "1 message"
	}
	total := short(s.total) + " total XP"
	write(img, mono, fitted(mono, 26, 300, total), ink, 625, 443, left, total)
	write(img, mono, fitted(mono, 26, 300, messages), ink, 1256, 443, right, messages)
	return img
}

// reader writes the name on one line, or on two once one would be too small.
func reader(img draw.Image, name string, room float64) {
	const x, y = 622, 181
	if size := fitted(bold, 87, room, name); size >= 49 {
		write(img, bold, size, ink, x, y, left, name)
		return
	}
	first, second, size := split(name, room)
	write(img, bold, size, ink, x, y-size*.56, left, first)
	write(img, bold, size, ink, x, y+size*.56, left, second)
}

func split(name string, room float64) (first, second string, size float64) {
	runes, best := []rune(name), math.Inf(-1)
	for i := 1; i < len(runes); i++ {
		a, b := strings.TrimSpace(string(runes[:i])), strings.TrimSpace(string(runes[i:]))
		if a == "" || b == "" {
			continue
		}
		sz := math.Min(fitted(bold, 46, room, a), fitted(bold, 46, room, b))
		score := sz - math.Abs(float64(len(runes)-2*i))*.05
		if strings.ContainsRune(" ._-", runes[i-1]) || runes[i] == ' ' || unicode.IsLower(runes[i-1]) && unicode.IsUpper(runes[i]) {
			score += 8
		}
		if sz >= 34 && score > best {
			first, second, size, best = a, b, sz, score
		}
	}
	if size > 0 {
		return first, second, size
	}
	n := 1
	for n < len(runes) && width(bold, 35, string(runes[:n+1])) <= room {
		n++
	}
	second, _ = fit(bold, 35, 35, room, strings.TrimSpace(string(runes[n:])))
	return string(runes[:n]), second, 35
}

// short writes 100000 and up as 100K, 1.2M and so on, rounding down.
func short(n int) string {
	if n < 100_000 {
		return humanize.Comma(int64(n))
	}
	unit, suffix := 1_000, "K"
	if n >= 1_000_000_000 {
		unit, suffix = 1_000_000_000, "B"
	} else if n >= 1_000_000 {
		unit, suffix = 1_000_000, "M"
	}
	if tenth := n / (unit / 10) % 10; tenth > 0 {
		return fmt.Sprintf("%d.%d%s", n/unit, tenth, suffix)
	}
	return fmt.Sprintf("%d%s", n/unit, suffix)
}
