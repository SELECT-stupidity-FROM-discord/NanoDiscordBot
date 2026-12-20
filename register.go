package main

import (
	"encoding/json"
	"log"
	"slices"

	"github.com/bwmarrin/discordgo"
)

func register(s *discordgo.Session, appID string, commands []*discordgo.ApplicationCommand) (map[string]string, error) {
	live, err := s.ApplicationCommands(appID, "")
	if err != nil {
		return nil, err
	}
	if names := changed(commands, live); len(names) > 0 || len(commands) != len(live) {
		if live, err = s.ApplicationCommandBulkOverwrite(appID, "", commands); err != nil {
			return nil, err
		}
		log.Printf("registered %d commands, new or changed: %v", len(live), names)
	}
	ids := map[string]string{}
	for _, command := range live {
		ids[command.Name] = command.ID
	}
	return ids, nil
}

func changed(commands, live []*discordgo.ApplicationCommand) (names []string) {
	known := map[string]bool{}
	for _, command := range live {
		known[shape(*command)] = true
	}
	for _, command := range commands {
		if !known[shape(*command)] {
			names = append(names, command.Name)
		}
	}
	return names
}

func shape(c discordgo.ApplicationCommand) string {
	c.ID, c.ApplicationID, c.GuildID, c.Version = "", "", "", ""
	c.DefaultPermission, c.DMPermission = nil, nil
	if c.Type == 0 {
		c.Type = discordgo.ChatApplicationCommand
	}
	data, err := json.Marshal(c)
	if err != nil {
		log.Print(err)
	}
	var fields any
	if err := json.Unmarshal(data, &fields); err != nil {
		log.Print(err)
	}
	data, err = json.Marshal(prune(fields))
	if err != nil {
		log.Print(err)
	}
	return string(data)
}

func prune(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, field := range v {
			if field = prune(field); field == nil || field == false || field == "" {
				delete(v, key)
			} else {
				v[key] = field
			}
		}
	case []any:
		if len(v) == 0 {
			return nil
		}
		for i := range v {
			v[i] = prune(v[i])
		}
		if _, numbers := v[0].(float64); numbers {
			slices.SortFunc(v, func(a, b any) int { return int(a.(float64) - b.(float64)) })
		}
	}
	return value
}
