package steal

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

var quiet = 10 * time.Second

type job struct {
	kind, name, endpoint string
	add                  func() error
}

func jobs(s *discordgo.Session, guildID, text string, stickers []*discordgo.StickerItem) []job {
	var queue []job
	for _, e := range parseEmojis(text) {
		queue = append(queue, job{"emoji", e.name, discordgo.EndpointGuildEmojis(guildID), func() error { return addEmoji(s, guildID, e) }})
	}
	for _, st := range stickers {
		queue = append(queue, job{"sticker", st.Name, discordgo.EndpointGuildStickers(guildID), func() error { return addSticker(s, guildID, st) }})
	}
	return queue
}

func steal(s *discordgo.Session, userID string, queue []job, say func(string) (*discordgo.Message, error)) {
	var lines []string
	var notice *discordgo.Message
	show := func(content string) {
		var err error
		if notice == nil {
			notice, err = say(content)
		} else if _, err = s.ChannelMessageEdit(notice.ChannelID, notice.ID, content); err != nil {
			_, err = say(content)
		}
		if err != nil {
			log.Print(err)
		}
	}
	added := 0
	for done := 0; done < len(queue); {
		next := queue[done]
		wait, err := try(s, next)
		if wait == 0 {
			lines = append(lines, report(next.kind, next.name, err))
			if err == nil {
				added++
			}
			done++
			continue
		}
		if wait > quiet {
			status := fmt.Sprintf("⏳ Discord is rate limiting uploads. %d still to go, resuming <t:%d:R>. I'll reply here when they're done.", len(queue)-done, time.Now().Add(wait).Unix())
			show(clip(append([]string{status}, lines...)))
		}
		time.Sleep(wait)
	}
	if len(queue) == 0 {
		lines = []string{"Nothing to steal: no custom emoji or sticker found."}
	}
	waited := notice != nil
	show(clip(lines))
	if !waited || notice == nil {
		return
	}
	_, err := s.ChannelMessageSendComplex(notice.ChannelID, &discordgo.MessageSend{
		Content:         fmt.Sprintf("<@%s> your uploads have been processed: %d of %d added.", userID, added, len(queue)),
		Reference:       notice.Reference(),
		AllowedMentions: &discordgo.MessageAllowedMentions{Users: []string{userID}},
	})
	if err != nil {
		log.Print(err)
	}
}

func try(s *discordgo.Session, next job) (time.Duration, error) {
	bucket := s.Ratelimiter.GetBucket(next.endpoint)
	bucket.Lock()
	wait := s.Ratelimiter.GetWaitTime(bucket, 1)
	bucket.Unlock()
	if wait > 0 {
		return wait, nil
	}
	err := next.add()
	var limited *discordgo.RateLimitError
	if errors.As(err, &limited) {
		return max(limited.RetryAfter, time.Second/10), nil
	}
	return 0, err
}

func clip(lines []string) string {
	out := []rune(strings.Join(lines, "\n"))
	return string(out[:min(len(out), 2000)])
}

func report(kind, name string, err error) string {
	if err == nil {
		return "✅ Stole " + kind + " `" + name + "`"
	}
	reason := err.Error()
	var rest *discordgo.RESTError
	if errors.As(err, &rest) && rest.Message != nil {
		reason = rest.Message.Message
	}
	return "❌ Couldn't steal " + kind + " `" + name + "`: " + reason
}
