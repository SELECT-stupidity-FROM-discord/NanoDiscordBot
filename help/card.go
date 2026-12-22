package help

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	tracked = "https://github.com/SELECT-stupidity-FROM-discord/NanoYomi"
	source  = "https://github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot"
	prefix  = "help:"
	posted  = "### What gets posted\n- Pushes, branches and tags\n- Pull requests: opened, reopened, merged, closed, and updates from forks\n- Reviews and comments\n- Issues: opened, reopened, closed\n- Releases, and every 50th star"
)

type view struct {
	page, botID, name, avatar, channelID string
	commands                             map[string]string
	icon                                 *discordgo.ComponentEmoji
	ping                                 time.Duration
	started                              time.Time
}

func card(v view) []discordgo.MessageComponent {
	accent := 0xff4a2b
	body := []discordgo.MessageComponent{
		discordgo.Section{
			Components: []discordgo.MessageComponent{text("## " + v.name + "\nSteals emojis and stickers, and keeps an eye on NanoYomi's repo.")},
			Accessory:  discordgo.Thumbnail{Media: discordgo.UnfurledMediaItem{URL: v.avatar}},
		},
		discordgo.Separator{},
	}
	switch v.page {
	case "steal":
		body = append(body, v.steal()...)
	case "github":
		body = append(body, v.github()...)
	default:
		body = append(body, v.overview()...)
	}
	body = append(body, discordgo.Separator{}, v.tabs())
	return []discordgo.MessageComponent{discordgo.Container{AccentColor: &accent, Components: body}}
}

func (v view) overview() []discordgo.MessageComponent {
	ping := "measuring"
	if v.ping > 0 {
		ping = fmt.Sprintf("%d ms", v.ping.Milliseconds())
	}
	up := time.Since(v.started)
	status := fmt.Sprintf("### Status\n📶 Gateway ping: %s\n⏱️ Uptime: %dh %dm", ping, int(up.Hours()), int(up.Minutes())%60)
	return []discordgo.MessageComponent{
		text(fmt.Sprintf("### Steal\n%s copies custom emojis into this server.\nFor stickers, reply to one with <@%s> `steal`.", v.command("steal"), v.botID)),
		discordgo.Separator{},
		text(fmt.Sprintf("### Welcome\n%s greets new members with a banner in a channel you pick.\n%s shows you yours.", v.command("welcome-channel"), v.command("welcome-test"))),
		discordgo.Separator{},
		text(fmt.Sprintf("### Levels\nChatting earns XP, counted at most once a minute.\n%s shows your card, %s the top ten.\n%s picks where level-ups are posted.\n%s turns XP off for you and deletes yours.", v.command("rank"), v.command("leaderboard"), v.command("level-channel"), v.command("leveling"))),
		discordgo.Separator{},
		text(fmt.Sprintf("### Releases\n%s posts new MangaUpdates releases, with covers, in a channel you pick, and adult ones in a separate age-restricted channel.\n%s sends you a DM when a series you follow gets one.\n%s previews the card.", v.command("releases-channel"), v.command("subscribe"), v.command("releases-test"))),
		discordgo.Separator{},
		text(fmt.Sprintf("### Suggestions\n%s keeps a list of things to remember, sorted by category. Only you see yours.", v.command("suggest"))),
		discordgo.Separator{},
		text(fmt.Sprintf("### Library\n%s browses your NanoYomi library here.\n%s %s %s show where you are.\n%s %s %s pick out a series.\n%s %s %s do the rest.", v.command("catalogue"), v.command("reading"), v.command("updates"), v.command("history"), v.command("series"), v.command("random"), v.command("recommend"), v.command("stats"), v.command("compare"), v.command("pings"))),
		discordgo.Separator{},
		v.link("### GitHub updates\nPushes, pull requests, reviews, issues and releases from NanoYomi, a desktop manga reader, posted to a channel you pick.", "NanoYomi", tracked),
		discordgo.Separator{},
		v.link(status, "Source", source),
	}
}

func (v view) steal() []discordgo.MessageComponent {
	return []discordgo.MessageComponent{
		text(fmt.Sprintf("### Emojis\n%s `emoji:` paste one or more custom emojis.", v.command("steal"))),
		discordgo.Separator{},
		text(fmt.Sprintf("### Emojis and stickers from a message\nRight-click a message, then Apps, then `Steal`.\nFor a sticker, you can also reply to it with <@%s> `steal`.\n-# Needs the Manage Expressions permission.", v.botID)),
	}
}

func (v view) github() []discordgo.MessageComponent {
	status := "No channel set yet"
	if v.channelID != "" {
		status = "Posting to <#" + v.channelID + ">"
	}
	return []discordgo.MessageComponent{
		text(fmt.Sprintf("### Channel\n%s chooses where updates go.\n-# %s · Needs the Manage Server permission.", v.command("github-channel"), status)),
		discordgo.Separator{},
		text(posted),
	}
}

func (v view) tabs() discordgo.ActionsRow {
	var row discordgo.ActionsRow
	for _, tab := range [][2]string{{"home", "Overview"}, {"steal", "Steal"}, {"github", "GitHub"}} {
		style := discordgo.SecondaryButton
		if tab[0] == v.page {
			style = discordgo.DangerButton
		}
		row.Components = append(row.Components, discordgo.Button{Style: style, Label: tab[1], CustomID: prefix + tab[0]})
	}
	return row
}

func (v view) link(content, label, url string) discordgo.Section {
	return discordgo.Section{
		Components: []discordgo.MessageComponent{text(content)},
		Accessory:  discordgo.Button{Style: discordgo.LinkButton, Label: label, URL: url, Emoji: v.icon},
	}
}

func (v view) command(name string) string {
	return "</" + name + ":" + v.commands[name] + ">"
}

func text(content string) discordgo.TextDisplay {
	return discordgo.TextDisplay{Content: content}
}
