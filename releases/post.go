package releases

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/bwmarrin/discordgo"
)

const (
	nano    = 0xff4a2b
	success = 0x248046
	failure = 0xda373c
)

func line(text string) discordgo.TextDisplay { return discordgo.TextDisplay{Content: text} }

func box(accent int, parts ...discordgo.MessageComponent) []discordgo.MessageComponent {
	return []discordgo.MessageComponent{discordgo.Container{AccentColor: &accent, Components: parts}}
}

func buttons(parts ...discordgo.MessageComponent) discordgo.ActionsRow {
	return discordgo.ActionsRow{Components: parts}
}

func button(style discordgo.ButtonStyle, label, id string) discordgo.Button {
	return discordgo.Button{Style: style, Label: label, CustomID: id}
}

func beside(cover, title string, parts ...string) []discordgo.MessageComponent {
	var texts []discordgo.MessageComponent
	for _, part := range parts {
		texts = append(texts, line(part))
	}
	if cover == "" {
		return texts
	}
	return []discordgo.MessageComponent{discordgo.Section{Components: texts, Accessory: discordgo.Thumbnail{Media: discordgo.UnfurledMediaItem{URL: cover}, Description: &title}}}
}

func chapter(r release) string {
	var parts []string
	if r.Volume != "" {
		parts = append(parts, "v."+r.Volume)
	}
	switch {
	case r.Chapter == "":
	case unicode.IsDigit([]rune(r.Chapter)[0]):
		parts = append(parts, "c."+r.Chapter)
	default:
		parts = append(parts, r.Chapter)
	}
	if len(parts) == 0 {
		return "New release"
	}
	return strings.Join(parts, " ")
}

func credit(groups []group) string {
	var names []string
	for _, g := range groups {
		if g.URL == "" {
			names = append(names, plain(g.Name))
		} else {
			names = append(names, "["+plain(g.Name)+"]("+g.URL+")")
		}
	}
	return strings.Join(names, ", ")
}

func details(info *series) string {
	if info == nil {
		return ""
	}
	var parts []string
	for _, part := range []string{info.Type, info.Year} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(info.Genres) > 0 {
		parts = append(parts, strings.Join(info.Genres[:min(3, len(info.Genres))], ", "))
	}
	return strings.Join(parts, " · ")
}

func alert(r release, info *series, note string, extra ...discordgo.MessageComponent) []discordgo.MessageComponent {
	cover := ""
	if info != nil {
		cover = info.Cover
	}
	small := details(info)
	if note != "" {
		small = strings.TrimPrefix(small+" · "+note, " · ")
	}
	body := fmt.Sprintf("**%s** · %s", chapter(r), credit(r.Groups))
	if small != "" {
		body += "\n-# " + small
	}
	row := []discordgo.MessageComponent{}
	if r.URL != "" {
		row = append(row, discordgo.Button{Style: discordgo.LinkButton, Label: "Open on MangaUpdates", URL: r.URL})
	}
	row = append(row, extra...)
	parts := beside(cover, r.Title, fmt.Sprintf("-# New chapter · <t:%d:R>", r.Time), "## "+plain(r.Title), body)
	if len(row) > 0 {
		parts = append(parts, buttons(row...))
	}
	return box(nano, parts...)
}

func send(s *discordgo.Session, channelID string, body []discordgo.MessageComponent) error {
	_, err := s.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{Flags: discordgo.MessageFlagsIsComponentsV2, Components: body, AllowedMentions: &discordgo.MessageAllowedMentions{}})
	return err
}

func dm(s *discordgo.Session, userID string, body []discordgo.MessageComponent) error {
	channel, err := s.UserChannelCreate(userID)
	if err != nil {
		return err
	}
	return send(s, channel.ID, body)
}

func unfollow(seriesID int64) discordgo.Button {
	return button(discordgo.SecondaryButton, "Unfollow", fmt.Sprintf("rel:unfollow:%d", seriesID))
}
