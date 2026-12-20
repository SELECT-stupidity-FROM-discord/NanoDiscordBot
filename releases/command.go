package releases

import (
	"bytes"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/v2"
	"github.com/bwmarrin/discordgo"
)

const canPost = discordgo.PermissionViewChannel | discordgo.PermissionSendMessages

var manage = int64(discordgo.PermissionManageServer)

var Commands = []*discordgo.ApplicationCommand{
	{
		Name:                     "releases-channel",
		Description:              "Post new MangaUpdates releases in a channel",
		DefaultMemberPermissions: &manage,
		Options: []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionChannel, Name: "channel", Description: "Where to post, this channel by default", ChannelTypes: []discordgo.ChannelType{discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews}},
			{Type: discordgo.ApplicationCommandOptionString, Name: "kind", Description: "Regular series, or adult ones in an age-restricted channel", Choices: []*discordgo.ApplicationCommandOptionChoice{{Name: "Regular", Value: "regular"}, {Name: "Adult", Value: "adult"}}},
			{Type: discordgo.ApplicationCommandOptionBoolean, Name: "off", Description: "Stop posting this kind of release"},
		},
	},
	{Name: "releases-test", Description: "Preview how a release card looks"},
	{
		Name:        "subscribe",
		Description: "Get a DM when a series gets a new release",
		Options: []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionString, Name: "series", Description: "Part of the title", Required: true},
		},
	},
}

func (f *Feed) OnInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		switch i.ApplicationCommandData().Name {
		case "releases-channel":
			f.setup(s, i)
		case "subscribe":
			f.search(s, i)
		case "releases-test":
			f.preview(s, i)
		}
	case discordgo.InteractionMessageComponent:
		if strings.HasPrefix(i.MessageComponentData().CustomID, "rel:") {
			f.component(s, i)
		}
	}
}

func whisper(s *discordgo.Session, i *discordgo.InteractionCreate, message string) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Content: message, Flags: discordgo.MessageFlagsEphemeral}})
	if err != nil {
		log.Print(err)
	}
}

func (f *Feed) setup(s *discordgo.Session, i *discordgo.InteractionCreate) {
	channelID, adult, off := i.ChannelID, false, false
	for _, option := range i.ApplicationCommandData().Options {
		switch option.Name {
		case "channel":
			channelID = option.ChannelValue(nil).ID
		case "kind":
			adult = option.StringValue() == "adult"
		case "off":
			off = option.BoolValue()
		}
	}
	kind := "Regular"
	if adult {
		kind = "Adult"
	}
	if off {
		if err := f.store.setChannel(i.GuildID, adult, ""); err != nil {
			log.Print(err)
			whisper(s, i, "❌ Couldn't save that.")
			return
		}
		whisper(s, i, "✅ "+kind+" releases are no longer posted.")
		return
	}
	mention := "<#" + channelID + ">"
	if adult && !nsfw(s, channelID) {
		whisper(s, i, "❌ "+mention+" isn't age-restricted. Turn that on in the channel's settings first.")
		return
	}
	perms, err := s.UserChannelPermissions(s.State.User.ID, channelID)
	if err != nil || perms&canPost != canPost {
		whisper(s, i, "❌ I can't post in "+mention+". Give me View Channel and Send Messages there.")
		return
	}
	if err := f.store.setChannel(i.GuildID, adult, channelID); err != nil {
		log.Print(err)
		whisper(s, i, "❌ Couldn't save that.")
		return
	}
	whisper(s, i, "✅ "+kind+" releases are posted in "+mention+".")
}

func later(s *discordgo.Session, i *discordgo.InteractionCreate, kind discordgo.InteractionResponseType) bool {
	data := &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}
	if kind == discordgo.InteractionResponseDeferredMessageUpdate {
		data = nil
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: kind, Data: data}); err != nil {
		log.Print(err)
		return false
	}
	return true
}

func show(s *discordgo.Session, i *discordgo.InteractionCreate, body []discordgo.MessageComponent) {
	if err := v2.Publish(s, i.Interaction, body, nil); err != nil {
		log.Print(err)
	}
}

func notice(accent int, title, text string) []discordgo.MessageComponent {
	return box(accent, line("## "+title), line(text))
}

func (f *Feed) search(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !later(s, i, discordgo.InteractionResponseDeferredChannelMessageWithSource) {
		return
	}
	query := strings.TrimSpace(i.ApplicationCommandData().Options[0].StringValue())
	found, total, err := f.mu.Search(query)
	if err != nil {
		log.Print(err)
		show(s, i, notice(failure, "MangaUpdates isn't answering", "Try again in a minute."))
		return
	}
	open := nsfw(s, i.ChannelID)
	var shown []series
	hidden := 0
	for _, item := range found {
		if item.adult() && !open {
			hidden++
		} else if len(shown) < 5 {
			shown = append(shown, item)
		}
	}
	if len(shown) == 0 {
		text := "Nothing matched “" + plain(query) + "”."
		if hidden > 0 {
			text += " Adult results are hidden outside NSFW channels."
		}
		show(s, i, notice(nano, "No results", text))
		return
	}
	show(s, i, results(query, shown, total, hidden))
}

func results(query string, shown []series, total, hidden int) []discordgo.MessageComponent {
	parts := []discordgo.MessageComponent{line("## Search results for “" + plain(query) + "”"), line(fmt.Sprintf("-# Top %d of %d matches · covers from MangaUpdates", len(shown), total))}
	var options []discordgo.SelectMenuOption
	for n, item := range shown {
		rating := "—"
		if item.Rating > 0 {
			rating = strconv.FormatFloat(item.Rating, 'f', 2, 64)
		}
		parts = append(parts, discordgo.Separator{})
		parts = append(parts, beside(item.Cover, item.Title, fmt.Sprintf("**%d. %s**", n+1, plain(item.Title)), "-# "+strings.TrimPrefix(item.Type+" · "+item.Year+" · ★ "+rating, " · "), "-# "+strings.Join(item.Genres[:min(3, len(item.Genres))], " · "))...)
		options = append(options, discordgo.SelectMenuOption{Label: strconv.Itoa(n+1) + ". " + clip(item.Title, 90), Value: strconv.FormatInt(item.ID, 10)})
	}
	parts = append(parts, discordgo.Separator{})
	if hidden > 0 {
		parts = append(parts, line(fmt.Sprintf("-# %d adult results are hidden here. Run this in an NSFW channel to see them.", hidden)))
	}
	parts = append(parts, discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{CustomID: "rel:pick", Placeholder: "Choose a series to follow…", Options: options}}})
	return box(nano, parts...)
}

func clip(text string, limit int) string {
	if r := []rune(text); len(r) > limit {
		return string(r[:limit-1]) + "…"
	}
	return text
}

func (f *Feed) component(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.MessageComponentData()
	parts := strings.Split(data.CustomID, ":")
	var id int64
	switch {
	case parts[1] == "pick" && len(data.Values) == 1:
		id, _ = strconv.ParseInt(data.Values[0], 10, 64)
	case len(parts) == 3:
		id, _ = strconv.ParseInt(parts[2], 10, 64)
	}
	if id == 0 || !later(s, i, discordgo.InteractionResponseDeferredMessageUpdate) {
		return
	}
	user := i.Member
	userID := ""
	if user != nil {
		userID = user.User.ID
	} else if i.User != nil {
		userID = i.User.ID
	}
	switch parts[1] {
	case "pick", "follow":
		show(s, i, f.follow(s, userID, id))
	case "unfollow":
		show(s, i, f.drop(userID, id))
	}
}

func (f *Feed) name(id int64) (series, bool) {
	info, err := f.mu.Series(id)
	if err != nil {
		log.Print(err)
		return series{ID: id, Title: "this series"}, false
	}
	return info, true
}

func (f *Feed) follow(s *discordgo.Session, userID string, id int64) []discordgo.MessageComponent {
	info, _ := f.name(id)
	if err := dm(s, userID, notice(success, "You're following "+plain(info.Title), "I'll DM you here when a new chapter shows up."), nil); err != nil {
		log.Printf("releases: dm %s: %v", userID, err)
		return box(failure, line("## I couldn't DM you"), line("Open your DMs for this server (Server settings → Privacy → Direct messages), then press Try again. You're not following "+plain(info.Title)+" yet."), buttons(button(discordgo.PrimaryButton, "Try again", fmt.Sprintf("rel:follow:%d", id))))
	}
	if err := f.store.follow(userID, id); err != nil {
		log.Print(err)
		return notice(failure, "Couldn't save that", "Try again in a moment.")
	}
	return box(success, append(f.titled(info, "## You're following "+plain(info.Title), "I'll DM you when a new chapter shows up on MangaUpdates. I just sent you a test DM."), buttons(unfollow(id)))...)
}

func (f *Feed) titled(info series, heading, text string) []discordgo.MessageComponent {
	return beside(info.Cover, info.Title, heading, "-# "+details(&info), text)
}

func (f *Feed) drop(userID string, id int64) []discordgo.MessageComponent {
	info, _ := f.name(id)
	if err := f.store.unfollow(userID, id); err != nil {
		log.Print(err)
		return notice(failure, "Couldn't save that", "Try again in a moment.")
	}
	return notice(nano, "Unfollowed "+plain(info.Title), "You won't get DMs for it anymore.")
}

func (f *Feed) latest(list []release, open bool) (release, *series, bool) {
	list = slices.Clone(list)
	slices.SortFunc(list, func(a, b release) int {
		if a.Time != b.Time {
			return int(b.Time - a.Time)
		}
		return a.Pos - b.Pos
	})
	for _, r := range list[:min(len(list), 8)] {
		info, err := f.mu.Series(r.SeriesID)
		if err != nil {
			log.Print(err)
			continue
		}
		if !info.adult() || open {
			return r, &info, true
		}
	}
	return release{}, nil, false
}

func (f *Feed) preview(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !later(s, i, discordgo.InteractionResponseDeferredChannelMessageWithSource) {
		return
	}
	list, err := f.mu.Releases()
	if err != nil {
		log.Print(err)
		show(s, i, notice(failure, "MangaUpdates isn't answering", "Try again in a minute."))
		return
	}
	r, info, found := f.latest(list, nsfw(s, i.ChannelID))
	if !found {
		show(s, i, notice(failure, "No release to show", "Try again in a minute."))
		return
	}
	body, jpg, err := alert(r, info, "Preview of the newest release, nothing was posted")
	if err != nil {
		log.Print(err)
		show(s, i, notice(failure, "Couldn't draw that", "Try again in a moment."))
		return
	}
	if err := v2.Publish(s, i.Interaction, body, []*discordgo.File{{Name: cardFile, ContentType: "image/jpeg", Reader: bytes.NewReader(jpg)}}); err != nil {
		log.Print(err)
	}
}
