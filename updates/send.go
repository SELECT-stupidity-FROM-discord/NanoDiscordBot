package updates

import (
	"errors"
	"log"

	"github.com/bwmarrin/discordgo"
)

func (c *Channels) Send(s *discordgo.Session, m *discordgo.MessageEmbed) error {
	ids, err := c.all()
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		log.Print("no channel set, run /github-channel")
	}
	var failed []error
	for _, id := range ids {
		if _, err := s.ChannelMessageSendEmbed(id, m); err != nil {
			log.Printf("channel %s: %v", id, err)
			failed = append(failed, err)
		}
	}
	if len(failed) < len(ids) {
		return nil
	}
	return errors.Join(failed...)
}
