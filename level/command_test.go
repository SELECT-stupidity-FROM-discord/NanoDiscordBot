package level

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
)

type fake func(*http.Request) (int, string)

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) {
	status, body := f(r)
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

func TestHandlers(t *testing.T) {
	var sent []string
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = fake(func(r *http.Request) (int, string) {
		if r.Host == "cdn.discordapp.com" {
			return http.StatusNotFound, ""
		}
		if r.Method == http.MethodGet {
			return http.StatusOK, `{"user":{"id":"7","username":"sora"}}`
		}
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(r.URL.Path, "/channels/6/") {
			sent = append(sent, r.Method+" "+r.URL.Path)
			return http.StatusForbidden, "{}"
		}
		sent = append(sent, r.Method+" "+r.URL.Path+" "+string(body))
		return http.StatusOK, "{}"
	})
	s, err := discordgo.New("Bot test")
	if err != nil {
		t.Fatal(err)
	}
	l := open(t)

	l.award("1", "7", 490, time.Now().Add(-time.Hour))
	var message discordgo.MessageCreate
	if err := json.Unmarshal([]byte(`{"type":0,"guild_id":"1","channel_id":"2","author":{"id":"7","username":"sora"},"member":{"nick":"Sora"}}`), &message); err != nil {
		t.Fatal(err)
	}
	l.OnMessage(s, &message)
	l.OnMessage(s, &message)
	if len(sent) != 1 || !strings.Contains(sent[0], "/channels/2/messages") || !strings.Contains(sent[0], "level-up.png") {
		t.Fatalf("sent %d, %.200v", len(sent), sent)
	}

	for user, want := range map[string][]string{"30": {"/channels/5/"}, "31": {"/channels/6/", "/channels/2/"}} {
		sent = nil
		l.Set("1", strings.Split(want[0], "/")[2])
		l.award("1", user, 490, time.Now().Add(-time.Hour))
		message.Author = &discordgo.User{ID: user}
		l.OnMessage(s, &message)
		if len(sent) != len(want) {
			t.Fatalf("sent %d, %.200v", len(sent), sent)
		}
		for n, path := range want {
			if !strings.Contains(sent[n], path) {
				t.Fatalf("post %d went elsewhere: %.100s", n, sent[n])
			}
		}
	}

	s.State.User = &discordgo.User{ID: "4"}
	guild := &discordgo.Guild{ID: "1", OwnerID: "4", Channels: []*discordgo.Channel{{ID: "2", GuildID: "1"}}, Members: []*discordgo.Member{{GuildID: "1", User: s.State.User}}}
	if err := s.State.GuildAdd(guild); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct{ data, want string }{
		{`{"name":"rank"}`, "rank.png"},
		{`{"name":"rank","options":[{"name":"user","type":6,"value":"8"}],"resolved":{"users":{"8":{"id":"8","username":"gone"}}}}`, "rank.png"},
		{`{"name":"rank","options":[{"name":"user","type":6,"value":"9"}],"resolved":{"users":{"9":{"id":"9","bot":true}},"members":{"9":{}}}}`, "Bots don't earn XP."},
		{`{"name":"leaderboard"}`, "leaderboard.png"},
		{`{"name":"level-channel","options":[{"name":"channel","type":7,"value":"2"}]}`, `posted in \u003c#2\u003e`},
		{`{"name":"level-channel","options":[{"name":"off","type":5,"value":true}]}`, "wherever they happen"},
	} {
		sent = nil
		var i discordgo.InteractionCreate
		if err := json.Unmarshal([]byte(`{"id":"3","token":"t","application_id":"4","type":2,"guild_id":"1","member":{"user":{"id":"7","username":"sora"}},"data":`+test.data+`}`), &i); err != nil {
			t.Fatal(err)
		}
		l.OnInteraction(s, &i)
		if len(sent) != 2 || !strings.Contains(sent[1], test.want) {
			t.Fatalf("%s: sent %d, %.300v", test.data, len(sent), sent)
		}
	}

	send := func(kind int, data string) string {
		sent = nil
		var i discordgo.InteractionCreate
		if err := json.Unmarshal([]byte(fmt.Sprintf(`{"id":"3","token":"t","application_id":"4","type":%d,"guild_id":"1","member":{"user":{"id":"7","username":"sora"}},"data":%s}`, kind, data)), &i); err != nil {
			t.Fatal(err)
		}
		l.OnInteraction(s, &i)
		return strings.Join(sent, "\n")
	}
	out := func() bool {
		is, err := l.optedOut("7")
		if err != nil {
			t.Fatal(err)
		}
		return is
	}
	already := func(enabled, want string) {
		was := out()
		got := send(2, `{"name":"leveling","options":[{"name":"enabled","type":5,"value":`+enabled+`}]}`)
		if !strings.Contains(got, want) || strings.Contains(got, "leveling:") || out() != was {
			t.Fatalf("enabled %s: %s", enabled, got)
		}
	}
	already("true", "already on")
	for _, step := range []struct {
		enabled, style, id string
		before, after      bool
	}{{"false", `"style":4`, "leveling:off", false, true}, {"true", `"style":3`, "leveling:on", true, false}} {
		got := send(2, `{"name":"leveling","options":[{"name":"enabled","type":5,"value":`+step.enabled+`}]}`)
		if !strings.Contains(got, step.style) || !strings.Contains(got, step.id) || !strings.Contains(got, `"flags":64`) || !strings.Contains(got, `"embeds":[{`) || out() != step.before {
			t.Fatalf("asking changed something or looks wrong: %s", got)
		}
		got = send(3, `{"custom_id":"`+step.id+`","component_type":2}`)
		if !strings.Contains(got, `"components":[]`) || out() != step.after {
			t.Fatalf("pressing %s: %s", step.id, got)
		}
		if step.after {
			already("false", "already off")
		}
	}
	if got := send(3, `{"custom_id":"help:home","component_type":2}`); got != "" {
		t.Fatalf("answered another feature's button: %s", got)
	}
}
