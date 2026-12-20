package steal

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

var (
	manage    int64 = discordgo.PermissionManageGuildExpressions
	guildOnly       = []discordgo.InteractionContextType{discordgo.InteractionContextGuild}
)

var Commands = []*discordgo.ApplicationCommand{
	{
		Name:                     "steal",
		Description:              "Copy custom emojis into this server",
		DefaultMemberPermissions: &manage,
		Contexts:                 &guildOnly,
		Options: []*discordgo.ApplicationCommandOption{{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "emoji",
			Description: "One or more custom emojis",
			Required:    true,
		}},
	},
	{
		Name:                     "Steal",
		Type:                     discordgo.MessageApplicationCommand,
		DefaultMemberPermissions: &manage,
		Contexts:                 &guildOnly,
	},
}

func OnInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	var text string
	var stickers []*discordgo.StickerItem
	switch data := i.ApplicationCommandData(); data.Name {
	case "steal":
		text = data.Options[0].StringValue()
	case "Steal":
		msg := data.Resolved.Messages[data.TargetID]
		text, stickers = msg.Content, msg.StickerItems
	default:
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource}); err != nil {
		log.Print(err)
		return
	}
	steal(s, i.Member.User.ID, jobs(s, i.GuildID, text, stickers), room(s, i.GuildID), func(content string) (*discordgo.Message, error) {
		return s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &content})
	})
}
