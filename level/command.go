package level

import (
	"log"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	"github.com/bwmarrin/discordgo"
)

var guildOnly = &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild}

var manageServer int64 = discordgo.PermissionManageServer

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
}, {
	Name:        "leveling",
	Description: "Turn XP on or off for yourself",
	Contexts:    guildOnly,
	Options: []*discordgo.ApplicationCommandOption{{
		Type:        discordgo.ApplicationCommandOptionBoolean,
		Name:        "enabled",
		Description: "False asks to delete your XP in every server",
		Required:    true,
	}},
}, {
	Name:                     "level-channel",
	Description:              "Choose where level-ups are posted",
	DefaultMemberPermissions: &manageServer,
	Contexts:                 guildOnly,
	Options: []*discordgo.ApplicationCommandOption{{
		Type:         discordgo.ApplicationCommandOptionChannel,
		Name:         "channel",
		Description:  "Defaults to this channel",
		ChannelTypes: []discordgo.ChannelType{discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews},
	}, {
		Type:        discordgo.ApplicationCommandOptionBoolean,
		Name:        "off",
		Description: "Post level-ups wherever they happen again",
	}},
}}

func (l *Levels) OnInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type == discordgo.InteractionMessageComponent {
		l.confirm(s, i)
		return
	}
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	response := &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource}
	switch i.ApplicationCommandData().Name {
	case "rank", "leaderboard":
	case "leveling":
		l.ask(s, i)
		return
	case "level-channel":
		response.Data = &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}
	default:
		return
	}
	if err := s.InteractionRespond(i.Interaction, response); err != nil {
		log.Print(err)
		return
	}
	reply, file, err := l.answer(s, i)
	if err != nil {
		log.Print(err)
		reply, file = "❌ Something went wrong.", nil
	}
	edit := &discordgo.WebhookEdit{AllowedMentions: &discordgo.MessageAllowedMentions{}}
	if file != nil {
		edit.Files = []*discordgo.File{file}
	} else {
		edit.Content = &reply
	}
	if _, err := s.InteractionResponseEdit(i.Interaction, edit); err != nil {
		log.Print(err)
	}
}

func (l *Levels) answer(s *discordgo.Session, i *discordgo.InteractionCreate) (reply string, file *discordgo.File, err error) {
	data := i.ApplicationCommandData()
	switch data.Name {
	case "level-channel":
		reply, err = l.choose(s, i)
	case "leaderboard":
		reply = "Nobody has earned XP yet."
		file, err = l.leaderboard(s, i.GuildID, i.Member.User.ID)
	case "rank":
		member := target(i)
		if member.User.Bot {
			return "Bots don't earn XP.", nil, nil
		}
		out, err := l.optedOut(member.User.ID)
		if err != nil || out {
			return "<@" + member.User.ID + "> has opted out of leveling.", nil, err
		}
		file, err = l.rank(i.GuildID, member)
		return "", file, err
	}
	return reply, file, err
}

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

func (l *Levels) leaderboard(s *discordgo.Session, guildID, viewerID string) (*discordgo.File, error) {
	entries, err := l.top(guildID)
	if err != nil || len(entries) == 0 {
		return nil, err
	}
	return attach("leaderboard.png", board(faces(s, guildID, viewerID, entries)))
}
