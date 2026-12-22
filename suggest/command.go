package suggest

import (
	"database/sql"
	"errors"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const (
	general = "General"
	limit   = 3500
	accent  = 0xff4a2b
)

var statuses = []struct{ name, mark string }{{"To do", "⬜"}, {"In progress", "🟨"}, {"Done", "✅"}, {"Dropped", "✖️"}}

func status(required bool, description string) *discordgo.ApplicationCommandOption {
	option := &discordgo.ApplicationCommandOption{Type: discordgo.ApplicationCommandOptionInteger, Name: "status", Description: description, Required: required}
	for n, s := range statuses {
		option.Choices = append(option.Choices, &discordgo.ApplicationCommandOptionChoice{Name: s.name, Value: n})
	}
	return option
}

func which() *discordgo.ApplicationCommandOption {
	return &discordgo.ApplicationCommandOption{Type: discordgo.ApplicationCommandOptionString, Name: "item", Description: "Which one", Required: true, Autocomplete: true}
}

func category(description string) *discordgo.ApplicationCommandOption {
	return &discordgo.ApplicationCommandOption{Type: discordgo.ApplicationCommandOptionString, Name: "category", Description: description, Autocomplete: true, MaxLength: 40}
}

var Command = &discordgo.ApplicationCommand{
	Name:        "suggest",
	Description: "Keep a list of suggestions to remember",
	Options: []*discordgo.ApplicationCommandOption{
		{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "add", Description: "Save a suggestion", Options: []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionString, Name: "text", Description: "What to remember", Required: true, MaxLength: 300},
			category("Pick one or type a new one, General by default"),
		}},
		{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "list", Description: "Show your suggestions", Options: []*discordgo.ApplicationCommandOption{category("Only this category"), status(false, "Only this status")}},
		{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "status", Description: "Mark a suggestion", Options: []*discordgo.ApplicationCommandOption{which(), status(true, "Its new status")}},
		{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "remove", Description: "Delete a suggestion", Options: []*discordgo.ApplicationCommandOption{which()}},
	},
}

func (s *Store) OnInteraction(session *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand && i.Type != discordgo.InteractionApplicationCommandAutocomplete {
		return
	}
	data := i.ApplicationCommandData()
	if data.Name != Command.Name {
		return
	}
	user := i.User
	if i.Member != nil {
		user = i.Member.User
	}
	response := &discordgo.InteractionResponse{Type: discordgo.InteractionResponseChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral | discordgo.MessageFlagsIsComponentsV2, AllowedMentions: &discordgo.MessageAllowedMentions{}}}
	if i.Type == discordgo.InteractionApplicationCommandAutocomplete {
		response.Type = discordgo.InteractionApplicationCommandAutocompleteResult
		response.Data = &discordgo.InteractionResponseData{Choices: s.choices(user.ID, data.Options[0])}
	} else {
		response.Data.Components = card(s.run(user.ID, data.Options[0]))
	}
	if err := session.InteractionRespond(i.Interaction, response); err != nil {
		log.Print(err)
	}
}

func card(content string) []discordgo.MessageComponent {
	color := accent
	return []discordgo.MessageComponent{discordgo.Container{AccentColor: &color, Components: []discordgo.MessageComponent{discordgo.TextDisplay{Content: content}}}}
}

func values(sub *discordgo.ApplicationCommandInteractionDataOption) map[string]string {
	found := map[string]string{}
	for _, option := range sub.Options {
		if option.Type == discordgo.ApplicationCommandOptionInteger {
			found[option.Name] = strconv.FormatInt(option.IntValue(), 10)
			continue
		}
		found[option.Name] = strings.Join(strings.Fields(option.StringValue()), " ")
	}
	return found
}

func (s *Store) run(userID string, sub *discordgo.ApplicationCommandInteractionDataOption) string {
	given := values(sub)
	state, chosen := -1, given["status"] != ""
	if chosen {
		state, _ = strconv.Atoi(given["status"])
	}
	if state >= len(statuses) || chosen && state < 0 {
		return "❌ That isn't a status."
	}
	var reply, text string
	var err error
	switch sub.Name {
	case "add":
		reply, err = s.save(userID, given["category"], given["text"])
	case "list":
		var items []item
		if items, err = s.list(userID, s.known(userID, given["category"]), state); err == nil {
			reply = render(items, given["category"] != "" || chosen)
		}
	case "status", "remove":
		id, _ := strconv.ParseInt(given["item"], 10, 64)
		if sub.Name == "remove" {
			text, err = s.remove(userID, id)
			reply = "Removed: " + text
		} else if !chosen {
			return "❌ Choose a status."
		} else {
			text, err = s.mark(userID, id, state)
			reply = statuses[state].mark + " " + statuses[state].name + ": " + text
		}
		if errors.Is(err, sql.ErrNoRows) {
			return "❌ Pick one from the list that appears as you type."
		}
	}
	if err != nil {
		log.Print(err)
		return "❌ Couldn't do that, try again."
	}
	return reply
}

func (s *Store) known(userID, name string) string {
	items, err := s.list(userID, "", -1)
	if err != nil {
		log.Print(err)
	}
	for _, it := range items {
		if strings.EqualFold(it.category, name) {
			return it.category
		}
	}
	return name
}

func (s *Store) save(userID, name, text string) (string, error) {
	if text == "" {
		return "❌ Write something to save.", nil
	}
	if name == "" {
		name = general
	}
	name = s.known(userID, name)
	return "✅ Saved under **" + name + "**: " + text, s.add(userID, name, text)
}

func render(items []item, filtered bool) string {
	if len(items) == 0 {
		if filtered {
			return "Nothing matches that filter."
		}
		return "Nothing saved. Add one with `/suggest add`."
	}
	var out strings.Builder
	current := ""
	for n, it := range items {
		line := statuses[it.status].mark + " " + it.text + "\n"
		if it.category != current {
			line = "### " + it.category + "\n" + line
		}
		if len([]rune(out.String()+line)) > limit {
			out.WriteString("…and " + strconv.Itoa(len(items)-n) + " more. Filter by category or status to see them.")
			break
		}
		current = it.category
		out.WriteString(line)
	}
	return out.String()
}

func (s *Store) choices(userID string, sub *discordgo.ApplicationCommandInteractionDataOption) []*discordgo.ApplicationCommandOptionChoice {
	items, err := s.list(userID, "", -1)
	if err != nil {
		log.Print(err)
	}
	typed, wantItem := "", false
	for _, option := range sub.Options {
		if option.Focused {
			typed, wantItem = strings.ToLower(option.StringValue()), option.Name == "item"
		}
	}
	offered := []*discordgo.ApplicationCommandOptionChoice{}
	var seen []string
	for _, it := range items {
		label, value := it.category, it.category
		if wantItem {
			label, value = statuses[it.status].mark+" "+it.category+" · "+it.text, strconv.FormatInt(it.id, 10)
		}
		if !strings.Contains(strings.ToLower(label), typed) || slices.Contains(seen, value) {
			continue
		}
		if r := []rune(label); len(r) > 100 {
			label = string(r[:99]) + "…"
		}
		seen = append(seen, value)
		if offered = append(offered, &discordgo.ApplicationCommandOptionChoice{Name: label, Value: value}); len(offered) == 25 {
			break
		}
	}
	return offered
}
