package level

import (
	"log"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	"github.com/bwmarrin/discordgo"
)

var guildOnly = &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild}

var Commands = []*discordgo.ApplicationCommand{{
	Name:        "rank",
	Description: "Show a level and rank card",
	Contexts:    guildOnly,
	Options: []*discordgo.ApplicationCommandOption{{
		Type:        discordgo.ApplicationCommandOptionUser,
		Name:        "user",
		Description: "Defaults to you",
	}},
}, {
	Name:        "leaderboard",
	Description: "See who has the most XP",
	Contexts:    guildOnly,
}}

func (l *Levels) OnInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	name := i.ApplicationCommandData().Name
	if name != "rank" && name != "leaderboard" {
		return
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource})
	if err != nil {
		log.Print(err)
		return
	}
	// Listing people must not ping them.
	edit := &discordgo.WebhookEdit{AllowedMentions: &discordgo.MessageAllowedMentions{}}
	var reply string
	if name == "leaderboard" {
		reply, err = l.leaderboard(i.GuildID)
	} else if member := target(i); member.User.Bot {
		reply = "Bots don't earn XP."
	} else {
		var file *discordgo.File
		if file, err = l.rank(i.GuildID, member); err == nil {
			edit.Files = []*discordgo.File{file}
		}
	}
	if err != nil {
		log.Print(err)
		reply = "❌ Something went wrong."
	}
	if reply != "" {
		edit.Content = &reply
	}
	if _, err := s.InteractionResponseEdit(i.Interaction, edit); err != nil {
		log.Print(err)
	}
}

// target is the member asked about, who may have left the server.
func target(i *discordgo.InteractionCreate) *discordgo.Member {
	member := *i.Member
	data := i.ApplicationCommandData()
	if len(data.Options) > 0 {
		id := data.Options[0].UserValue(nil).ID
		member = discordgo.Member{}
		if found := data.Resolved.Members[id]; found != nil {
			member = *found
		}
		member.User = data.Resolved.Users[id]
	}
	member.GuildID = i.GuildID
	return &member
}

func (l *Levels) rank(guildID string, m *discordgo.Member) (*discordgo.File, error) {
	stats, err := l.stats(guildID, m.User.ID)
	if err != nil {
		return nil, err
	}
	avatar, err := canvas.Avatar(m.AvatarURL("512"))
	if err != nil {
		log.Print(err)
	}
	return attach("rank.png", card(avatar, named(m.DisplayName(), m.User.Username), m.User.Username, stats))
}
