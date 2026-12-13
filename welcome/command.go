package welcome

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

var manageServer int64 = discordgo.PermissionManageServer

var Command = &discordgo.ApplicationCommand{
	Name:                     "welcome-channel",
	Description:              "Choose where new members are welcomed",
	DefaultMemberPermissions: &manageServer,
	Contexts:                 &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild},
	Options: []*discordgo.ApplicationCommandOption{{
		Type:         discordgo.ApplicationCommandOptionChannel,
		Name:         "channel",
		Description:  "Defaults to this channel",
		ChannelTypes: []discordgo.ChannelType{discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews},
	}},
}

var TestCommand = &discordgo.ApplicationCommand{
	Name:                     "welcome-test",
	Description:              "See your own welcome banner",
	DefaultMemberPermissions: &manageServer,
	Contexts:                 &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild},
}

func (w *Welcomer) OnInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	data := i.ApplicationCommandData()
	if data.Name != Command.Name && data.Name != TestCommand.Name {
		return
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})
	if err != nil {
		log.Print(err)
		return
	}
	i.Member.GuildID = i.GuildID
	var reply string
	var files []*discordgo.File
	if data.Name == TestCommand.Name {
		if banner, err := w.card(s, i.Member); err != nil {
			log.Print(err)
			reply = "❌ Couldn't draw the banner."
		} else {
			files = []*discordgo.File{banner}
		}
	} else {
		channelID := i.ChannelID
		if len(data.Options) > 0 {
			channelID = data.Options[0].ChannelValue(nil).ID
		}
		reply = w.choose(s, channelID, i.Member)
	}
	if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &reply, Files: files}); err != nil {
		log.Print(err)
	}
}

func (w *Welcomer) choose(s *discordgo.Session, channelID string, m *discordgo.Member) string {
	mention := "<#" + channelID + ">"
	if err := w.post(s, channelID, "New members will be welcomed like this.", m); err != nil {
		log.Print(err)
		return "❌ I can't post in " + mention + ". Give me View Channel, Send Messages and Attach Files there."
	}
	if err := w.Set(m.GuildID, channelID); err != nil {
		log.Print(err)
		return "❌ Couldn't save the channel."
	}
	reply := "✅ New members are welcomed in " + mention + "."
	if !w.Members {
		reply += "\n⚠️ Turn on Server Members Intent in the Developer Portal and restart me, or I won't see anyone join."
	}
	return reply
}
