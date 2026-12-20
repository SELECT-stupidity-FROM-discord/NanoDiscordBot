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
	say := func(content string) (*discordgo.Message, error) {
		return s.ChannelMessageSendReply(m.ChannelID, content, m.Reference())
	}
	perms, err := s.UserChannelPermissions(m.Author.ID, m.ChannelID)
	if err != nil {
		log.Print(err)
		return
	}
	if perms&manage != 0 {
		steal(s, m.Author.ID, jobs(s, m.GuildID, ref.Content, ref.StickerItems), room(s, m.GuildID), say)
	} else if _, err := say("You need the Manage Expressions permission to steal."); err != nil {
		log.Print(err)
	}
}
