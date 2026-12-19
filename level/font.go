package level

import (
	"bytes"
	"embed"
	"image"
	"image/png"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	"golang.org/x/image/font/opentype"
)

//go:embed assets
var assets embed.FS

var (
	bold      = load("bold")
	condensed = load("condensed")
	mono      = load("mono")
	script    = load("script")
	blank     = template()
)

func load(name string) *opentype.Font {
	data, err := assets.ReadFile("assets/" + name + ".ttf")
	if err != nil {
		panic(err)
	}
	f, err := opentype.Parse(data)
	if err != nil {
		panic(err)
	}
	return f
}

func template() image.Image {
	data, err := assets.ReadFile("assets/rank.png")
	if err != nil {
		panic(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return img
}

// named picks the first name the card's Latin fonts can draw.
func named(names ...string) string {
	for _, name := range names {
		if name != "" && canvas.Covers(bold, name) {
			return name
		}
	}
	return "Reader"
}
