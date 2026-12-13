package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestHandler(t *testing.T) {
	const body = `{"action":"closed","pull_request":{"number":7,"title":"Fix","merged":true}}`
	var sent []string
	var fail error
	handler := Handler("key", func(m *discordgo.MessageEmbed) error {
		sent = append(sent, m.Title)
		return fail
	})
	deliver := func(secret string) int {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(body))
		r := httptest.NewRequest(http.MethodPost, "/github", strings.NewReader(body))
		r.Header.Set("X-GitHub-Event", "pull_request")
		r.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		w := httptest.NewRecorder()
		handler(w, r)
		return w.Code
	}

	if code := deliver("wrong"); code != http.StatusUnauthorized || len(sent) != 0 {
		t.Fatalf("forged delivery: %d %v", code, sent)
	}
	if code := deliver("key"); code != http.StatusOK || !slices.Equal(sent, []string{"PR merged: #7 Fix"}) {
		t.Fatalf("signed delivery: %d %v", code, sent)
	}
	fail = errors.New("discord down")
	if code := deliver("key"); code != http.StatusBadGateway {
		t.Fatalf("failed send: %d", code)
	}
}
