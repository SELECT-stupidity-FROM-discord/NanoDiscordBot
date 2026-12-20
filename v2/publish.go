package v2

import (
	"github.com/bwmarrin/discordgo"
)

type edit struct {
	discordgo.WebhookEdit
	Flags discordgo.MessageFlags `json:"flags"`
}

func Publish(s *discordgo.Session, i *discordgo.Interaction, body []discordgo.MessageComponent, files []*discordgo.File) error {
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
