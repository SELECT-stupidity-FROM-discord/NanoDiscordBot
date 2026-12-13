package updates

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

var manageServer int64 = discordgo.PermissionManageServer

var Command = &discordgo.ApplicationCommand{
	Name:                     "github-channel",
	Description:              "Choose where GitHub updates are posted",
	DefaultMemberPermissions: &manageServer,
	Contexts:                 &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild},
	Options: []*discordgo.ApplicationCommandOption{{
		Type:         discordgo.ApplicationCommandOptionChannel,
		Name:         "channel",
		Description:  "Defaults to this channel",
		ChannelTypes: []discordgo.ChannelType{discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews},
	}},
}

func (c *Channels) OnInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand || i.ApplicationCommandData().Name != Command.Name {
		return
	}
	channelID := i.ChannelID
	if options := i.ApplicationCommandData().Options; len(options) > 0 {
		channelID = options[0].ChannelValue(nil).ID
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: c.choose(s, i.GuildID, channelID),
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
	if err != nil {
		log.Print(err)
	}
}

func (c *Channels) choose(s *discordgo.Session, guildID, channelID string) string {
	mention := "<#" + channelID + ">"
	if _, err := s.ChannelMessageSendEmbed(channelID, &discordgo.MessageEmbed{Description: "GitHub updates will be posted here."}); err != nil {
		log.Print(err)
		return "❌ I can't post in " + mention + ". Give me View Channel, Send Messages and Embed Links there."
	}
	if err := c.set(guildID, channelID); err != nil {
		log.Print(err)
		return "❌ Couldn't save the channel."
	}
	return "✅ GitHub updates go to " + mention + "."
}
