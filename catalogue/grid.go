package catalogue

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const prefix = "cat:"

// The commands that page through covers. The catalogue's list has no name.
var lists = map[string]struct{ title, empty string }{
	"":        {"%s's library", "Nothing to show here yet."},
	"reading": {"What %s is reading", "Nothing in progress right now."},
	"updates": {"New chapters for %s", "No new chapters."},
	"history": {"%s's reading history", "No reading history yet."},
}

type shelf struct {
	owner    string
	nsfw     bool
	category int64
	session  string
	list     string
}

func (l *Link) open(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	owner, _ := caller(i)
	view := shelf{owner: owner, nsfw: flag(i, "nsfw"), category: everything, session: i.ID}
	if name := i.ApplicationCommandData().Name; name != "catalogue" {
		view.list = name
	}
	if !l.Hub.Online(owner) {
		whisper(s, i, offline)
		return
	}
	// Looked up before replying, since an NSFW category decides who may see the reply.
	picked, ok := l.narrow(s, i, owner)
	if !ok {
		return
	}
	view.category, view.nsfw = picked.ID, view.nsfw || picked.NSFW
	flags := hidden(s, i, marked, view.nsfw)
	if view.list == "history" && !flag(i, "share") {
		flags = discordgo.MessageFlagsEphemeral
	}
	if later(s, i, flags) {
		l.show(s, i, view, 0)
	}
}

func (l *Link) turn(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	user, _ := caller(i)
	view, action, page, ok := parseID(i.MessageComponentData().CustomID)
	private := i.Message != nil && i.Message.Flags&discordgo.MessageFlagsEphemeral != 0
	// A choice from the dropdown opens a series; every button shows a page.
	var key string
	if values := i.MessageComponentData().Values; action == "pick" && len(values) == 1 {
		key = values[0]
	}
	ready := l.has(view.session, page)
	if key != "" {
		_, ready = l.cache.opened(view.session, key)
	}
	switch {
	case !ok:
		return
	case user != view.owner:
		whisper(s, i, "That's someone else's library. Run the command yourself to browse yours.")
		return
	case action == "stop":
		l.cache.forget(view.session)
		stop(s, i)
		return
	case !private && hidden(s, i, marked, view.nsfw) != 0:
		whisper(s, i, "This channel isn't marked NSFW any more. Run the command again.")
		return
	case !ready && !l.Hub.Online(view.owner):
		whisper(s, i, offline)
		return
	}
	switch {
	case !redraw(s, i):
	case key != "":
		l.reveal(s, i, view, page, key)
	default:
		l.show(s, i, view, page)
	}
}

func (l *Link) show(s *discordgo.Session, i *discordgo.InteractionCreate, view shelf, page int) {
	body, files, err := l.fill(i, view, page)
	ready := time.Now()
	finish(s, i, body, files, err)
	log.Printf("page: sent to Discord in %s", time.Since(ready).Round(time.Millisecond))
}

func (l *Link) has(session string, page int) bool {
	_, ok := l.cache.get(session, page)
	return ok
}

func (l *Link) fill(i *discordgo.InteractionCreate, view shelf, page int) ([]discordgo.MessageComponent, []*discordgo.File, error) {
	d, ok := l.cache.get(view.session, page)
	if !ok {
		asked := time.Now()
		got, err := l.Hub.ask(view.owner, request{List: view.list, NSFW: view.nsfw, Page: page, PerPage: perPage, Category: view.category}, patience)
		if err != nil {
			return nil, nil, err
		}
		if got.Total == 0 {
			return says(lists[view.list].empty), nil, nil
		}
		got.Items = got.Items[:min(len(got.Items), perPage)]
		answered := time.Now()
		drawing, err := render(got.Items)
		if err != nil {
			return nil, nil, err
		}
		log.Printf("page: NanoYomi %s, drawing %s, %d KB", answered.Sub(asked).Round(time.Millisecond), time.Since(answered).Round(time.Millisecond), len(drawing)/1024)
		for n := range got.Items {
			got.Items[n].Cover = nil
		}
		d = drawn{drawing, got}
		l.cache.put(view.session, d)
	}
	files := []*discordgo.File{{Name: "catalogue.jpg", ContentType: "image/jpeg", Reader: bytes.NewReader(d.picture)}}
	_, name := caller(i)
	return card(name, view, d.got), files, nil
}

func card(name string, view shelf, got reply) []discordgo.MessageComponent {
	heading := fmt.Sprintf(lists[view.list].title, name)
	if got.Category != "" {
		heading += " · " + got.Category
	}
	parts := []discordgo.MessageComponent{
		discordgo.TextDisplay{Content: fmt.Sprintf("### %s\n-# %d series · page %d of %d", heading, got.Total, got.Page+1, got.Pages)},
		picture("catalogue.jpg"),
	}
	if row, ok := chooser(view, got); ok {
		parts = append(parts, row)
	}
	return boxed(append(parts, buttons(view, got.Page, got.Pages))...)
}

func buttons(view shelf, page, pages int) discordgo.ActionsRow {
	button := func(action, label string, to int, off bool) discordgo.Button {
		return discordgo.Button{Style: discordgo.SecondaryButton, Label: label, CustomID: makeID(view, action, to), Disabled: off}
	}
	start, end := page <= 0, page >= pages-1
	halt := button("stop", "⏹ Stop", page, false)
	halt.Style = discordgo.DangerButton
	return discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		button("first", "⏮ First", 0, start),
		button("previous", "◀ Previous", page-1, start),
		halt,
		button("next", "Next ▶", page+1, end),
		button("last", "Last ⏭", pages-1, end),
	}}
}

// Button ids must differ even when two buttons lead to the same page.
func makeID(view shelf, action string, page int) string {
	return fmt.Sprintf("%s%s:%t:%d:%s:%s:%d:%s", prefix, view.owner, view.nsfw, view.category, view.session, action, page, view.list)
}

func parseID(id string) (view shelf, action string, page int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(id, prefix), ":")
	if len(parts) != 7 {
		return
	}
	nsfw, err1 := strconv.ParseBool(parts[1])
	category, err2 := strconv.ParseInt(parts[2], 10, 64)
	page, err3 := strconv.Atoi(parts[5])
	_, known := lists[parts[6]]
	return shelf{parts[0], nsfw, category, parts[3], parts[6]}, parts[4], page, known && err1 == nil && err2 == nil && err3 == nil
}
