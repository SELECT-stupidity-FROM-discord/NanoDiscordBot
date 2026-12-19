package catalogue

import (
	"strings"

	"github.com/bwmarrin/discordgo"
)

var (
	categoryOption = &discordgo.ApplicationCommandOption{
		Type: discordgo.ApplicationCommandOptionString, Name: "category",
		Description: "Only one of your categories", Autocomplete: true, MaxLength: 100,
	}
	titleOption = &discordgo.ApplicationCommandOption{
		Type: discordgo.ApplicationCommandOptionString, Name: "title",
		Description: "A series in your library", Required: true, Autocomplete: true, MaxLength: 100,
	}
	nsfwOption = &discordgo.ApplicationCommandOption{
		Type: discordgo.ApplicationCommandOptionBoolean, Name: "nsfw",
		Description: "Include NSFW series. Only you see them outside NSFW channels",
	}
	shareOption = &discordgo.ApplicationCommandOption{
		Type: discordgo.ApplicationCommandOptionBoolean, Name: "share",
		Description: "Let everyone here see it",
	}
	userOption = &discordgo.ApplicationCommandOption{
		Type: discordgo.ApplicationCommandOptionUser, Name: "user",
		Description: "Who to compare with. They have to agree", Required: true,
	}
	enabledOption = &discordgo.ApplicationCommandOption{
		Type: discordgo.ApplicationCommandOptionBoolean, Name: "enabled",
		Description: "Turn the pings on or off", Required: true,
	}
)

var Commands = []*discordgo.ApplicationCommand{
	everywhere("catalogue", "Browse your NanoYomi library", categoryOption, nsfwOption),
	everywhere("reading", "What you're partway through", nsfwOption),
	everywhere("updates", "Series with new chapters", nsfwOption),
	everywhere("history", "What you read last, only for you unless you share it", shareOption, nsfwOption),
	everywhere("series", "One series from your library", titleOption),
	everywhere("recommend", "Recommend a series from your library", titleOption),
	everywhere("random", "A series with chapters left to read", categoryOption, nsfwOption),
	everywhere("stats", "Your library in numbers", nsfwOption),
	everywhere("compare", "See which series you and someone else both have", userOption),
	everywhere("pings", "Get a DM when something you're reading updates", enabledOption, nsfwOption),
}

func everywhere(name, description string, options ...*discordgo.ApplicationCommandOption) *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        name,
		Description: description,
		Options:     options,
		IntegrationTypes: &[]discordgo.ApplicationIntegrationType{
			discordgo.ApplicationIntegrationGuildInstall, discordgo.ApplicationIntegrationUserInstall,
		},
		Contexts: &[]discordgo.InteractionContextType{
			discordgo.InteractionContextGuild, discordgo.InteractionContextBotDM, discordgo.InteractionContextPrivateChannel,
		},
	}
}

func (l *Link) handle(s *discordgo.Session, i *discordgo.InteractionCreate, marked bool) {
	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		switch i.ApplicationCommandData().Name {
		case "catalogue", "reading", "updates", "history":
			l.open(s, i, marked)
		case "series", "recommend":
			l.about(s, i, marked)
		case "random":
			l.random(s, i, marked)
		case "stats":
			l.stats(s, i, marked)
		case "compare":
			l.offer(s, i)
		case "pings":
			l.pings(s, i)
		}
	case discordgo.InteractionApplicationCommandAutocomplete:
		switch i.ApplicationCommandData().Name {
		case "catalogue", "random":
			l.suggestCategories(s, i)
		case "series", "recommend":
			l.suggestTitles(s, i)
		}
	case discordgo.InteractionMessageComponent:
		switch kind, _, _ := strings.Cut(i.MessageComponentData().CustomID, ":"); kind {
		case "cat":
			l.turn(s, i, marked)
		case "rnd":
			l.reroll(s, i, marked)
		case "cmp":
			l.answer(s, i)
		}
	}
}
