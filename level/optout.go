package level

import (
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const (
	choice = "leveling:"
	green  = 0x248046
	danger = 0xda373c
)

func panel(colour int, title, text string) []*discordgo.MessageEmbed {
	return []*discordgo.MessageEmbed{{Title: title, Description: text, Color: colour}}
}

func (l *Levels) ask(s *discordgo.Session, i *discordgo.InteractionCreate) {
	embed := panel(green, "Turning leveling on", "The bot will collect your user ID, the ID of each server you chat in, your message count, your XP and when you last earned XP. It does not store what you write.\nBy pressing **I agree** you accept this.")
	button := discordgo.Button{Style: discordgo.SuccessButton, Label: "I agree", CustomID: choice + "on"}
	enabled := i.ApplicationCommandData().Options[0].BoolValue()
	if !enabled {
		embed = panel(danger, "Turning leveling off", "This deletes your XP, level and message count in every server. **We cannot recover them.**\nOnly your user ID is kept, so you aren't counted again.")
		button = discordgo.Button{Style: discordgo.DangerButton, Label: "Delete my data", CustomID: choice + "off"}
	}
	components := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{button}}}
	out, err := l.optedOut(i.Member.User.ID)
	switch {
	case err != nil:
		log.Print(err)
		embed, components = panel(danger, "Leveling", "❌ Something went wrong."), nil
	case enabled && !out:
		embed, components = panel(green, "Leveling", "Leveling is already on for you."), nil
	case !enabled && out:
		embed, components = panel(danger, "Leveling", "Leveling is already off for you."), nil
	}
	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseChannelMessageWithSource, Data: &discordgo.InteractionResponseData{
		Embeds:     embed,
		Flags:      discordgo.MessageFlagsEphemeral,
		Components: components,
	}})
	if err != nil {
		log.Print(err)
	}
}

func (l *Levels) confirm(s *discordgo.Session, i *discordgo.InteractionCreate) {
	answer, ours := strings.CutPrefix(i.MessageComponentData().CustomID, choice)
	if !ours {
		return
	}
	colour := green
	if answer != "on" {
		colour = danger
	}
	reply, err := l.opt(i.Member.User.ID, answer == "on")
	if err != nil {
		log.Print(err)
		reply = "❌ Something went wrong."
	}
	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseUpdateMessage, Data: &discordgo.InteractionResponseData{
		Embeds:     panel(colour, "Leveling", reply),
		Components: []discordgo.MessageComponent{},
	}})
	if err != nil {
		log.Print(err)
	}
}

func (l *Levels) opt(userID string, enabled bool) (string, error) {
	if enabled {
		_, err := l.db.Exec(`DELETE FROM optouts WHERE user_id = ?`, userID)
		return "✅ Leveling is on for you.", err
	}
	if _, err := l.db.Exec(`INSERT OR IGNORE INTO optouts VALUES (?)`, userID); err != nil {
		return "", err
	}
	_, err := l.db.Exec(`DELETE FROM levels WHERE user_id = ?`, userID)
	return "✅ Deleted. Your XP, level and message count are gone from every server.\n`/leveling enabled:True` brings you back, starting from zero.", err
}

func (l *Levels) optedOut(userID string) (out bool, err error) {
	err = l.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM optouts WHERE user_id = ?)`, userID).Scan(&out)
	return out, err
}
