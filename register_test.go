package main

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

type discord func(*http.Request) string

func (d discord) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(d(r))), Header: http.Header{}, Request: r}, nil
}

func TestRegister(t *testing.T) {
	const stored = `{"id":"9","application_id":"1","version":"5","type":1,"name":"rank","description":"Card","nsfw":false,"dm_permission":true,"default_member_permissions":"32","name_localizations":null,"contexts":[1,0],"integration_types":[0],"options":[{"type":6,"name":"user","description":"Who","required":true}]}`
	var live string
	var writes int
	s, err := discordgo.New("Bot test")
	if err != nil {
		t.Fatal(err)
	}
	s.Client = &http.Client{Transport: discord(func(r *http.Request) string {
		if r.Method == http.MethodPut {
			writes++
			return `[{"id":"10","name":"rank"}]`
		}
		return live
	})}

	var manage int64 = 32
	command := &discordgo.ApplicationCommand{
		Name:                     "rank",
		Description:              "Card",
		DefaultMemberPermissions: &manage,
		Contexts:                 &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild, discordgo.InteractionContextBotDM},
		IntegrationTypes:         &[]discordgo.ApplicationIntegrationType{discordgo.ApplicationIntegrationGuildInstall},
		Options:                  []*discordgo.ApplicationCommandOption{{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Who", Required: true}},
	}
	for name, test := range map[string]struct {
		live   string
		writes int
		id     string
	}{
		"same":                {"[" + stored + "]", 0, "9"},
		"new description":     {"[" + strings.Replace(stored, `"Card"`, `"Old"`, 1) + "]", 1, "10"},
		"option not required": {"[" + strings.Replace(stored, `,"required":true`, "", 1) + "]", 1, "10"},
		"open to everyone":    {"[" + strings.Replace(stored, `"default_member_permissions":"32",`, "", 1) + "]", 1, "10"},
		"nothing registered":  {"[]", 1, "10"},
		"one too many":        {"[" + stored + `,{"id":"11","name":"gone","type":1}]`, 1, "10"},
	} {
		live, writes = test.live, 0
		ids, err := register(s, "1", []*discordgo.ApplicationCommand{command})
		if err != nil || writes != test.writes || ids["rank"] != test.id {
			t.Errorf("%s: %d writes, %v, %v", name, writes, ids, err)
		}
	}
}
