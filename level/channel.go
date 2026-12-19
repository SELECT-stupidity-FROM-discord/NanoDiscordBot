package level

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

const canPost = discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionAttachFiles

// choose saves where level-ups go and says what happened.
func (l *Levels) choose(s *discordgo.Session, i *discordgo.InteractionCreate) (string, error) {
	channelID := i.ChannelID
	for _, option := range i.ApplicationCommandData().Options {
		switch {
		case option.Name == "channel":
			channelID = option.ChannelValue(nil).ID
		case option.BoolValue():
			return "✅ Level-ups are posted wherever they happen.", l.Set(i.GuildID, "")
		}
	}
	mention := "<#" + channelID + ">"
	perms, err := s.UserChannelPermissions(s.State.User.ID, channelID)
	if err != nil || perms&canPost != canPost {
		if err != nil {
			log.Print(err)
		}
		return "❌ I can't post in " + mention + ". Give me View Channel, Send Messages and Attach Files there.", nil
	}
	return "✅ Level-ups are posted in " + mention + ".", l.Set(i.GuildID, channelID)
}
