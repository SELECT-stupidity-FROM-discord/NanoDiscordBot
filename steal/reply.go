package steal

import (
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func wantsSteal(content, botID string) bool {
	rest := strings.Replace(content, "<@"+botID+">", "", 1)
	return rest != content && strings.EqualFold(strings.TrimLeft(strings.TrimSpace(rest), "/!"), "steal")
}

func OnReply(s *discordgo.Session, m *discordgo.MessageCreate) {
	ref := m.ReferencedMessage
	if ref == nil || m.GuildID == "" || m.Author.Bot || !wantsSteal(m.Content, s.State.User.ID) {
		return
	}
	out := "You need the Manage Expressions permission to steal."
	perms, err := s.UserChannelPermissions(m.Author.ID, m.ChannelID)
	if err != nil {
		log.Print(err)
		return
	}
	if perms&manage != 0 {
		out = steal(s, m.GuildID, ref.Content, ref.StickerItems)
	}
	if _, err := s.ChannelMessageSendReply(m.ChannelID, out, m.Reference()); err != nil {
		log.Print(err)
	}
}
