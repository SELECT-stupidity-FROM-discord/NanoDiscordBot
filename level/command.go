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
		Description: "False deletes your XP in every server, for good",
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
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	name := i.ApplicationCommandData().Name
	if name != "rank" && name != "leaderboard" && name != "level-channel" && name != "leveling" {
		return
	}
	response := &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource}
	if name == "level-channel" || name == "leveling" {
		response.Data = &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}
	}
	err := s.InteractionRespond(i.Interaction, response)
	if err != nil {
		log.Print(err)
		return
	}
	var file *discordgo.File
	var reply string
	if name == "leveling" {
		reply, err = l.opt(i.Member.User.ID, i.ApplicationCommandData().Options[0].BoolValue())
	} else if name == "level-channel" {
		reply, err = l.choose(s, i)
	} else if name == "leaderboard" {
		file, err = l.leaderboard(s, i.GuildID, i.Member.User.ID)
		reply = "Nobody has earned XP yet."
	} else if member := target(i); member.User.Bot {
		reply = "Bots don't earn XP."
	} else {
		var out bool
		if out, err = l.optedOut(member.User.ID); out {
			reply = "<@" + member.User.ID + "> has opted out of leveling."
		} else if err == nil {
			file, err = l.rank(i.GuildID, member)
		}
	}
	// Naming someone must not ping them.
	edit := &discordgo.WebhookEdit{AllowedMentions: &discordgo.MessageAllowedMentions{}}
	switch {
	case err != nil:
		log.Print(err)
		reply = "❌ Something went wrong."
		edit.Content = &reply
	case file != nil:
		edit.Files = []*discordgo.File{file}
	default:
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

// leaderboard returns no file while nobody has XP.
func (l *Levels) leaderboard(s *discordgo.Session, guildID, viewerID string) (*discordgo.File, error) {
	entries, err := l.top(guildID)
	if err != nil || len(entries) == 0 {
		return nil, err
	}
	return attach("leaderboard.png", board(faces(s, guildID, viewerID, entries)))
}
