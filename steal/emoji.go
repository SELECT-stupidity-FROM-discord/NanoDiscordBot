package steal

import (
	"encoding/base64"
	"net/http"
	"regexp"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var emojiPattern = regexp.MustCompile(`<(a?):(\w{2,32}):(\d{15,21})>`)

type emoji struct{ name, url string }

func parseEmojis(text string) []emoji {
	var found []emoji
	seen := map[string]bool{}
	for _, m := range emojiPattern.FindAllStringSubmatch(text, -1) {
		animated, name, id := m[1] == "a", m[2], m[3]
		if seen[id] {
			continue
		}
		seen[id] = true
		ext := ".png"
		if animated {
			ext = ".gif"
		}
		found = append(found, emoji{name, discordgo.EndpointCDN + "emojis/" + id + ext})
	}
	return found
}

func addEmoji(s *discordgo.Session, guildID string, e emoji) error {
	data, err := download(e.url)
	if err != nil {
		data, err = download(strings.Replace(e.url, ".gif", ".webp?animated=true", 1))
	}
	if err != nil {
		return err
	}
	_, err = s.GuildEmojiCreate(guildID, &discordgo.EmojiParams{
		Name:  e.name,
		Image: "data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data),
	}, discordgo.WithRetryOnRatelimit(false))
	return err
}
