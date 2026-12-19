package catalogue

import (
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const everything = -1

// Discord gives an autocomplete three seconds.
const quickly = 2 * time.Second

type category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	NSFW bool   `json:"nsfw"`
}

func (l *Link) categories(userID string) ([]category, error) {
	got, err := l.Hub.ask(userID, request{Kind: "categories", Category: everything}, quickly)
	return got.Categories, err
}

func (l *Link) suggest(s *discordgo.Session, i *discordgo.InteractionCreate) {
	var typed string
	for _, o := range i.ApplicationCommandData().Options {
		if o.Focused {
			typed = o.StringValue()
		}
	}
	user, _ := caller(i)
	list, err := l.categories(user)
	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionApplicationCommandAutocompleteResult,
		Data: &discordgo.InteractionResponseData{Choices: choices(list, typed, err)},
	})
	if err != nil {
		log.Print(err)
	}
}

func choices(list []category, typed string, err error) []*discordgo.ApplicationCommandOptionChoice {
	var out []*discordgo.ApplicationCommandOptionChoice
	for _, c := range list {
		if len(out) == 25 || !strings.Contains(strings.ToLower(c.Name), strings.ToLower(typed)) {
			continue
		}
		name := []rune(c.Name)
		label := string(name[:min(len(name), 90)])
		if c.NSFW {
			label += " (NSFW)"
		}
		out = append(out, &discordgo.ApplicationCommandOptionChoice{Name: label, Value: "#" + strconv.FormatInt(c.ID, 10)})
	}
	if len(out) > 0 {
		return out
	}
	note := "No matching category"
	if err != nil {
		note = "NanoYomi isn't connected"
	}
	return []*discordgo.ApplicationCommandOptionChoice{{Name: note, Value: "#none"}}
}

// A picked suggestion arrives as "#id", anything typed by hand as a name.
func match(list []category, pick string) (category, bool) {
	for _, c := range list {
		if pick == "#"+strconv.FormatInt(c.ID, 10) || strings.EqualFold(pick, c.Name) {
			return c, true
		}
	}
	return category{}, false
}
