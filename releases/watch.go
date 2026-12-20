package releases

import (
	"context"
	"database/sql"
	"log"
	"slices"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	burst      = 30
	keepNotice = 14 * 24 * time.Hour
)

type Feed struct {
	mu    *MU
	store *Store
	every time.Duration
	pause time.Duration
}

func New(db *sql.DB) (*Feed, error) {
	store, err := openStore(db)
	return &Feed{mu: NewMU(), store: store, every: 2 * time.Minute, pause: 400 * time.Millisecond}, err
}

func (f *Feed) Watch(ctx context.Context, s *discordgo.Session) {
	tick := time.NewTicker(f.every)
	defer tick.Stop()
	for {
		f.check(s)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (f *Feed) check(s *discordgo.Session) {
	list, err := f.mu.Releases()
	if err != nil || len(list) == 0 {
		if err != nil {
			log.Print(err)
		}
		return
	}
	last, known, err := f.store.cursor()
	if err != nil {
		log.Print(err)
		return
	}
	if !known {
		if err := f.store.setCursor(list[len(list)-1].ID); err != nil {
			log.Print(err)
		}
		return
	}
	start := slices.IndexFunc(list, func(r release) bool { return r.ID > last })
	if start < 0 {
		return
	}
	fresh := list[start:]
	if len(fresh) > burst {
		log.Printf("releases: skipping %d old ones", len(fresh)-burst)
		fresh = fresh[len(fresh)-burst:]
	}
	channels, err := f.store.channels()
	if err != nil {
		log.Print(err)
	}
	for _, r := range fresh {
		if f.deliver(s, r, channels) {
			time.Sleep(f.pause)
		}
		if err := f.store.setCursor(r.ID); err != nil {
			log.Print(err)
		}
	}
	if err := f.store.forget(time.Now().Add(-keepNotice)); err != nil {
		log.Print(err)
	}
}

func (f *Feed) deliver(s *discordgo.Session, r release, channels map[string]string) bool {
	followers, err := f.store.followers(r.SeriesID)
	if err != nil {
		log.Print(err)
	}
	if len(followers) == 0 && len(channels) == 0 {
		return false
	}
	var info *series
	if found, err := f.mu.Series(r.SeriesID); err != nil {
		log.Print(err)
	} else {
		info = &found
	}
	body, jpg, err := alert(r, info, "")
	if err != nil {
		log.Print(err)
		return false
	}
	for _, channelID := range channels {
		if info != nil && !info.adult() || nsfw(s, channelID) {
			if err := send(s, channelID, body, jpg); err != nil {
				log.Printf("releases: %s: %v", channelID, err)
			}
		}
	}
	for _, user := range followers {
		if first, err := f.store.claim(user, r.SeriesID, r.Volume+"/"+r.Chapter, time.Now()); err != nil || !first {
			if err != nil {
				log.Print(err)
			}
			continue
		}
		body, jpg, err := alert(r, info, "You follow this series", unfollow(r.SeriesID))
		if err == nil {
			err = dm(s, user, body, jpg)
		}
		if err != nil {
			log.Printf("releases: dm %s: %v", user, err)
		}
	}
	return true
}

func nsfw(s *discordgo.Session, channelID string) bool {
	channel, err := s.State.Channel(channelID)
	if err != nil {
		if channel, err = s.Channel(channelID); err != nil {
			return false
		}
	}
	if channel.NSFW {
		return true
	}
	if channel.IsThread() && channel.ParentID != "" {
		return nsfw(s, channel.ParentID)
	}
	return false
}
