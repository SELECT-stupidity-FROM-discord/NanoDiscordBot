package steal

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var slotKinds = []string{"emoji", "animated emoji", "sticker"}

func room(s *discordgo.Session, guildID string) map[string]int {
	guild, err := s.Guild(guildID)
	if err != nil {
		log.Print(err)
		return nil
	}
	tier := min(int(guild.PremiumTier), 3)
	emojis, stickers := []int{50, 100, 150, 250}[tier], []int{5, 15, 30, 60}[tier]
	if slices.Contains(guild.Features, "MORE_EMOJI") {
		emojis = max(emojis, 200)
	}
	if slices.Contains(guild.Features, "MORE_STICKERS") {
		stickers = 60
	}
	free := map[string]int{"emoji": emojis, "animated emoji": emojis, "sticker": stickers - len(guild.Stickers)}
	for _, e := range guild.Emojis {
		switch {
		case e.Managed:
		case e.Animated:
			free["animated emoji"]--
		default:
			free["emoji"]--
		}
	}
	return free
}

func fitting(queue []job, free map[string]int) int {
	if free == nil {
		return len(queue)
	}
	taken, total := map[string]int{}, 0
	for _, next := range queue {
		if taken[next.slot] < free[next.slot] {
			taken[next.slot]++
			total++
		}
	}
	return total
}

func ignored(skipped map[string][]string) []string {
	var notes []string
	for _, slot := range slotKinds {
		if names := skipped[slot]; len(names) > 0 {
			notes = append(notes, fmt.Sprintf("⏭️ Ignored %d, no free %s slots: `%s`", len(names), slot, strings.Join(names, "`, `")))
		}
	}
	return notes
}
