package catalogue

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	"github.com/bwmarrin/discordgo"
	"golang.org/x/image/font"
)

func (l *Link) stats(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	owner, name := caller(i)
	if !l.Hub.Online(owner) {
		whisper(s, i, offline)
		return
	}
	nsfw := flag(i, "nsfw")
	if !later(s, i, hidden(s, i, marked, nsfw)) {
		return
	}
	got, err := l.Hub.ask(owner, request{Kind: "stats", NSFW: nsfw, Category: everything}, patience)
	if err != nil || got.Stats == nil {
		finish(s, i, says("Restart NanoYomi with the latest build to see stats."), nil, err)
		return
	}
	drawing, err := chart(*got.Stats)
	body := boxed(discordgo.TextDisplay{Content: "### " + name + "'s library in numbers"}, picture("stats.jpg"))
	finish(s, i, body, []*discordgo.File{{Name: "stats.jpg", ContentType: "image/jpeg", Reader: bytes.NewReader(drawing)}}, err)
}

const (
	chartW, tileH, rowH = 2*edge + columns*coverW + (columns-1)*gap, 150, 58
	tileW               = (chartW - 2*edge - 3*gap) / 4
	columnW             = (chartW - 2*edge - gap) / 2
)

func chart(got tally) ([]byte, error) {
	big, head, body, small := canvas.Face(semiBold, 56), canvas.Face(semiBold, 24), canvas.Face(regular, 21), canvas.Face(mono, 16)
	rows := max(len(got.Categories), len(got.Sources), 1)
	top := edge + tileH + 56
	img := image.NewRGBA(image.Rect(0, 0, chartW, top+24+rows*rowH+edge))
	draw.Draw(img, img.Bounds(), ground, image.Point{}, draw.Src)

	for n, tile := range []struct {
		label string
		value int
	}{{"series", got.Series}, {"chapters read", got.Read}, {"new chapters", got.Unread}, {"caught up", got.CaughtUp}} {
		x := edge + n*(tileW+gap)
		box := image.Rect(x, edge, x+tileW, edge+tileH)
		draw.DrawMask(img, box, surface, image.Point{}, rounded{image.Rect(0, 0, tileW, tileH), 8}, image.Point{}, draw.Over)
		canvas.Write(img, text, big, x+24, edge+84, 0, fmt.Sprint(tile.value))
		canvas.Write(img, muted, body, x+24, edge+122, 0, tile.label)
	}

	for n, column := range []struct {
		label string
		list  []count
	}{{"Categories", got.Categories}, {"Sources", got.Sources}} {
		x, most := edge+n*(columnW+gap), 1
		for _, c := range column.list {
			most = max(most, c.Count)
		}
		canvas.Write(img, text, head, x, top, 0, column.label)
		if len(column.list) == 0 {
			canvas.Write(img, muted, body, x, top+48, 0, "None yet")
		}
		for row, c := range column.list {
			y := top + 24 + row*rowH
			value := fmt.Sprint(c.Count)
			canvas.Write(img, text, body, x, y+28, 0, canvas.Clamp(body, c.Name, columnW-80, 1)[0])
			canvas.Write(img, muted, small, x+columnW-font.MeasureString(small, value).Ceil(), y+28, 0, value)
			draw.Draw(img, image.Rect(x, y+40, x+columnW, y+48), surface, image.Point{}, draw.Src)
			draw.Draw(img, image.Rect(x, y+40, x+columnW*c.Count/most, y+48), accent, image.Point{}, draw.Src)
		}
	}
	var out bytes.Buffer
	err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 90})
	return out.Bytes(), err
}
