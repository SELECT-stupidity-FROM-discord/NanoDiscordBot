package catalogue

import (
	"bytes"
	"fmt"
	"io"

	"github.com/bwmarrin/discordgo"
)

// The dropdown of the series on a page.
func chooser(view shelf, got reply) (discordgo.ActionsRow, bool) {
	var options []discordgo.SelectMenuOption
	seen := map[string]bool{}
	for _, it := range got.Items {
		if it.Key == "" || seen[it.Key] || len(options) == 25 {
			continue
		}
		seen[it.Key] = true
		about := it.Note
		if about == "" {
			about = it.Source
		}
		options = append(options, discordgo.SelectMenuOption{Label: clip(it.Title, 100), Value: it.Key, Description: clip(about, 100)})
	}
	menu := discordgo.SelectMenu{CustomID: makeID(view, "pick", got.Page), Placeholder: "Open a series…", Options: options}
	return discordgo.ActionsRow{Components: []discordgo.MessageComponent{menu}}, len(options) > 0
}

// Puts a series in the page's place, with a way back.
func (l *Link) reveal(s *discordgo.Session, i *discordgo.InteractionCreate, view shelf, page int, key string) {
	shown, ok := l.cache.opened(view.session, key)
	if !ok {
		got, err := l.Hub.ask(view.owner, request{Kind: "series", Key: key, NSFW: view.nsfw, Category: everything}, patience)
		if err != nil {
			finish(s, i, nil, nil, err)
			return
		}
		back := discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Style: discordgo.SecondaryButton, Label: "↩ Back", CustomID: makeID(view, "back", page)},
		}}
		if got.Series == nil {
			finish(s, i, boxed(discordgo.TextDisplay{Content: "That series isn't there any more."}, back), nil, nil)
			return
		}
		_, name := caller(i)
		body, files := detail(fmt.Sprintf(lists[view.list].title, name), *got.Series, true, back)
		shown = opened{body: body}
		if len(files) > 0 {
			shown.name = files[0].Name
			if shown.data, err = io.ReadAll(files[0].Reader); err != nil {
				finish(s, i, nil, nil, err)
				return
			}
		}
		l.cache.open(view.session, key, shown)
	}
	var files []*discordgo.File
	if shown.name != "" {
		files = []*discordgo.File{{Name: shown.name, ContentType: "image/jpeg", Reader: bytes.NewReader(shown.data)}}
	}
	finish(s, i, shown.body, files, nil)
}
