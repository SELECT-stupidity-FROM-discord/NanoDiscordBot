package catalogue

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/gorilla/websocket"
)

type transport func(*http.Request) (*http.Response, error)

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) { return t(r) }

type rig struct {
	link *Link
	s    *discordgo.Session
	sent []string
	news []chapter
	asks atomic.Int32
}

// A bot with a fake Discord that records what it is sent, and fake NanoYomis for users 7 and 8.
func newRig(t *testing.T) *rig {
	db, err := sql.Open("sqlite", t.TempDir()+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	l, err := New(db, "app", "secret", "https://example.test")
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{link: l, news: []chapter{{ID: "a 1", Title: "Bad Business", Chapter: "Ch. 1"}}}
	r.s, _ = discordgo.New("Bot x")
	r.s.Client = &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		var body []byte
		if req.Body != nil {
			body, _ = io.ReadAll(req.Body)
		}
		r.sent = append(r.sent, req.Method+" "+req.URL.Path+" "+string(body))
		status, answer := 200, `{"id":"dm"}`
		if req.Method == "GET" {
			status, answer = 403, `{}`
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(answer)), Header: http.Header{}, Request: req}, nil
	})}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		l.Hub.serve(w, req, req.URL.Query().Get("user"))
	}))
	t.Cleanup(server.Close)
	for _, user := range []string{"7", "8"} {
		app, _, err := websocket.DefaultDialer.DialContext(context.Background(), "ws"+strings.TrimPrefix(server.URL, "http")+"?user="+user, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { app.Close() })
		go func() {
			for {
				var ask request
				if app.ReadJSON(&ask) != nil {
					return
				}
				r.asks.Add(1)
				got := reply{ID: ask.ID}
				switch ask.Kind {
				case "categories":
					got.Categories = []category{{ID: 3, Name: "Adult", NSFW: true}}
				case "titles":
					got.Titles = []title{{Key: "k1", Title: "Bad Business"}, {Key: "k" + user, Title: "Only " + user}}
					if ask.NSFW {
						got.Titles = append(got.Titles, title{Key: "k2", Title: "Secret", NSFW: true})
					}
				case "series", "random":
					got.Series = &series{Key: "k1", Title: "Bad Business", Source: "Comix", Status: "Ongoing", Description: "A story.", Genres: []string{"Drama"}, Chapters: 12, Unread: 2, Latest: "Ch. 12", At: "Ch. 10", Cover: []byte("jpg")}
				case "stats":
					got.Stats = &tally{Series: 3, Read: 40, Categories: []count{{"Reading", 2}}, Sources: []count{{"Comix", 3}}}
				case "fresh":
					got.Fresh = r.news
				default:
					got.Total, got.Pages, got.Items = 1, 1, []item{{Key: "k1", Title: "Bad Business", Source: "Comix", Note: "Ch. 2"}}
				}
				if app.WriteJSON(got) != nil {
					return
				}
			}
		}()
		for !l.Hub.Online(user) {
			time.Sleep(time.Millisecond)
		}
	}
	return r
}

// Runs one interaction from user in a DM and returns everything sent to Discord for it.
func (r *rig) do(t *testing.T, user string, kind int, data string, tagged bool) string {
	raw := []byte(`{"id":"99","application_id":"app","token":"tok","channel_id":"5","type":` + string(rune('0'+kind)) + `,"data":` + data + `,"user":{"id":"` + user + `","username":"reader` + user + `"},"message":{"id":"` + snowflake(time.Now()) + `"}}`)
	var i discordgo.InteractionCreate
	if err := i.UnmarshalJSON(raw); err != nil {
		t.Fatal(err)
	}
	r.sent = nil
	r.link.handle(r.s, &i, tagged)
	return strings.NewReplacer(`\u003c`, "<", `\u003e`, ">").Replace(strings.Join(r.sent, "\n"))
}

func snowflake(at time.Time) string {
	return strconv.FormatInt((at.UnixMilli()-1420070400000)<<22, 10)
}

func wants(t *testing.T, what, got string, substrings ...string) {
	t.Helper()
	for _, s := range substrings {
		if !strings.Contains(got, s) {
			t.Errorf("%s: missing %q in %s", what, s, got)
		}
	}
}

const private = `"flags":64`

func TestEveryCommand(t *testing.T) {
	r := newRig(t)
	run := func(name, options string, tagged bool) string {
		return r.do(t, "7", 2, `{"name":"`+name+`","options":[`+options+`]}`, tagged)
	}
	yes := `{"name":"nsfw","type":5,"value":true}`
	adultTitle := `{"name":"title","type":3,"value":"#k2"}`
	for name, expect := range map[string]string{
		"catalogue": "reader7's library", "reading": "What reader7 is reading", "updates": "New chapters for reader7", "history": "reader7's reading history",
		"random": "A random pick for reader7", "stats": "reader7's library in numbers",
	} {
		got := run(name, "", false)
		wants(t, name, got, `"type":5`, "PATCH", expect, "attachment://")
		if strings.Contains(got, private) != (name == "history") {
			t.Errorf("%s: wrong visibility: %s", name, got)
		}
		wants(t, name+" nsfw", run(name, yes, false), private)
	}
	if got := run("history", `{"name":"share","type":5,"value":true}`, false); strings.Contains(got, private) {
		t.Error("shared history stayed private", got)
	}
	wants(t, "nsfw category", run("random", `{"name":"category","type":3,"value":"#3"}`, false), private, "rnd:7:true:3:k1:again")

	wants(t, "series", run("series", `{"name":"title","type":3,"value":"bad business"}`, false), "reader7's library", `"url":"attachment://series.jpg"`, `"description":"Bad Business"`, "A story.")
	if got := run("series", `{"name":"title","type":3,"value":"#k1"}`, false); strings.Contains(got, `"type":11`) {
		t.Error("cover is a cropped thumbnail", got)
	}
	recommend := run("recommend", `{"name":"title","type":3,"value":"#k1"}`, false)
	wants(t, "recommend", recommend, "reader7 recommends")
	wants(t, "adult series", run("series", adultTitle, false), private)
	if got := run("series", adultTitle, true); strings.Contains(got, private) {
		t.Error("private in an NSFW channel", got)
	}
	wants(t, "unknown series", run("series", `{"name":"title","type":3,"value":"nope"}`, false), "isn't in your library")

	typing := func(name, option string) string {
		return r.do(t, "7", 4, `{"name":"`+name+`","options":[{"name":"`+option+`","type":3,"value":"","focused":true}]}`, false)
	}
	wants(t, "title suggestions", typing("series", "title"), "#k1", "Secret (NSFW)")
	wants(t, "category suggestions", typing("random", "category"), "#3", "Adult (NSFW)")

	press := func(user, id string) string {
		return r.do(t, user, 3, `{"custom_id":"`+id+`","component_type":2}`, false)
	}
	wants(t, "page", press("7", "cat:7:false:-1:99:first:0:reading"), `"type":6`, "What reader7 is reading")
	wants(t, "dropdown", press("7", "cat:7:false:-1:99:first:0:reading"), `"type":3`, `"value":"k1"`, "cat:7:false:-1:99:pick:0:reading")
	choose := func(user string) string {
		return r.do(t, user, 3, `{"custom_id":"cat:7:false:-1:99:pick:0:reading","component_type":3,"values":["k1"]}`, false)
	}
	wants(t, "picked", choose("7"), `"type":6`, "What reader7 is reading", "attachment://series.jpg", "A story.", "cat:7:false:-1:99:back:0:reading")
	before := r.asks.Load()
	wants(t, "picked again", choose("7"), "attachment://series.jpg", "A story.")
	wants(t, "back", press("7", "cat:7:false:-1:99:back:0:reading"), "attachment://catalogue.jpg", `"value":"k1"`)
	if r.asks.Load() != before {
		t.Error("asked NanoYomi again for what was already drawn")
	}
	wants(t, "not yours to pick", choose("8"), "someone else's")
	wants(t, "not yours", press("8", "cat:7:false:-1:99:first:0:reading"), "someone else's")
	wants(t, "reroll", press("7", "rnd:7:false:-1:k1:again"), `"type":6`, "A random pick")
	wants(t, "reroll by another", press("8", "rnd:7:false:-1:k1:again"), "someone else's")

	invite := run("compare", `{"name":"user","type":6,"value":"8"}`, false)
	wants(t, "invite", invite, "<@7> wants to see", "cmp:7:8:yes", `"users":["8"]`)
	if strings.Contains(invite, "PATCH") || strings.Contains(invite, "in common") {
		t.Error("compared before being accepted", invite)
	}
	wants(t, "accept own", press("7", "cmp:7:8:yes"), "Waiting for")
	wants(t, "outsider", press("9", "cmp:7:8:yes"), "two other people")
	wants(t, "decline", press("8", "cmp:7:8:no"), "Comparison declined")
	accepted := press("8", "cmp:7:8:yes")
	wants(t, "accept", accepted, "1 series in common", "attachment://catalogue.jpg")
	if strings.Contains(accepted, "Only 8") || strings.Contains(accepted, "Only 7") {
		t.Error("showed a series only one of them has", accepted)
	}
}

func TestPings(t *testing.T) {
	r := newRig(t)
	got := r.do(t, "7", 2, `{"name":"pings","options":[{"name":"enabled","type":5,"value":true}]}`, false)
	wants(t, "on", got, "/users/@me/channels", "/channels/dm/messages", "I sent you a DM")

	var dms []string
	send := func(_, message string) error { dms = append(dms, message); return nil }
	if err := r.link.look(send); err != nil || len(dms) != 0 {
		t.Fatal("pinged what was already there", err, dms)
	}
	r.news = append(r.news, chapter{ID: "a 2", Title: "Bad Business", Chapter: "Ch. 2"})
	for range 2 {
		if err := r.link.look(send); err != nil {
			t.Fatal(err)
		}
	}
	if len(dms) != 1 || !strings.Contains(dms[0], "Ch. 2") || strings.Contains(dms[0], "Ch. 1") {
		t.Fatal(dms)
	}

	r.do(t, "7", 2, `{"name":"pings","options":[{"name":"enabled","type":5,"value":false}]}`, false)
	r.news = append(r.news, chapter{ID: "a 3", Title: "Bad Business", Chapter: "Ch. 3"})
	if err := r.link.look(send); err != nil || len(dms) != 1 {
		t.Fatal("pinged after being turned off", err, dms)
	}
}
