package help

import (
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

var Command = &discordgo.ApplicationCommand{
	Name:        "help",
	Description: "See what this bot can do",
	Contexts:    &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild},
}

type Help struct {
	Commands map[string]string
	Channel  func(guildID string) string
	Icon     *discordgo.ComponentEmoji
	Started  time.Time
}

func (h *Help) OnInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	page, kind := "home", discordgo.InteractionResponseChannelMessageWithSource
	switch {
	case i.Type == discordgo.InteractionApplicationCommand && i.ApplicationCommandData().Name == Command.Name:
	case i.Type == discordgo.InteractionMessageComponent && strings.HasPrefix(i.MessageComponentData().CustomID, prefix):
		page = strings.TrimPrefix(i.MessageComponentData().CustomID, prefix)
		kind = discordgo.InteractionResponseUpdateMessage
	default:
		return
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: kind,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsEphemeral | discordgo.MessageFlagsIsComponentsV2,
			Components: card(view{
				page:      page,
				botID:     s.State.User.ID,
				name:      s.State.User.Username,
				avatar:    s.State.User.AvatarURL("128"),
				channelID: h.Channel(i.GuildID),
				commands:  h.Commands,
				icon:      h.Icon,
				ping:      s.HeartbeatLatency(),
				started:   h.Started,
			}),
		},
	})
	if err != nil {
		log.Print(err)
	}
}
