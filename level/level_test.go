package level

import (
	"database/sql"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func open(t *testing.T) *Levels {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	l, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	chosen := map[string]string{}
	l.Get = func(guildID string) string { return chosen[guildID] }
	l.Set = func(guildID, channelID string) error {
		chosen[guildID] = channelID
		return nil
	}
	return l
}

func TestAward(t *testing.T) {
	l := open(t)
	start := time.Unix(1000, 0)
	for _, step := range []struct {
		after     time.Duration
		gain, got int
	}{{0, 60, 0}, {30 * time.Second, 60, 0}, {time.Minute, 439, 0}, {2 * time.Minute, 1, 1}, {3 * time.Minute, 20, 0}} {
		got, err := l.award("g", "u", step.gain, start.Add(step.after))
		if err != nil || got != step.got {
			t.Fatalf("after %s: level %d, %v", step.after, got, err)
		}
	}
	l.award("g", "better", 900, start)
	l.award("elsewhere", "best", 1900, start)
	got, err := l.stats("g", "u")
	if want := (stats{level: 1, rank: 2, xp: 20, needed: 555, total: 520, messages: 5}); err != nil || got != want {
		t.Fatalf("stats %+v, %v", got, err)
	}
	if got, err := l.stats("g", "silent"); err != nil || got != (stats{needed: 500}) {
		t.Fatalf("stats of a silent member %+v, %v", got, err)
	}
}

func TestTop(t *testing.T) {
	l := open(t)
	if got, err := l.top("g"); err != nil || len(got) != 0 {
		t.Fatalf("empty: %v, %v", got, err)
	}
	for user, gain := range map[string]int{"1": 500, "2": 1300, "3": 500} {
		l.award("g", user, gain, time.Unix(1000, 0))
	}
	want := []entry{{"2", 1, 1300}, {"1", 2, 500}, {"3", 2, 500}}
	if got, err := l.top("g"); err != nil || !slices.Equal(got, want) {
		t.Fatalf("%v, %v", got, err)
	}
}

func TestOptOut(t *testing.T) {
	l := open(t)
	start := time.Unix(1000, 0)
	l.award("g", "u", 600, start)
	l.award("h", "u", 600, start)
	l.award("g", "other", 20, start)
	if _, err := l.opt("u", false); err != nil {
		t.Fatal(err)
	}
	l.award("g", "u", 600, start.Add(time.Hour))
	var left int
	if err := l.db.QueryRow(`SELECT COUNT(*) FROM levels WHERE user_id = 'u'`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d rows left, %v", left, err)
	}
	if got, err := l.top("g"); err != nil || len(got) != 1 {
		t.Fatalf("others must stay: %v, %v", got, err)
	}
	if _, err := l.opt("u", true); err != nil {
		t.Fatal(err)
	}
	l.award("g", "u", 20, start.Add(2*time.Hour))
	if got, err := l.stats("g", "u"); err != nil || got.total != 20 || got.messages != 1 {
		t.Fatalf("back in from zero: %+v, %v", got, err)
	}
}

func TestShort(t *testing.T) {
	for n, want := range map[int]string{2184: "2,184", 100_000: "100K", 999_999: "999.9K", 1_000_000: "1M", 12_345_678: "12.3M"} {
		if got := short(n); got != want {
			t.Errorf("short(%d) = %q, want %q", n, got, want)
		}
	}
}

// Set CARDS to a folder to look at the drawings.
func TestCards(t *testing.T) {
	avatar := image.Image(nil)
	if path := os.Getenv("AVATAR"); path != "" {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if avatar, _, err = image.Decode(f); err != nil {
			t.Fatal(err)
		}
	}
	example := stats{level: 24, rank: 7, xp: 1680, needed: 2400, total: 38420, messages: 2184}
	cards := map[string]*image.RGBA{
		"rank":      card(avatar, "Sora", "sora", example),
		"two-lines": card(avatar, "Midnight Manga Club", "midnight.manga.club", stats{100, 12345, 100000, 125000, 1000000, 100000}),
		"huge":      card(avatar, "WWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW", "wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww", stats{9999, 9999999, 999999, 1000000, 9999999, 999999}),
		"silent":    card(nil, named("별", "quiet"), "quiet", stats{needed: 100}),
		"up":        notice(avatar, "Sora", 25),
		"up-long":   notice(avatar, "TheLongestDisplayNameThatCanFit", 1000),
		"up-silent": notice(nil, "Sora", 25),
	}
	var rows []row
	for i, name := range []string{"Mika", "Ren", "Kuro", "Haru", "Yuna", "Kitsune", "Sora", "Kaz", "Aki", "Rin"} {
		total := []int{204800, 167250, 142160, 103720, 78960, 52600, 38420, 31950, 26440, 18900}[i]
		rows = append(rows, row{i + 1, total, name, avatar, name == "Sora"})
	}
	cards["board"] = board(rows)
	cards["board-short"] = board([]row{{1, 2_000_000_000, "TheLongestDisplayNameThatCanFit", nil, true}})
	if h := cards["board"].Bounds().Dy(); h != 1318 {
		t.Errorf("full board is %d tall", h)
	}
	if w := cards["up"].Bounds().Dx(); w < 664 || w > 672 {
		t.Errorf("short name is %d wide", w)
	}
	if w := cards["up-long"].Bounds().Dx(); w <= 664 || w > 976 {
		t.Errorf("long name is %d wide", w)
	}
	folder := os.Getenv("CARDS")
	if folder == "" {
		return
	}
	for name, img := range cards {
		f, err := os.Create(filepath.Join(folder, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}
