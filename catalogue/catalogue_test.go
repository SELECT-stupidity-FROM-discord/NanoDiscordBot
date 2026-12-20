package catalogue

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"image"
	"image/draw"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	"github.com/bwmarrin/discordgo"
	"github.com/gorilla/websocket"
	_ "modernc.org/sqlite"
)

func TestSignInConnectAndAsk(t *testing.T) {
	db, err := sql.Open("sqlite", t.TempDir()+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	discord := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/oauth2/token" {
			w.Write([]byte(`{"access_token":"a"}`))
			return
		}
		w.Write([]byte(`{"id":"42","username":"sora"}`))
	}))
	defer discord.Close()
	l, err := New(db, "app", "secret", "https://example.test")
	if err != nil {
		t.Fatal(err)
	}
	l.discord = discord.URL
	mux := http.NewServeMux()
	l.Routes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	visit := func(path string) *url.URL {
		c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := c.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		to, _ := url.Parse(res.Header.Get("Location"))
		return to
	}
	state := visit("/link/start?port=5000&nonce=0123456789abcdef").Query().Get("state")
	back := visit("/link/callback?code=c&state=" + state)
	token := back.Query().Get("token")
	if back.Host != "127.0.0.1:5000" || back.Query().Get("nonce") != "0123456789abcdef" || token == "" {
		t.Fatalf("redirected to %s", back)
	}
	if again := visit("/link/callback?code=c&state=" + state); again.Host != "" {
		t.Fatal("state was accepted twice")
	}

	ws := "ws" + strings.TrimPrefix(server.URL, "http") + "/link/ws"
	if _, res, err := websocket.DefaultDialer.Dial(ws, http.Header{"Authorization": {"Bearer wrong"}}); err == nil || res.StatusCode != http.StatusUnauthorized {
		t.Fatal("a wrong token connected")
	}
	app, _, err := websocket.DefaultDialer.Dial(ws, http.Header{"Authorization": {"Bearer " + token}})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	for !l.Hub.Online("42") {
		time.Sleep(time.Millisecond)
	}
	go func() {
		var ask request
		app.ReadJSON(&ask)
		app.WriteJSON(reply{ID: ask.ID, Total: 1, Pages: 1, Items: []item{{Title: "Bad Business"}}})
	}()
	got, err := l.Hub.ask("42", request{PerPage: perPage}, patience)
	if err != nil || got.Total != 1 || got.Items[0].Title != "Bad Business" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := l.Hub.ask("7", request{}, patience); err != errOffline {
		t.Fatalf("stranger: %v", err)
	}
}

func TestButtons(t *testing.T) {
	for page := range 3 {
		seen := map[string]bool{}
		for _, part := range buttons(shelf{"42", true, 7, "99", "updates"}, page, 3).Components {
			b := part.(discordgo.Button)
			view, _, _, ok := parseID(b.CustomID)
			if !ok || view != (shelf{"42", true, 7, "99", "updates"}) || seen[b.CustomID] {
				t.Fatalf("page %d: bad or repeated id %q", page, b.CustomID)
			}
			seen[b.CustomID] = true
		}
		if len(seen) != 5 {
			t.Fatal(len(seen), "buttons")
		}
	}
	if _, _, _, ok := parseID("cat:42:true:-1:next:1"); ok {
		t.Fatal("accepted a short id")
	}
}

func TestStopKeepsThePicture(t *testing.T) {
	var message discordgo.Message
	err := json.Unmarshal([]byte(`{"components":[{"type":17,"components":[{"type":10,"content":"head"},{"type":12,"items":[{"media":{"url":"https://cdn.example/catalogue.jpg"}}]},{"type":1,"components":[{"type":2,"style":2,"custom_id":"x","label":"x"}]}]}]}`), &message)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(withoutButtons(message.Components))
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	if strings.Contains(got, "custom_id") || !strings.Contains(got, "catalogue.jpg") || !strings.Contains(got, "head") {
		t.Fatal(got)
	}
}

type flagged struct {
	discordgo.WebhookEdit
	Flags discordgo.MessageFlags `json:"flags"`
}

func TestCard(t *testing.T) {
	raw, err := json.Marshal(flagged{WebhookEdit: discordgo.WebhookEdit{Components: &[]discordgo.MessageComponent{card("Sora", shelf{"42", false, everything, "99", ""}, reply{Total: 21, Page: 1, Pages: 3, Category: "Reading"})[0]}}, Flags: discordgo.MessageFlagsIsComponentsV2})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"flags":32768`, "attachment://catalogue.jpg", "Sora's library · Reading", "21 series · page 2 of 3", "cat:42:false:-1:99:previous:0:", "cat:42:false:-1:99:next:2:"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("missing %q in %s", want, raw)
		}
	}
}

func TestCategoryChoices(t *testing.T) {
	list := []category{{ID: 1, Name: "Reading"}, {ID: 2, Name: "Adult", NSFW: true}}
	if got := choices(list, "ad", nil, "none"); len(got) != 2 {
		t.Fatal("want both Reading and Adult", len(got))
	}
	if got := choices(list, "adu", nil, "none"); len(got) != 1 || got[0].Name != "Adult (NSFW)" || got[0].Value != "#2" {
		t.Fatalf("%+v", got[0])
	}
	if got := choices[category](nil, "", errOffline, "none"); len(got) != 1 || got[0].Value != "#none" {
		t.Fatal("offline needs a placeholder")
	}
	for _, pick := range []string{"#2", "adult"} {
		if c, ok := match(list, pick); !ok || !c.NSFW {
			t.Fatal("did not match", pick)
		}
	}
	if _, ok := match(list, "#none"); ok {
		t.Fatal("matched the placeholder")
	}
}

func TestCache(t *testing.T) {
	var c cache
	c.put("a", drawn{picture: []byte("one"), got: reply{Page: 1}})
	if d, ok := c.get("a", 1); !ok || string(d.picture) != "one" {
		t.Fatal("page not kept")
	}
	if _, ok := c.get("b", 1); ok {
		t.Fatal("another message got the page")
	}
	c.sessions["a"].used = time.Now().Add(-keepFor - time.Second)
	if _, ok := c.get("a", 1); ok {
		t.Fatal("kept too long")
	}
	for n := range keepMost + 5 {
		c.put(strconv.Itoa(n), drawn{})
	}
	if len(c.sessions) != keepMost {
		t.Fatal(len(c.sessions), "sessions")
	}
	c.forget(strconv.Itoa(keepMost + 4))
	if _, ok := c.get(strconv.Itoa(keepMost+4), 0); ok {
		t.Fatal("not forgotten")
	}
}

func TestRender(t *testing.T) {
	half := 0.5
	items := []item{{Title: strings.Repeat("A very long title ", 9), Source: "Comix", Unread: 59, Read: &half}, {Title: "Done", CaughtUp: true, Cover: []byte("junk")}}
	for _, shown := range [][]item{items, items[1:]} {
		data, err := render(shown)
		if err != nil {
			t.Fatal(err)
		}
		got, _, err := image.Decode(bytes.NewReader(data))
		if err != nil || got.Bounds().Dx() != 1520 || got.Bounds().Dx()*2 < got.Bounds().Dy()*3 {
			t.Fatal(err)
		}
		lowest := 0
		for y := range got.Bounds().Dy() {
			for x := range got.Bounds().Dx() {
				if r, _, _, _ := got.At(x, y).RGBA(); r>>8 > 60 {
					lowest = y
				}
			}
		}
		if below := got.Bounds().Dy() - 1 - lowest; below < edge-5 || below > edge+1 {
			t.Errorf("%d px below the last line, want %d", below, edge)
		}
	}
}

func TestOutsideAServer(t *testing.T) {
	raw := []byte(`{"type":2,"data":{"name":"catalogue"},"user":{"id":"7","username":"reader"},"channel":{"nsfw":true}}`)
	var i discordgo.InteractionCreate
	if err := i.UnmarshalJSON(raw); err != nil {
		t.Fatal(err)
	}
	if id, name := caller(&i); id != "7" || name != "reader" {
		t.Fatal(id, name)
	}
	if !tagged(raw) || tagged([]byte(`{"channel":{}}`)) || tagged([]byte(`{}`)) {
		t.Fatal("wrong NSFW tag")
	}
}

func TestShorten(t *testing.T) {
	link := "- [AniList](https://anilist.co/manga/1)\n"
	got := shorten(strings.Repeat(link, 100), 410)
	if len([]rune(got)) > 412 || !strings.HasSuffix(got, ")\n…") {
		t.Fatalf("cut inside a link: %q", got[len(got)-60:])
	}
	if shorten("short", 10) != "short" || shorten("one two three", 9) != "one two\n…" {
		t.Fatal("wrong cut")
	}
}

func TestPoster(t *testing.T) {
	var cover bytes.Buffer
	art := image.NewRGBA(image.Rect(0, 0, 400, 600))
	draw.Draw(art, art.Bounds(), accent, image.Point{}, draw.Src)
	if err := jpeg.Encode(&cover, art, nil); err != nil {
		t.Fatal(err)
	}
	got := series{Title: strings.Repeat("Patron of Villains ", 8), Source: "Comix", Status: "Ongoing", Author: "Glononja (글로노동자), TLB", Genres: []string{"Manhwa", "Long Strip", "Action", "Comedy", "Drama", "Fantasy", "Adventure"}, Chapters: 66, Latest: "Chapter 66", At: "Chapter 10", Unread: 2, Cover: cover.Bytes()}
	for _, shown := range []series{got, {Title: "No cover"}} {
		data, err := poster(shown, true)
		if err != nil {
			t.Fatal(err)
		}
		drawing, _, err := image.Decode(bytes.NewReader(data))
		if err != nil || drawing.Bounds().Dx() != posterW {
			t.Fatal(err)
		}
		if shown.Cover != nil && drawing.Bounds().Dy() < 600+2*edge {
			t.Fatal("cover cut short", drawing.Bounds())
		}
	}
	if out := canvas.Drawable(regular, got.Author); out != "Glononja, TLB" {
		t.Fatalf("%q", out)
	}
	if raw, _ := json.Marshal(words(series{Title: "나 혼자만 레벨업"}, false)); !strings.Contains(string(raw), "나 혼자만") {
		t.Fatal(string(raw))
	}
	_, files := detail("h", series{Title: "나 혼자만 레벨업", Cover: cover.Bytes()}, false)
	if len(files) != 1 || files[0].Name != "cover.jpg" {
		t.Fatal("a Korean title was drawn")
	}
}
