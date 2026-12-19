package level

import (
	"encoding/json"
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

	for _, test := range []struct{ data, want string }{
		{`{"name":"rank"}`, "rank.png"},
		{`{"name":"rank","options":[{"name":"user","type":6,"value":"8"}],"resolved":{"users":{"8":{"id":"8","username":"gone"}}}}`, "rank.png"},
		{`{"name":"rank","options":[{"name":"user","type":6,"value":"9"}],"resolved":{"users":{"9":{"id":"9","bot":true}},"members":{"9":{}}}}`, "Bots don't earn XP."},
		{`{"name":"leaderboard"}`, "leaderboard.png"},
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
}
