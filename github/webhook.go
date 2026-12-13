package github

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/bwmarrin/discordgo"
)

func Handler(secret string, send func(*discordgo.MessageEmbed) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 25<<20))
		if err != nil || !signed([]byte(secret), body, r.Header.Get("X-Hub-Signature-256")) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var p Payload
		if err := json.Unmarshal(body, &p); err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if m := Embed(r.Header.Get("X-GitHub-Event"), p); m != nil {
			if err := send(m); err != nil {
				log.Print(err)
				w.WriteHeader(http.StatusBadGateway)
			}
		}
	}
}
