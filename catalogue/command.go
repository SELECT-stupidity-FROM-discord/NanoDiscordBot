package catalogue

import (
	"bytes"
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
	Contexts:    &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild},
	Options: []*discordgo.ApplicationCommandOption{{
		Type:        discordgo.ApplicationCommandOptionBoolean,
		Name:        "nsfw",
		Description: "Include NSFW series. Only you see them outside NSFW channels",
	}},
}

func (l *Link) OnInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch {
	case i.Type == discordgo.InteractionApplicationCommand && i.ApplicationCommandData().Name == Command.Name:
		l.open(s, i)
	case i.Type == discordgo.InteractionMessageComponent && strings.HasPrefix(i.MessageComponentData().CustomID, prefix):
		l.turn(s, i)
	}
}

func (l *Link) open(s *discordgo.Session, i *discordgo.InteractionCreate) {
	options := i.ApplicationCommandData().Options
	nsfw := len(options) > 0 && options[0].BoolValue()
	if !l.Hub.Online(i.Member.User.ID) {
		whisper(s, i, offline)
		return
	}
	var flags discordgo.MessageFlags
	if nsfw && !adult(s, i.ChannelID) {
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
	l.show(s, i, nsfw, 0)
}

func (l *Link) turn(s *discordgo.Session, i *discordgo.InteractionCreate) {
	owner, nsfw, action, page, ok := parseID(i.MessageComponentData().CustomID)
	private := i.Message != nil && i.Message.Flags&discordgo.MessageFlagsEphemeral != 0
	switch {
	case !ok:
		return
	case i.Member.User.ID != owner:
		whisper(s, i, "That's someone else's library. Run /catalogue to browse yours.")
		return
	case action == "stop":
		stop(s, i)
		return
	case nsfw && !private && !adult(s, i.ChannelID):
		whisper(s, i, "This channel isn't marked NSFW any more. Run /catalogue again.")
		return
	case !l.Hub.Online(owner):
		whisper(s, i, offline)
		return
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate})
	if err != nil {
		log.Print(err)
		return
	}
	l.show(s, i, nsfw, page)
}

const offline = "Your NanoYomi isn't connected. Open it, then go to Settings → Accounts & sync → Discord."

type edit struct {
	discordgo.WebhookEdit
	Flags discordgo.MessageFlags `json:"flags"`
}

func (l *Link) show(s *discordgo.Session, i *discordgo.InteractionCreate, nsfw bool, page int) {
	body, files, err := l.fill(i, nsfw, page)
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

func (l *Link) fill(i *discordgo.InteractionCreate, nsfw bool, page int) ([]discordgo.MessageComponent, []*discordgo.File, error) {
	userID := i.Member.User.ID
	got, err := l.Hub.ask(userID, request{NSFW: nsfw, Page: page, PerPage: perPage})
	if err != nil {
		return nil, nil, err
	}
	if got.Total == 0 {
		return []discordgo.MessageComponent{discordgo.TextDisplay{Content: "Nothing to show in your library yet."}}, nil, nil
	}
	got.Items = got.Items[:min(len(got.Items), perPage)]
	picture, err := render(got.Items)
	if err != nil {
		return nil, nil, err
	}
	files := []*discordgo.File{{Name: "catalogue.jpg", ContentType: "image/jpeg", Reader: bytes.NewReader(picture)}}
	return card(i.Member.DisplayName(), userID, nsfw, got), files, nil
}

func card(name, userID string, nsfw bool, got reply) []discordgo.MessageComponent {
	accent := 0xff4a2b
	return []discordgo.MessageComponent{discordgo.Container{AccentColor: &accent, Components: []discordgo.MessageComponent{
		discordgo.TextDisplay{Content: fmt.Sprintf("### %s's library\n-# %d series · page %d of %d", name, got.Total, got.Page+1, got.Pages)},
		discordgo.MediaGallery{Items: []discordgo.MediaGalleryItem{{Media: discordgo.UnfurledMediaItem{URL: "attachment://catalogue.jpg"}}}},
		buttons(userID, nsfw, got.Page, got.Pages),
	}}}
}

func buttons(owner string, nsfw bool, page, pages int) discordgo.ActionsRow {
	button := func(action, label string, to int, off bool) discordgo.Button {
		return discordgo.Button{Style: discordgo.SecondaryButton, Label: label, CustomID: makeID(owner, nsfw, action, to), Disabled: off}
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
func makeID(owner string, nsfw bool, action string, page int) string {
	return fmt.Sprintf("%s%s:%t:%s:%d", prefix, owner, nsfw, action, page)
}

func parseID(id string) (owner string, nsfw bool, action string, page int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(id, prefix), ":")
	if len(parts) != 4 {
		return
	}
	nsfw, err1 := strconv.ParseBool(parts[1])
	page, err2 := strconv.Atoi(parts[3])
	return parts[0], nsfw, parts[2], page, err1 == nil && err2 == nil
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
