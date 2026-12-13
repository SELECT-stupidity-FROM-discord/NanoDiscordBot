package steal

import (
	"errors"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func steal(s *discordgo.Session, guildID, text string, stickers []*discordgo.StickerItem) string {
	var lines []string
	for _, e := range parseEmojis(text) {
		lines = append(lines, report("emoji", e.name, addEmoji(s, guildID, e)))
	}
	for _, st := range stickers {
		lines = append(lines, report("sticker", st.Name, addSticker(s, guildID, st)))
	}
	if len(lines) == 0 {
		return "Nothing to steal: no custom emoji or sticker found."
	}
	out := []rune(strings.Join(lines, "\n"))
	return string(out[:min(len(out), 2000)])
}

func report(kind, name string, err error) string {
	if err == nil {
		return "✅ Stole " + kind + " `" + name + "`"
	}
	reason := err.Error()
	var rest *discordgo.RESTError
	if errors.As(err, &rest) && rest.Message != nil {
		reason = rest.Message.Message
	}
	return "❌ Couldn't steal " + kind + " `" + name + "`: " + reason
}
