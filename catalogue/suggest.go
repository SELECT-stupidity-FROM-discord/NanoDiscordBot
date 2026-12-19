package catalogue

import (
	"strings"

	"github.com/bwmarrin/discordgo"
)

type named interface {
	choice() (id, name string, nsfw bool)
}

func typed(i *discordgo.InteractionCreate) string {
	for _, o := range i.ApplicationCommandData().Options {
		if o.Focused {
			return o.StringValue()
		}
	}
	return ""
}

func suggest(s *discordgo.Session, i *discordgo.InteractionCreate, offered []*discordgo.ApplicationCommandOptionChoice) {
	respond(s, i, discordgo.InteractionApplicationCommandAutocompleteResult, &discordgo.InteractionResponseData{Choices: offered})
}

func choices[T named](list []T, typed string, err error, none string) []*discordgo.ApplicationCommandOptionChoice {
	var out []*discordgo.ApplicationCommandOptionChoice
	for _, entry := range list {
		id, name, nsfw := entry.choice()
		if len(out) == 25 || !strings.Contains(strings.ToLower(name), strings.ToLower(typed)) {
			continue
		}
		label := clip(name, 90)
		if nsfw {
			label += " (NSFW)"
		}
		out = append(out, &discordgo.ApplicationCommandOptionChoice{Name: label, Value: "#" + id})
	}
	if len(out) > 0 {
		return out
	}
	if err != nil {
		none = "NanoYomi isn't connected"
	}
	return []*discordgo.ApplicationCommandOptionChoice{{Name: none, Value: "#none"}}
}

// A picked suggestion arrives as "#id", anything typed by hand as a name.
func match[T named](list []T, pick string) (T, bool) {
	for _, entry := range list {
		if id, name, _ := entry.choice(); pick == "#"+id || strings.EqualFold(pick, name) {
			return entry, true
		}
	}
	var none T
	return none, false
}

func clip(s string, limit int) string {
	if r := []rune(s); len(r) > limit {
		return strings.TrimSpace(string(r[:limit-1])) + "…"
	}
	return s
}
