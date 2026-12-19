package catalogue

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func (t title) choice() (id, name string, nsfw bool) {
	return t.Key, t.Title, t.NSFW
}

func (l *Link) titles(userID string, nsfw bool) ([]title, error) {
	got, err := l.Hub.ask(userID, request{Kind: "titles", NSFW: nsfw, Category: everything}, quickly)
	return got.Titles, err
}

func (l *Link) suggestTitles(s *discordgo.Session, i *discordgo.InteractionCreate) {
	user, _ := caller(i)
	list, err := l.titles(user, true)
	suggest(s, i, choices(list, typed(i), err, "Nothing in your library matches"))
}

func (l *Link) about(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	owner, name := caller(i)
	if !l.Hub.Online(owner) {
		whisper(s, i, offline)
		return
	}
	list, err := l.titles(owner, true)
	if err != nil {
		log.Print(err)
		whisper(s, i, "❌ Couldn't read your library. Try again, and restart NanoYomi if it keeps happening.")
		return
	}
	found, ok := match(list, word(i, "title"))
	if !ok {
		whisper(s, i, "That isn't in your library. Pick one from the suggestions.")
		return
	}
	flags := hidden(s, i, marked, found.NSFW)
	if !later(s, i, flags) {
		return
	}
	got, err := l.Hub.ask(owner, request{Kind: "series", Key: found.Key, NSFW: true, Category: everything}, patience)
	if err != nil || got.Series == nil {
		finish(s, i, says("That series isn't in your library any more."), nil, err)
		return
	}
	header, personal := name+"'s library", true
	var extra []discordgo.MessageComponent
	if i.ApplicationCommandData().Name == "recommend" {
		header, personal = name+" recommends", false
		if flags != 0 {
			extra = append(extra, discordgo.TextDisplay{Content: "-# Only you see this: NSFW series can only be recommended in NSFW channels."})
		}
	}
	body, files := detail(header, *got.Series, personal, extra...)
	finish(s, i, body, files, nil)
}

func detail(header string, got series, personal bool, extra ...discordgo.MessageComponent) ([]discordgo.MessageComponent, []*discordgo.File) {
	parts := []discordgo.MessageComponent{discordgo.TextDisplay{Content: "-# " + header}}
	var files []*discordgo.File
	attach := func(name string, data []byte) {
		files = []*discordgo.File{{Name: name, ContentType: "image/jpeg", Reader: bytes.NewReader(data)}}
		shown := picture(name)
		about := clip(got.Title, 200)
		shown.Items[0].Description = &about
		parts = append(parts, shown)
	}
	drawing, err := poster(got, personal)
	if err != nil {
		log.Print(err)
	}
	// A title the fonts can't draw is left to Discord, above the bare cover.
	if err == nil && drawable(semiBold, got.Title) == strings.Join(strings.Fields(got.Title), " ") {
		attach("series.jpg", drawing)
	} else {
		parts = append(parts, discordgo.TextDisplay{Content: words(got, personal)})
		if len(got.Cover) > 0 {
			attach("cover.jpg", got.Cover)
		}
	}
	story := shorten(got.Description, 2900)
	if story == "" {
		story = "No description."
	}
	parts = append(parts, discordgo.TextDisplay{Content: story})
	return boxed(append(parts, extra...)...), files
}

// What the poster shows, as text.
func words(got series, personal bool) string {
	var facts []string
	for _, fact := range []string{got.Source, got.Status, got.Author} {
		if fact != "" {
			facts = append(facts, fact)
		}
	}
	out := fmt.Sprintf("## %s\n-# %s", clip(got.Title, 200), clip(strings.Join(facts, " · "), 200))
	if len(got.Genres) > 0 {
		out += "\n-# " + clip(strings.Join(got.Genres[:min(len(got.Genres), 6)], " · "), 200)
	}
	out += fmt.Sprintf("\n**%d chapters**", got.Chapters)
	if got.Latest != "" {
		out += " · latest: " + clip(got.Latest, 100)
	}
	if personal && got.At != "" {
		out += "\nYou're at " + clip(got.At, 100)
		if got.Unread > 0 {
			out += fmt.Sprintf(" · %d new", got.Unread)
		}
	}
	return out
}

// Cuts at a line, or else a word, so a link isn't left in half.
func shorten(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	head := string(r[:limit])
	for _, gap := range []string{"\n", " "} {
		if at := strings.LastIndex(head, gap); at > len(head)/2 {
			return strings.TrimSpace(head[:at]) + "\n…"
		}
	}
	return head + "…"
}

type roll struct {
	owner    string
	nsfw     bool
	category int64
	last     string
}

func (r roll) id(action string) string {
	return fmt.Sprintf("rnd:%s:%t:%d:%s:%s", r.owner, r.nsfw, r.category, r.last, action)
}

func parseRoll(id string) (r roll, action string, ok bool) {
	parts := strings.Split(id, ":")
	if len(parts) != 6 {
		return
	}
	nsfw, err1 := strconv.ParseBool(parts[2])
	category, err2 := strconv.ParseInt(parts[3], 10, 64)
	return roll{parts[1], nsfw, category, parts[4]}, parts[5], err1 == nil && err2 == nil
}

func (l *Link) random(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	owner, _ := caller(i)
	if !l.Hub.Online(owner) {
		whisper(s, i, offline)
		return
	}
	picked, ok := l.narrow(s, i, owner)
	if !ok {
		return
	}
	r := roll{owner: owner, nsfw: flag(i, "nsfw") || picked.NSFW, category: picked.ID}
	if later(s, i, hidden(s, i, marked, r.nsfw)) {
		l.pick(s, i, r)
	}
}

func (l *Link) reroll(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	user, _ := caller(i)
	r, action, ok := parseRoll(i.MessageComponentData().CustomID)
	private := i.Message != nil && i.Message.Flags&discordgo.MessageFlagsEphemeral != 0
	switch {
	case !ok:
		return
	case user != r.owner:
		whisper(s, i, "That's someone else's pick. Run /random for your own.")
	case action == "stop":
		stop(s, i)
	case !private && hidden(s, i, marked, r.nsfw) != 0:
		whisper(s, i, "This channel isn't marked NSFW any more. Run /random again.")
	case !l.Hub.Online(r.owner):
		whisper(s, i, offline)
	case redraw(s, i):
		l.pick(s, i, r)
	}
}

func (l *Link) pick(s *discordgo.Session, i *discordgo.InteractionCreate, r roll) {
	got, err := l.Hub.ask(r.owner, request{Kind: "random", NSFW: r.nsfw, Category: r.category, Exclude: r.last}, patience)
	if err != nil || got.Series == nil {
		finish(s, i, says("Nothing with chapters left to read here."), nil, err)
		return
	}
	r.last = got.Series.Key
	_, name := caller(i)
	body, files := detail("A random pick for "+name, *got.Series, true, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Style: discordgo.SecondaryButton, Label: "🎲 Pick another", CustomID: r.id("again")},
		discordgo.Button{Style: discordgo.DangerButton, Label: "⏹ Stop", CustomID: r.id("stop")},
	}})
	finish(s, i, body, files, nil)
}
