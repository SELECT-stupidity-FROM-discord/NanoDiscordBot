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
	owner, nsfw, page, ok := parseID(i.MessageComponentData().CustomID)
	private := i.Message != nil && i.Message.Flags&discordgo.MessageFlagsEphemeral != 0
	switch {
	case !ok:
		return
	case i.Member.User.ID != owner:
		whisper(s, i, "That's someone else's library. Run /catalogue to browse yours.")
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

func (l *Link) show(s *discordgo.Session, i *discordgo.InteractionCreate, nsfw bool, page int) {
	edit := &discordgo.WebhookEdit{AllowedMentions: &discordgo.MessageAllowedMentions{}}
	content, err := l.fill(i, nsfw, page, edit)
	if err != nil {
		log.Print(err)
		content = "❌ Couldn't load the library."
		if errors.Is(err, errOffline) || errors.Is(err, errSlow) {
			content = "❌ " + err.Error() + "."
		}
	}
	edit.Content = &content
	if _, err := s.InteractionResponseEdit(i.Interaction, edit); err != nil {
		log.Print(err)
	}
}

func (l *Link) fill(i *discordgo.InteractionCreate, nsfw bool, page int, edit *discordgo.WebhookEdit) (string, error) {
	userID := i.Member.User.ID
	got, err := l.Hub.ask(userID, request{NSFW: nsfw, Page: page, PerPage: perPage})
	if err != nil {
		return "", err
	}
	if got.Total == 0 {
		edit.Components = &[]discordgo.MessageComponent{}
		edit.Attachments = &[]*discordgo.MessageAttachment{}
		return "Nothing to show in your library yet.", nil
	}
	got.Items = got.Items[:min(len(got.Items), perPage)]
	picture, err := render(got.Items)
	if err != nil {
		return "", err
	}
	edit.Files = []*discordgo.File{{Name: "catalogue.jpg", ContentType: "image/jpeg", Reader: bytes.NewReader(picture)}}
	edit.Attachments = &[]*discordgo.MessageAttachment{}
	edit.Components = &[]discordgo.MessageComponent{buttons(userID, nsfw, got.Page, got.Pages)}
	return fmt.Sprintf("**%s's library** · %d series · page %d of %d", i.Member.DisplayName(), got.Total, got.Page+1, got.Pages), nil
}

func buttons(owner string, nsfw bool, page, pages int) discordgo.ActionsRow {
	button := func(label string, to int) discordgo.Button {
		return discordgo.Button{Style: discordgo.SecondaryButton, Label: label, CustomID: makeID(owner, nsfw, to), Disabled: to < 0 || to >= pages}
	}
	return discordgo.ActionsRow{Components: []discordgo.MessageComponent{button("◀ Previous", page-1), button("Next ▶", page+1)}}
}

func makeID(owner string, nsfw bool, page int) string {
	return fmt.Sprintf("%s%s:%t:%d", prefix, owner, nsfw, page)
}

func parseID(id string) (owner string, nsfw bool, page int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(id, prefix), ":")
	if len(parts) != 3 {
		return "", false, 0, false
	}
	nsfw, err1 := strconv.ParseBool(parts[1])
	page, err2 := strconv.Atoi(parts[2])
	return parts[0], nsfw, page, err1 == nil && err2 == nil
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
