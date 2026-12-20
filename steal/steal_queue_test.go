package steal

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
)

type fake func(*http.Request) *http.Response

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) {
	res := f(r)
	res.Request = r
	return res, nil
}

func answer(status int, body string, headers ...string) *http.Response {
	h := http.Header{}
	for i := 0; i+1 < len(headers); i += 2 {
		h.Set(headers[i], headers[i+1])
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: h}
}

func TestQueue(t *testing.T) {
	old, oldQuiet := http.DefaultTransport, quiet
	t.Cleanup(func() { http.DefaultTransport, quiet = old, oldQuiet })
	http.DefaultTransport = fake(func(*http.Request) *http.Response { return answer(http.StatusOK, "image") })

	for _, test := range []struct {
		name            string
		quiet           time.Duration
		limited         bool
		uploads, notice int
		replied         bool
	}{
		{"no limit", 0, false, 2, 0, false},
		{"short wait stays quiet", time.Minute, true, 3, 0, false},
		{"long wait tells them", 0, true, 3, 1, true},
	} {
		quiet = test.quiet
		s, err := discordgo.New("Bot test")
		if err != nil {
			t.Fatal(err)
		}
		uploads := 0
		var edits, replies, said []string
		s.Client = &http.Client{Transport: fake(func(r *http.Request) *http.Response {
			body, _ := io.ReadAll(r.Body)
			switch {
			case strings.HasSuffix(r.URL.Path, "/emojis"):
				uploads++
				if test.limited && uploads == 1 {
					return answer(http.StatusCreated, "{}", "X-RateLimit-Remaining", "0", "X-RateLimit-Reset-After", "0.2")
				}
				if test.limited && uploads == 2 {
					return answer(http.StatusTooManyRequests, `{"retry_after":0.1}`)
				}
				return answer(http.StatusCreated, "{}")
			case r.Method == http.MethodPatch:
				edits = append(edits, string(body))
			default:
				replies = append(replies, string(body))
			}
			return answer(http.StatusOK, "{}")
		})}

		start := time.Now()
		queue := jobs(s, "1", "<:one:123456789012345678> <:two:223456789012345678>", nil)
		steal(s, "7", queue, nil, func(content string) (*discordgo.Message, error) {
			said = append(said, content)
			return &discordgo.Message{ID: "5", ChannelID: "2"}, nil
		})

		final := strings.Join(append(append([]string{}, said...), edits...), "\n")
		if uploads != test.uploads || strings.Count(final, "Stole emoji `two`") != 1 || len(said) != 1 {
			t.Errorf("%s: %d uploads, said %q, edits %q", test.name, uploads, said, edits)
		}
		if got := strings.Count(said[0], "rate limiting"); got != test.notice {
			t.Errorf("%s: notice %q", test.name, said[0])
		}
		if test.replied != (len(replies) == 1) || test.replied && !strings.Contains(replies[0], "2 of 2 added") {
			t.Errorf("%s: replies %q", test.name, replies)
		}
		if test.limited && time.Since(start) < 250*time.Millisecond {
			t.Errorf("%s: did not wait, %s", test.name, time.Since(start))
		}
	}
}
