package catalogue

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const lookEvery = 5 * time.Minute

type sender func(userID, message string) error

func direct(s *discordgo.Session) sender {
	return func(userID, message string) error {
		channel, err := s.UserChannelCreate(userID)
		if err != nil {
			return err
		}
		_, err = s.ChannelMessageSendComplex(channel.ID, &discordgo.MessageSend{Content: message, AllowedMentions: &discordgo.MessageAllowedMentions{}})
		return err
	}
}

func (l *Link) pings(s *discordgo.Session, i *discordgo.InteractionCreate) {
	owner, _ := caller(i)
	switch {
	case !flag(i, "enabled"):
		if err := l.silence(owner); err != nil {
			log.Print(err)
			whisper(s, i, "❌ Couldn't turn pings off.")
			return
		}
		whisper(s, i, "🔕 Pings are off.")
	case !l.Hub.Online(owner):
		whisper(s, i, offline)
	case later(s, i, discordgo.MessageFlagsEphemeral):
		message, err := l.subscribe(owner, flag(i, "nsfw"), direct(s))
		finish(s, i, says(message), nil, err)
	}
}

// What is already new counts as seen, so only later chapters ping.
func (l *Link) subscribe(userID string, nsfw bool, send sender) (string, error) {
	got, err := l.Hub.ask(userID, request{Kind: "fresh", NSFW: nsfw, Category: everything}, patience)
	if err != nil {
		return "", err
	}
	if err := send(userID, "🔔 Pings are on. New chapters of what you're reading will arrive here while NanoYomi is open."); err != nil {
		log.Print(err)
		return "❌ I couldn't DM you. Allow direct messages from a server we share, or add this app to your account.", nil
	}
	if err := l.seen(userID, got.Fresh); err != nil {
		return "", err
	}
	_, err = l.db.Exec(`INSERT OR REPLACE INTO pings VALUES (?, ?)`, userID, nsfw)
	return "🔔 Pings are on. I sent you a DM to check they can reach you.", err
}

func (l *Link) silence(userID string) error {
	if _, err := l.db.Exec(`DELETE FROM pings WHERE user_id = ?`, userID); err != nil {
		return err
	}
	_, err := l.db.Exec(`DELETE FROM pinged WHERE user_id = ?`, userID)
	return err
}

func (l *Link) seen(userID string, chapters []chapter) error {
	tx, err := l.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, c := range chapters {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO pinged VALUES (?, ?)`, userID, c.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (l *Link) unseen(userID string, chapters []chapter) ([]chapter, error) {
	var out []chapter
	for _, c := range chapters {
		var known bool
		if err := l.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM pinged WHERE user_id = ? AND chapter = ?)`, userID, c.ID).Scan(&known); err != nil {
			return nil, err
		}
		if !known {
			out = append(out, c)
		}
	}
	return out, nil
}

func (l *Link) Watch(ctx context.Context, s *discordgo.Session) {
	tick := time.NewTicker(lookEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := l.look(direct(s)); err != nil {
				log.Print(err)
			}
		}
	}
}

func (l *Link) look(send sender) error {
	rows, err := l.db.Query(`SELECT user_id, nsfw FROM pings`)
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	for rows.Next() {
		var userID string
		var nsfw bool
		if err := rows.Scan(&userID, &nsfw); err != nil {
			rows.Close()
			return err
		}
		wanted[userID] = nsfw
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for userID, nsfw := range wanted {
		if !l.Hub.Online(userID) {
			continue
		}
		got, err := l.Hub.ask(userID, request{Kind: "fresh", NSFW: nsfw, Category: everything}, patience)
		if err != nil {
			log.Print(err)
			continue
		}
		news, err := l.unseen(userID, got.Fresh)
		if err != nil {
			return err
		}
		if len(news) == 0 {
			continue
		}
		if err := send(userID, announce(news)); err != nil {
			log.Print(err)
			continue
		}
		if err := l.seen(userID, news); err != nil {
			return err
		}
	}
	return nil
}

func announce(news []chapter) string {
	lines := []string{"📖 **New chapters**"}
	for _, c := range news[:min(len(news), 10)] {
		lines = append(lines, "• **"+clip(c.Title, 80)+"** · "+clip(c.Chapter, 80))
	}
	if len(news) > 10 {
		lines = append(lines, fmt.Sprintf("…and %d more.", len(news)-10))
	}
	return strings.Join(lines, "\n")
}
