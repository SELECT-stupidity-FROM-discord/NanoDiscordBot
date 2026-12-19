package catalogue

import (
	"log"
	"strconv"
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

func (c category) choice() (id, name string, nsfw bool) {
	return strconv.FormatInt(c.ID, 10), c.Name, c.NSFW
}

func (l *Link) suggestCategories(s *discordgo.Session, i *discordgo.InteractionCreate) {
	user, _ := caller(i)
	list, err := l.categories(user)
	suggest(s, i, choices(list, typed(i), err, "No matching category"))
}

// Applies the category option. An NSFW category always counts as asking for NSFW.
func (l *Link) narrow(s *discordgo.Session, i *discordgo.InteractionCreate, userID string) (category, bool) {
	pick := word(i, "category")
	if pick == "" {
		return category{ID: everything}, true
	}
	list, err := l.categories(userID)
	if err != nil {
		log.Print(err)
		whisper(s, i, "❌ Couldn't read your categories. Try again, and restart NanoYomi if it keeps happening.")
		return category{}, false
	}
	found, ok := match(list, pick)
	if !ok {
		whisper(s, i, "You don't have that category. Pick one from the suggestions.")
	}
	return found, ok
}
