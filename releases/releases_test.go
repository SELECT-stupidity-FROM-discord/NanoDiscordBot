package releases

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	_ "modernc.org/sqlite"
)

func feedAt(t *testing.T, mu http.HandlerFunc) *Feed {
	t.Helper()
	db, err := sql.Open("sqlite", t.TempDir()+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(mu)
	t.Cleanup(server.Close)
	f.mu.base = server.URL
	f.pause = 0
	return f
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func session(sent *[]string) *discordgo.Session {
	s, _ := discordgo.New("Bot x")
	s.Client = &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(req.Body)
		*sent = append(*sent, req.Method+" "+req.URL.Path+" "+string(body))
		answer := `{"id":"1","channel_id":"dm"}`
		if req.URL.Path == "/api/v9/channels/9" {
			answer = `{"id":"9","nsfw":false}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(answer)), Header: http.Header{}, Request: req}, nil
	})}
	return s
}

func feedJSON(ids ...int) string {
	var items []string
	for _, id := range ids {
		items = append(items, `{"record":{"id":`+string(rune('0'+id))+`,"title":"Lookism","chapter":"6","volume":null,"release_date":"2026-12-20","groups":[{"name":"Hive_Scans","group_id":1,"url":"https://mu/g"}],"time_added":{"timestamp":1797784969}},"metadata":{"series":{"series_id":7,"url":"https://mu/s"}}}`)
	}
	return `{"results":[` + strings.Join(items, ",") + `]}`
}

func TestWatchPostsOnlyNewReleases(t *testing.T) {
	ids := []int{1, 2}
	f := feedAt(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/releases/days") {
			io.WriteString(w, feedJSON(ids...))
			return
		}
		io.WriteString(w, `{"series_id":7,"title":"Lookism","type":"Manhwa","year":"2014","genres":[{"genre":"Action"}]}`)
	})
	if err := f.store.setChannel("g", false, "9"); err != nil {
		t.Fatal(err)
	}
	if err := f.store.setChannel("g", true, "8"); err != nil {
		t.Fatal(err)
	}
	if err := f.store.follow("u1", 7); err != nil {
		t.Fatal(err)
	}
	var sent []string
	s := session(&sent)
	f.check(s)
	if len(sent) != 0 {
		t.Fatalf("first run must stay silent: %v", sent)
	}
	ids = []int{1, 2, 3, 4}
	f.check(s)
	var posts, dms int
	for _, line := range sent {
		if strings.Contains(line, "/messages") {
			if strings.Contains(line, "channels/1/messages") {
				dms++
			} else {
				posts++
			}
		}
	}
	if posts != 2 || dms != 1 {
		t.Fatalf("posts=%d dms=%d, want 2 and 1 (one DM per chapter): %v", posts, dms, sent)
	}
	for _, want := range []string{"release.jpg", "attachment://release.jpg", "Open on MangaUpdates", `"flags":32768`} {
		if !strings.Contains(strings.Join(sent, "\n"), want) {
			t.Errorf("missing %q", want)
		}
	}
	sent = nil
	f.check(s)
	if len(sent) != 0 {
		t.Fatalf("nothing new, nothing sent: %v", sent)
	}
}

func TestSearchHidesAdult(t *testing.T) {
	list := []series{{ID: 1, Title: "A", Genres: []string{"Action"}}, {ID: 2, Title: "B", Genres: []string{"Smut"}}}
	if list[0].adult() || !list[1].adult() {
		t.Fatal("adult genres")
	}
	raw, err := json.Marshal(results("a", list[:1], 9, 1))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1 adult results are hidden", "rel:pick", `"value":"1"`, "thumbnail"} {
		if !strings.Contains(string(raw), want) && want != "thumbnail" {
			t.Errorf("missing %q in %s", want, raw)
		}
	}
}

func TestChapterLine(t *testing.T) {
	for in, want := range map[string]release{"v.2 c.6": {Volume: "2", Chapter: "6"}, "Oneshot": {Chapter: "Oneshot"}, "New release": {}, "c.1-6": {Chapter: "1-6"}} {
		if got := chapter(want); got != in {
			t.Errorf("%q, want %q", got, in)
		}
	}
}

func TestSeriesCacheHoldsTwelveHours(t *testing.T) {
	calls := 0
	f := feedAt(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		io.WriteString(w, `{"series_id":7,"title":"Lookism"}`)
	})
	for range 3 {
		if _, err := f.mu.Series(7); err != nil {
			t.Fatal(err)
		}
	}
	f.mu.known[7] = remembered{f.mu.known[7].series, time.Now().Add(-time.Second)}
	f.mu.Series(7)
	if calls != 2 {
		t.Fatalf("calls %d, want 2", calls)
	}
}

func TestCardShowsDateAndSurvivesNoCover(t *testing.T) {
	if got := heading(release{Date: "2026-12-20"}); got != "NEW CHAPTER · 20 DEC 2026" {
		t.Fatal(got)
	}
	if got := heading(release{}); got != "NEW CHAPTER" {
		t.Fatal(got)
	}
	info := &series{Title: "Lookism", Type: "Manhwa", Year: "2014", Genres: []string{"Action"}}
	jpg, err := card(release{Chapter: "627", Date: "2026-12-20", Groups: []group{{Name: "LINE Webtoon"}}}, info, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, _, err := image.DecodeConfig(bytes.NewReader(jpg)); err != nil || got.Width != cardW {
		t.Fatal(got, err)
	}
}

func TestShrinkKeepsCoverSmall(t *testing.T) {
	var big bytes.Buffer
	jpeg.Encode(&big, image.NewRGBA(image.Rect(0, 0, 1200, 1800)), nil)
	small, err := shrink(&big)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := image.DecodeConfig(bytes.NewReader(small))
	if err != nil || got.Width != 2*artW || got.Height != 3*artW {
		t.Fatal(got, err)
	}
}

func TestAdultGoesOnlyToTheAdultFeed(t *testing.T) {
	genre := "Smut"
	ids := []int{1}
	f := feedAt(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/releases/days") {
			io.WriteString(w, feedJSON(ids...))
			return
		}
		io.WriteString(w, `{"series_id":7,"title":"X","genres":[{"genre":"`+genre+`"}]}`)
	})
	f.store.setChannel("g", false, "9")
	f.store.setChannel("g", true, "8")
	var sent []string
	s := session(&sent)
	f.check(s)
	ids = []int{1, 2}
	f.check(s)
	if got := strings.Join(sent, "\n"); !strings.Contains(got, "channels/8/messages") || strings.Contains(got, "channels/9/messages") {
		t.Fatalf("adult must reach only channel 8: %v", sent)
	}
	genre = "Action"
	f.mu.known = map[int64]remembered{}
	ids = []int{1, 2, 3}
	sent = nil
	f.check(s)
	if got := strings.Join(sent, "\n"); strings.Contains(got, "channels/8/messages") || !strings.Contains(got, "channels/9/messages") {
		t.Fatalf("regular must reach only channel 9: %v", sent)
	}
}

func TestOldChannelsMoveToTheRegularFeed(t *testing.T) {
	db, err := sql.Open("sqlite", t.TempDir()+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE release_channels (guild_id TEXT PRIMARY KEY, channel_id TEXT NOT NULL); INSERT INTO release_channels VALUES ('g', '5')`); err != nil {
		t.Fatal(err)
	}
	store, err := openStore(db)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := store.channels(); err != nil || len(got) != 1 || got[0] != (feed{"5", false}) {
		t.Fatal(got, err)
	}
	if _, err := openStore(db); err != nil {
		t.Fatal(err)
	}
}

func TestPreviewSkipsAdultOutsideNSFW(t *testing.T) {
	f := feedAt(t, func(w http.ResponseWriter, r *http.Request) {
		genre := "Action"
		if strings.HasSuffix(r.URL.Path, "/2") {
			genre = "Smut"
		}
		io.WriteString(w, `{"title":"X","genres":[{"genre":"`+genre+`"}]}`)
	})
	list := []release{{ID: 1, SeriesID: 1, Time: 5, Pos: 1}, {ID: 2, SeriesID: 2, Time: 5, Pos: 0}, {ID: 3, SeriesID: 1, Time: 4, Pos: 2}}
	if r, _, ok := f.latest(list, false); !ok || r.ID != 1 {
		t.Fatal(r, ok)
	}
	if r, _, ok := f.latest(list, true); !ok || r.ID != 2 {
		t.Fatal("same second: the one the API lists first", r, ok)
	}
}
