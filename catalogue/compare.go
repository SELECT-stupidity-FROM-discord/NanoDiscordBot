package catalogue

import (
	"bytes"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/bwmarrin/discordgo"
)

const offerFor = 15 * time.Minute

func (l *Link) offer(s *discordgo.Session, i *discordgo.InteractionCreate) {
	owner, _ := caller(i)
	other := option(i, "user").UserValue(nil).ID
	resolved := i.ApplicationCommandData().Resolved
	switch {
	case other == owner:
		whisper(s, i, "Pick someone other than yourself.")
		return
	case resolved != nil && resolved.Users[other] != nil && resolved.Users[other].Bot:
		whisper(s, i, "Bots don't read manga.")
		return
	case !l.Hub.Online(owner):
		whisper(s, i, offline)
		return
	}
	button := func(action, label string, style discordgo.ButtonStyle) discordgo.Button {
		return discordgo.Button{Style: style, Label: label, CustomID: "cmp:" + owner + ":" + other + ":" + action}
	}
	respond(s, i, discordgo.InteractionResponseChannelMessageWithSource, &discordgo.InteractionResponseData{
		Flags:           discordgo.MessageFlagsIsComponentsV2,
		AllowedMentions: &discordgo.MessageAllowedMentions{Users: []string{other}},
		Components: boxed(
			discordgo.TextDisplay{Content: fmt.Sprintf("<@%s> wants to see which series you both have, <@%s>.\n-# Only titles you share are shown, never NSFW ones.", owner, other)},
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				button("yes", "Compare", discordgo.PrimaryButton),
				button("no", "No thanks", discordgo.SecondaryButton),
			}},
		),
	})
}

func (l *Link) answer(s *discordgo.Session, i *discordgo.InteractionCreate) {
	parts := strings.Split(i.MessageComponentData().CustomID, ":")
	if len(parts) != 4 || i.Message == nil {
		return
	}
	user, _ := caller(i)
	owner, other, action := parts[1], parts[2], parts[3]
	settle := func(message string) {
		respond(s, i, discordgo.InteractionResponseUpdateMessage, &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsIsComponentsV2, Components: says(message), AllowedMentions: &discordgo.MessageAllowedMentions{},
		})
	}
	sent, err := discordgo.SnowflakeTimestamp(i.Message.ID)
	switch {
	case user != owner && user != other:
		whisper(s, i, "This comparison is between two other people.")
	case err != nil || time.Since(sent) > offerFor:
		settle("This request expired. Run /compare again.")
	case action == "no":
		settle("Comparison declined.")
	case user != other:
		whisper(s, i, "Waiting for <@"+other+"> to accept.")
	case !l.Hub.Online(other):
		whisper(s, i, offline)
	case !l.Hub.Online(owner):
		whisper(s, i, "<@"+owner+">'s NanoYomi isn't connected right now.")
	case redraw(s, i):
		body, files, err := l.common(owner, other)
		finish(s, i, body, files, err)
	}
}

// Sources name a series differently in punctuation and case.
func plain(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}

func shared(mine, theirs []title) []title {
	have := map[string]bool{}
	for _, t := range theirs {
		have[plain(t.Title)] = true
	}
	var both []title
	for _, t := range mine {
		if name := plain(t.Title); name != "" && have[name] {
			both = append(both, t)
			have[name] = false
		}
	}
	return both
}

func (l *Link) common(owner, other string) ([]discordgo.MessageComponent, []*discordgo.File, error) {
	mine, err := l.titles(owner, false)
	if err != nil {
		return nil, nil, err
	}
	theirs, err := l.titles(other, false)
	if err != nil {
		return nil, nil, err
	}
	both := shared(mine, theirs)
	heading := discordgo.TextDisplay{Content: fmt.Sprintf("### <@%s> and <@%s>\n-# %d series in common", owner, other, len(both))}
	if len(both) == 0 {
		return boxed(heading), nil, nil
	}
	var keys []string
	for _, t := range both {
		keys = append(keys, t.Key)
	}
	got, err := l.Hub.ask(owner, request{Keys: keys, PerPage: perPage, Category: everything}, patience)
	if err != nil {
		return nil, nil, err
	}
	got.Items = got.Items[:min(len(got.Items), perPage)]
	shown := map[string]bool{}
	for n, it := range got.Items {
		// The covers come from one side's library, so their reading progress is left off.
		got.Items[n] = item{Title: it.Title, Cover: it.Cover}
		shown[it.Title] = true
	}
	drawing, err := render(got.Items)
	if err != nil {
		return nil, nil, err
	}
	parts := []discordgo.MessageComponent{heading, picture("catalogue.jpg")}
	var rest []string
	for _, t := range both {
		if !shown[t.Title] {
			rest = append(rest, t.Title)
		}
	}
	if len(rest) > 0 {
		parts = append(parts, discordgo.TextDisplay{Content: "Also: " + clip(strings.Join(rest, ", "), 1000)})
	}
	return boxed(parts...), []*discordgo.File{{Name: "catalogue.jpg", ContentType: "image/jpeg", Reader: bytes.NewReader(drawing)}}, nil
}
