package help

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestCard(t *testing.T) {
	wants := map[string][]string{
		"home":   {tracked, source, "steal:1", `"custom_id":"help:home"`, "Gateway ping: 42 ms", "Uptime: 27h 5m", "welcome-channel:3", "welcome-test:4", "catalogue:5"},
		"steal":  {"steal:1", "Manage Expressions"},
		"github": {"github-channel:2", "No channel set yet"},
	}
	for page, want := range wants {
		raw, err := json.Marshal(card(view{page: page, botID: "9", ping: 42 * time.Millisecond, started: time.Now().Add(-27*time.Hour - 5*time.Minute), commands: map[string]string{"steal": "1", "github-channel": "2", "welcome-channel": "3", "welcome-test": "4", "catalogue": "5"}}))
		if err != nil {
			t.Fatal(err)
		}
		got := strings.NewReplacer(`<`, "<", `>`, ">").Replace(string(raw))
		for _, s := range want {
			if !strings.Contains(got, s) {
				t.Errorf("%s: missing %q", page, s)
			}
		}
		if n := strings.Count(got, `"style":4`); n != 1 {
			t.Errorf("%s: %d highlighted tabs", page, n)
		}
		if n := strings.Count(got, `"type":`); n > 40 {
			t.Errorf("%s: %d components, limit is 40", page, n)
		}
	}
}
