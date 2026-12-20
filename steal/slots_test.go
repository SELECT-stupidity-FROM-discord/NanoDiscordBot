package steal

import (
	"fmt"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestSlots(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = fake(func(*http.Request) *http.Response { return answer(http.StatusOK, "image") })

	s, err := discordgo.New("Bot test")
	if err != nil {
		t.Fatal(err)
	}
	full := strings.Repeat(`{"animated":true},`, 50)
	uploads := 0
	s.Client = &http.Client{Transport: fake(func(r *http.Request) *http.Response {
		if r.Method == http.MethodPost {
			uploads++
			return answer(http.StatusCreated, "{}")
		}
		return answer(http.StatusOK, fmt.Sprintf(`{"premium_tier":0,"stickers":[{},{}],"emojis":[%s%s{"managed":true}]}`, full, strings.Repeat(`{},`, 49)))
	})}

	free := room(s, "1")
	if want := (map[string]int{"emoji": 1, "animated emoji": 0, "sticker": 3}); !maps.Equal(free, want) {
		t.Fatalf("free %v", free)
	}
	var said []string
	queue := jobs(s, "1", "<:one:123456789012345678> <a:wave:223456789012345678> <:two:323456789012345678>", nil)
	steal(s, "7", queue, free, func(content string) (*discordgo.Message, error) {
		said = append(said, content)
		return &discordgo.Message{}, nil
	})
	want := "⏭️ Ignored 1, no free emoji slots: `two`\n⏭️ Ignored 1, no free animated emoji slots: `wave`\n✅ Stole emoji `one`"
	if uploads != 1 || len(said) != 1 || said[0] != want {
		t.Fatalf("%d uploads, said %q", uploads, said)
	}
}
