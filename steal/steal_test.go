package steal

import (
	"slices"
	"testing"
)

func TestParseEmojis(t *testing.T) {
	got := parseEmojis("<:ab:123456789012345678> <a:wave:223456789012345678> <:ab:123456789012345678> <@123456789012345678>")
	want := []emoji{
		{"ab", "https://cdn.discordapp.com/emojis/123456789012345678.png"},
		{"wave", "https://cdn.discordapp.com/emojis/223456789012345678.gif"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestWantsSteal(t *testing.T) {
	for content, want := range map[string]bool{
		"<@1> steal": true, "/steal <@1>": true, "<@1> !Steal": true,
		"steal": false, "<@1> don't steal": false, "<@2> steal": false,
	} {
		if wantsSteal(content, "1") != want {
			t.Errorf("wantsSteal(%q) != %v", content, want)
		}
	}
}
