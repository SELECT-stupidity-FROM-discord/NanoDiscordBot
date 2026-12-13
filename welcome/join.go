package welcome

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

var client = &http.Client{Timeout: 15 * time.Second}

type Welcomer struct {
	Banner  *Banner
	Get     func(guildID string) string
	Set     func(guildID, channelID string) error
	Members bool
}

func (w *Welcomer) OnJoin(s *discordgo.Session, e *discordgo.GuildMemberAdd) {
	channelID := w.Get(e.GuildID)
	if channelID == "" || e.User.Bot {
		return
	}
	if err := w.post(s, channelID, "", e.Member); err != nil {
		log.Print(err)
	}
}

func (w *Welcomer) post(s *discordgo.Session, channelID, content string, m *discordgo.Member) error {
	banner, err := w.card(s, m)
	if err != nil {
		return err
	}
	_, err = s.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{Content: content, Files: []*discordgo.File{banner}})
	return err
}

func (w *Welcomer) card(s *discordgo.Session, m *discordgo.Member) (*discordgo.File, error) {
	avatar, err := fetch(strings.Replace(m.AvatarURL("256"), ".gif", ".png", 1))
	if err != nil {
		return nil, err
	}
	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		return nil, err
	}
	s.State.RLock()
	number := guild.MemberCount
	s.State.RUnlock()
	banner, err := w.Banner.Render(avatar, m.DisplayName(), m.User.Username, number)
	if err != nil {
		return nil, err
	}
	return &discordgo.File{Name: "welcome.png", ContentType: "image/png", Reader: bytes.NewReader(banner)}, nil
}

func fetch(url string) (image.Image, error) {
	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("avatar download failed: %s", res.Status)
	}
	avatar, _, err := image.Decode(io.LimitReader(res.Body, 4<<20))
	return avatar, err
}
