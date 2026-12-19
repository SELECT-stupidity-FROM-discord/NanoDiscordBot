package catalogue

import (
	"encoding/json"
	"errors"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const offline = "Your NanoYomi isn't connected. Open it, then go to Settings → Accounts & sync → Discord."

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

func option(i *discordgo.InteractionCreate, name string) *discordgo.ApplicationCommandInteractionDataOption {
	for _, o := range i.ApplicationCommandData().Options {
		if o.Name == name {
			return o
		}
	}
	return nil
}

func flag(i *discordgo.InteractionCreate, name string) bool {
	o := option(i, name)
	return o != nil && o.BoolValue()
}

func word(i *discordgo.InteractionCreate, name string) string {
	if o := option(i, name); o != nil {
		return strings.TrimSpace(o.StringValue())
	}
	return ""
}

func hidden(s *discordgo.Session, i *discordgo.InteractionCreate, marked, nsfw bool) discordgo.MessageFlags {
	if nsfw && !marked && !adult(s, i.ChannelID) {
		return discordgo.MessageFlagsEphemeral
	}
	return 0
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

func respond(s *discordgo.Session, i *discordgo.InteractionCreate, kind discordgo.InteractionResponseType, data *discordgo.InteractionResponseData) bool {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: kind, Data: data})
	if err != nil {
		log.Print(err)
	}
	return err == nil
}

func later(s *discordgo.Session, i *discordgo.InteractionCreate, flags discordgo.MessageFlags) bool {
	return respond(s, i, discordgo.InteractionResponseDeferredChannelMessageWithSource, &discordgo.InteractionResponseData{Flags: flags})
}

func redraw(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	return respond(s, i, discordgo.InteractionResponseDeferredMessageUpdate, nil)
}

func whisper(s *discordgo.Session, i *discordgo.InteractionCreate, message string) {
	respond(s, i, discordgo.InteractionResponseChannelMessageWithSource, &discordgo.InteractionResponseData{Content: message, Flags: discordgo.MessageFlagsEphemeral})
}

func says(message string) []discordgo.MessageComponent {
	return []discordgo.MessageComponent{discordgo.TextDisplay{Content: message}}
}

func boxed(parts ...discordgo.MessageComponent) []discordgo.MessageComponent {
	accent := 0xff4a2b
	return []discordgo.MessageComponent{discordgo.Container{AccentColor: &accent, Components: parts}}
}

func picture(name string) discordgo.MediaGallery {
	return discordgo.MediaGallery{Items: []discordgo.MediaGalleryItem{{Media: discordgo.UnfurledMediaItem{URL: "attachment://" + name}}}}
}

// Writes a deferred reply. After a button, an error is whispered so the message keeps what it showed.
func finish(s *discordgo.Session, i *discordgo.InteractionCreate, body []discordgo.MessageComponent, files []*discordgo.File, err error) {
	if err != nil {
		log.Print(err)
		message := "❌ Couldn't load that."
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
		body, files = says(message), nil
	}
	if err := publish(s, i.Interaction, body, files); err != nil {
		log.Print(err)
	}
}

type edit struct {
	discordgo.WebhookEdit
	Flags discordgo.MessageFlags `json:"flags"`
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

func stop(s *discordgo.Session, i *discordgo.InteractionCreate) {
	respond(s, i, discordgo.InteractionResponseUpdateMessage, &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsIsComponentsV2, Components: withoutButtons(i.Message.Components)})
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
