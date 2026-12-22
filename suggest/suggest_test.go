package suggest

import (
	"database/sql"
	"strconv"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
	_ "modernc.org/sqlite"
)

func sub(name string, pairs ...string) *discordgo.ApplicationCommandInteractionDataOption {
	s := &discordgo.ApplicationCommandInteractionDataOption{Name: name}
	for n := 0; n < len(pairs); n += 2 {
		s.Options = append(s.Options, &discordgo.ApplicationCommandInteractionDataOption{Name: pairs[n], Type: discordgo.ApplicationCommandOptionString, Value: pairs[n+1], Focused: true})
	}
	return s
}

func TestAddListDone(t *testing.T) {
	db, err := sql.Open("sqlite", t.TempDir()+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	s.run("u", sub("add", "text", "dark mode", "category", "Bot"))
	s.run("u", sub("add", "text", "faster search", "category", "bot"))
	s.run("u", sub("add", "text", "buy milk"))
	list := s.run("u", sub("list"))
	if want := "### Bot\n⬜ dark mode\n⬜ faster search\n### General\n⬜ buy milk\n"; list != want {
		t.Fatalf("%q", list)
	}
	if got := s.run("u", sub("list", "category", "BOT")); strings.Contains(got, "milk") || !strings.Contains(got, "dark") {
		t.Fatal(got)
	}
	if got := s.choices("u", sub("add", "category", "b")); len(got) != 1 || got[0].Value != "Bot" {
		t.Fatal(got)
	}
	items := s.choices("u", sub("done", "item", "milk"))
	if len(items) != 1 {
		t.Fatal(items)
	}
	id := items[0].Value.(string)
	mark := func(user string) string {
		data := sub("status", "item", id)
		data.Options = append(data.Options, &discordgo.ApplicationCommandInteractionDataOption{Name: "status", Type: discordgo.ApplicationCommandOptionInteger, Value: float64(2)})
		return s.run(user, data)
	}
	if got := mark("other"); !strings.HasPrefix(got, "❌") {
		t.Fatal("someone else marked it", got)
	}
	if got := mark("u"); got != "✅ Done: buy milk" {
		t.Fatal(got)
	}
	done := sub("list")
	done.Options = append(done.Options, &discordgo.ApplicationCommandInteractionDataOption{Name: "status", Type: discordgo.ApplicationCommandOptionInteger, Value: float64(2)})
	if got := s.run("u", done); got != "### General\n✅ buy milk\n" {
		t.Fatalf("%q", got)
	}
	if got := s.run("other", sub("remove", "item", id)); !strings.HasPrefix(got, "❌") {
		t.Fatal("someone else removed it", got)
	}
	if got := s.run("u", sub("remove", "item", id)); got != "Removed: buy milk" {
		t.Fatal(got)
	}
	long := make([]item, 40)
	for n := range long {
		long[n] = item{int64(n), "A", strconv.Itoa(n) + strings.Repeat("x", 200), 0}
	}
	if got := render(long, false); len([]rune(got)) > 4000 || !strings.Contains(got, "more") {
		t.Fatal(len(got))
	}
}

func TestMCP(t *testing.T) {
	db, err := sql.Open("sqlite", t.TempDir()+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	s.add("me", "Reader", "dark mode")
	s.add("someone", "Reader", "not yours")
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"set_status","arguments":{"id":2,"status":"done"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"set_status","arguments":{"id":1,"status":"done"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"list_suggestions","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"add_suggestion","arguments":{"text":"sync  progress","category":"reader"}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"add_suggestion","arguments":{"text":"  "}}}`,
	}, "\n")
	var out strings.Builder
	if err := s.Serve("me", strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 7 {
		t.Fatal(lines)
	}
	for n, want := range []string{`"protocolVersion":"2025-06-18"`, `"set_status"`, `"isError":true`, `done: dark mode`, `\"status\":\"done\"`, `Saved under **Reader**: sync progress`, `"isError":true`} {
		if !strings.Contains(lines[n], want) {
			t.Errorf("line %d lacks %s: %s", n, want, lines[n])
		}
	}
	if strings.Contains(lines[4], "not yours") {
		t.Fatal("leaked another user's suggestion")
	}
}
