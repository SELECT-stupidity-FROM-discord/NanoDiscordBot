package github

import (
	"context"
	"log"
	"slices"
	"time"

	"github.com/bwmarrin/discordgo"
)

type sender func(*discordgo.MessageEmbed) error

func (c *Client) Watch(ctx context.Context, statePath string, send sender) {
	seen, primed := loadSeen(statePath)
	for {
		events, wait, err := c.events(ctx)
		if err != nil {
			log.Print(err)
		} else if len(events) > 0 {
			c.publish(ctx, events, seen, primed, send)
			primed = true
			seen = prune(seen, events)
			if err := saveSeen(statePath, seen); err != nil {
				log.Print(err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (c *Client) publish(ctx context.Context, events []Event, seen map[string]bool, primed bool, send sender) {
	slices.SortFunc(events, func(a, b Event) int { return a.CreatedAt.Compare(b.CreatedAt) })
	for _, e := range events {
		if seen[e.ID] {
			continue
		}
		if primed {
			if m := c.Embed(ctx, e); m != nil {
				if err := send(m); err != nil {
					log.Print(err)
					c.etag = ""
					continue
				}
			}
		}
		seen[e.ID] = true
	}
}
