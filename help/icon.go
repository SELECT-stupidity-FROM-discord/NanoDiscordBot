package help

import (
	_ "embed"
	"encoding/base64"
	"slices"

	"github.com/bwmarrin/discordgo"
)

//go:embed github.png
var githubPNG []byte

func Icon(s *discordgo.Session, appID string) (*discordgo.ComponentEmoji, error) {
	emojis, err := s.ApplicationEmojis(appID)
	if err != nil {
		return nil, err
	}
	var emoji *discordgo.Emoji
	if i := slices.IndexFunc(emojis, func(e *discordgo.Emoji) bool { return e.Name == "github" }); i >= 0 {
		emoji = emojis[i]
	} else {
		image := "data:image/png;base64," + base64.StdEncoding.EncodeToString(githubPNG)
		if emoji, err = s.ApplicationEmojiCreate(appID, &discordgo.EmojiParams{Name: "github", Image: image}); err != nil {
			return nil, err
		}
	}
	return &discordgo.ComponentEmoji{Name: emoji.Name, ID: emoji.ID}, nil
}
