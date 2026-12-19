package catalogue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const prefix = "cat:"

var Command = &discordgo.ApplicationCommand{
	Name:        "catalogue",
	Description: "Browse your NanoYomi library",
	IntegrationTypes: &[]discordgo.ApplicationIntegrationType{
		discordgo.ApplicationIntegrationGuildInstall, discordgo.ApplicationIntegrationUserInstall,
	},
	Contexts: &[]discordgo.InteractionContextType{
		discordgo.InteractionContextGuild, discordgo.InteractionContextBotDM, discordgo.InteractionContextPrivateChannel,
	},
	Options: []*discordgo.ApplicationCommandOption{{
		Type:         discordgo.ApplicationCommandOptionString,
		Name:         "category",
		Description:  "Only one of your categories",
		Autocomplete: true,
		MaxLength:    100,
	}, {
		Type:        discordgo.ApplicationCommandOptionBoolean,
		Name:        "nsfw",
		Description: "Include NSFW series. Only you see them outside NSFW channels",
	}},
}

type shelf struct {
	owner    string
	nsfw     bool
	category int64
	session  string
}

// discordgo drops the channel sent with an interaction, the only view of its NSFW tag where the bot isn't a member.
func (l *Link) OnEvent(s *discordgo.Session, e *discordgo.Event) {
	if i, ok := e.Struct.(*discordgo.InteractionCreate); ok {
		l.handle(s, i, tagged(e.RawData))
	}
}

func tagged(raw []byte) bool {
	var sent struct {
		Channel struct {
			NSFW bool `json:"nsfw"`
		} `json:"channel"`
	}
	return json.Unmarshal(raw, &sent) == nil && sent.Channel.NSFW
}

// Outside a server Discord sends a user instead of a member.
func caller(i *discordgo.InteractionCreate) (id, name string) {
	if i.Member != nil {
		return i.Member.User.ID, i.Member.DisplayName()
	}
	return i.User.ID, i.User.DisplayName()
}

func (l *Link) handle(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	switch {
	case i.Type == discordgo.InteractionApplicationCommand && i.ApplicationCommandData().Name == Command.Name:
		l.open(s, i, marked)
	case i.Type == discordgo.InteractionApplicationCommandAutocomplete && i.ApplicationCommandData().Name == Command.Name:
		l.suggest(s, i)
	case i.Type == discordgo.InteractionMessageComponent && strings.HasPrefix(i.MessageComponentData().CustomID, prefix):
		l.turn(s, i, marked)
	}
}

func (l *Link) open(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	owner, _ := caller(i)
	view := shelf{owner: owner, category: everything, session: i.ID}
	var pick string
	for _, o := range i.ApplicationCommandData().Options {
		switch o.Name {
		case "category":
			pick = strings.TrimSpace(o.StringValue())
		case "nsfw":
			view.nsfw = o.BoolValue()
		}
	}
	if !l.Hub.Online(view.owner) {
		whisper(s, i, offline)
		return
	}
	// Looked up before replying, since an NSFW category decides who may see the reply.
	if pick != "" {
		list, err := l.categories(view.owner)
		if err != nil {
			log.Print(err)
			whisper(s, i, "❌ Couldn't read your categories. Try again, and restart NanoYomi if it keeps happening.")
			return
		}
		found, ok := match(list, pick)
		if !ok {
			whisper(s, i, "You don't have that category. Pick one from the suggestions.")
			return
		}
		view.category, view.nsfw = found.ID, view.nsfw || found.NSFW
	}
	var flags discordgo.MessageFlags
	if view.nsfw && !marked && !adult(s, i.ChannelID) {
		flags = discordgo.MessageFlagsEphemeral
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	})
	if err != nil {
		log.Print(err)
		return
	}
	l.show(s, i, view, 0)
}

func (l *Link) turn(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	user, _ := caller(i)
	view, action, page, ok := parseID(i.MessageComponentData().CustomID)
	private := i.Message != nil && i.Message.Flags&discordgo.MessageFlagsEphemeral != 0
	switch {
	case !ok:
		return
	case user != view.owner:
		whisper(s, i, "That's someone else's library. Run /catalogue to browse yours.")
		return
	case action == "stop":
		l.cache.forget(view.session)
		stop(s, i)
		return
	case view.nsfw && !private && !marked && !adult(s, i.ChannelID):
		whisper(s, i, "This channel isn't marked NSFW any more. Run /catalogue again.")
		return
	case !l.has(view.session, page) && !l.Hub.Online(view.owner):
		whisper(s, i, offline)
		return
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate})
	if err != nil {
		log.Print(err)
		return
	}
	l.show(s, i, view, page)
}

const offline = "Your NanoYomi isn't connected. Open it, then go to Settings → Accounts & sync → Discord."

type edit struct {
	discordgo.WebhookEdit
	Flags discordgo.MessageFlags `json:"flags"`
}

func (l *Link) show(s *discordgo.Session, i *discordgo.InteractionCreate, view shelf, page int) {
	body, files, err := l.fill(i, view, page)
	if err != nil {
		log.Print(err)
		message := "❌ Couldn't load the library."
		if errors.Is(err, errOffline) || errors.Is(err, errSlow) {
			message = "❌ " + err.Error() + "."
		}
		if i.Type == discordgo.InteractionMessageComponent {
			_, err = s.FollowupMessageCreate(i.Interaction, false, &discordgo.WebhookParams{Content: message, Flags: discordgo.MessageFlagsEphemeral})
			if err != nil {
				log.Print(err)
			}
			return
		}
		body = []discordgo.MessageComponent{discordgo.TextDisplay{Content: message}}
	}
	if err := publish(s, i.Interaction, body, files); err != nil {
		log.Print(err)
	}
}

// WebhookEdit can't set flags, and a deferred reply only becomes a v2 message through its edit.
func publish(s *discordgo.Session, i *discordgo.Interaction, body []discordgo.MessageComponent, files []*discordgo.File) error {
	contentType, data, err := discordgo.MultipartBodyWithJSON(edit{
		WebhookEdit: discordgo.WebhookEdit{
			Components:      &body,
			Attachments:     &[]*discordgo.MessageAttachment{},
			AllowedMentions: &discordgo.MessageAllowedMentions{},
		},
		Flags: discordgo.MessageFlagsIsComponentsV2,
	}, files)
	if err != nil {
		return err
	}
	url := discordgo.EndpointWebhookMessage(i.AppID, i.Token, "@original")
	_, err = s.RequestWithLockedBucket("PATCH", url, contentType, data, s.Ratelimiter.LockBucket(discordgo.EndpointWebhookToken("", "")), 0)
	return err
}

func (l *Link) has(session string, page int) bool {
	_, ok := l.cache.get(session, page)
	return ok
}

func (l *Link) fill(i *discordgo.InteractionCreate, view shelf, page int) ([]discordgo.MessageComponent, []*discordgo.File, error) {
	d, ok := l.cache.get(view.session, page)
	if !ok {
		got, err := l.Hub.ask(view.owner, request{NSFW: view.nsfw, Page: page, PerPage: perPage, Category: view.category}, patience)
		if err != nil {
			return nil, nil, err
		}
		if got.Total == 0 {
			return []discordgo.MessageComponent{discordgo.TextDisplay{Content: "Nothing to show here yet."}}, nil, nil
		}
		got.Items = got.Items[:min(len(got.Items), perPage)]
		picture, err := render(got.Items)
		if err != nil {
			return nil, nil, err
		}
		got.Items = nil
		d = drawn{picture, got}
		l.cache.put(view.session, d)
	}
	files := []*discordgo.File{{Name: "catalogue.jpg", ContentType: "image/jpeg", Reader: bytes.NewReader(d.picture)}}
	_, name := caller(i)
	return card(name, view, d.got), files, nil
}

func card(name string, view shelf, got reply) []discordgo.MessageComponent {
	title := name + "'s library"
	if got.Category != "" {
		title += " · " + got.Category
	}
	accent := 0xff4a2b
	return []discordgo.MessageComponent{discordgo.Container{AccentColor: &accent, Components: []discordgo.MessageComponent{
		discordgo.TextDisplay{Content: fmt.Sprintf("### %s\n-# %d series · page %d of %d", title, got.Total, got.Page+1, got.Pages)},
		discordgo.MediaGallery{Items: []discordgo.MediaGalleryItem{{Media: discordgo.UnfurledMediaItem{URL: "attachment://catalogue.jpg"}}}},
		buttons(view, got.Page, got.Pages),
	}}}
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

func stop(s *discordgo.Session, i *discordgo.InteractionCreate) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsIsComponentsV2, Components: withoutButtons(i.Message.Components)},
	})
	if err != nil {
		log.Print(err)
	}
}

func withoutButtons(body []discordgo.MessageComponent) []discordgo.MessageComponent {
	var kept []discordgo.MessageComponent
	for _, part := range body {
		switch part := part.(type) {
		case *discordgo.ActionsRow:
			continue
		case *discordgo.Container:
			part.Components = withoutButtons(part.Components)
		}
		kept = append(kept, part)
	}
	return kept
}

// Button ids must differ even when two buttons lead to the same page.
func makeID(view shelf, action string, page int) string {
	return fmt.Sprintf("%s%s:%t:%d:%s:%s:%d", prefix, view.owner, view.nsfw, view.category, view.session, action, page)
}

func parseID(id string) (view shelf, action string, page int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(id, prefix), ":")
	if len(parts) != 6 {
		return
	}
	nsfw, err1 := strconv.ParseBool(parts[1])
	category, err2 := strconv.ParseInt(parts[2], 10, 64)
	page, err3 := strconv.Atoi(parts[5])
	return shelf{parts[0], nsfw, category, parts[3]}, parts[4], page, err1 == nil && err2 == nil && err3 == nil
}

func adult(s *discordgo.Session, channelID string) bool {
	channel, err := lookup(s, channelID)
	if err == nil && channel.IsThread() {
		channel, err = lookup(s, channel.ParentID)
	}
	return err == nil && channel.NSFW
}

func lookup(s *discordgo.Session, channelID string) (*discordgo.Channel, error) {
	if channel, err := s.State.Channel(channelID); err == nil {
		return channel, nil
	}
	return s.Channel(channelID)
}

func whisper(s *discordgo.Session, i *discordgo.InteractionCreate, message string) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: message, Flags: discordgo.MessageFlagsEphemeral},
	})
	if err != nil {
		log.Print(err)
	}
}
