package catalogue

import (
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	keepFor  = 15 * time.Minute
	keepMost = 50
)

type drawn struct {
	picture []byte
	got     reply
}

// A series opened from a page.
type opened struct {
	body []discordgo.MessageComponent
	name string
	data []byte
}

type session struct {
	pages  map[int]drawn
	series map[string]opened
	used   time.Time
}

// What was already drawn, per message.
type cache struct {
	mu       sync.Mutex
	sessions map[string]*session
}

// The caller holds the lock.
func (c *cache) live(id string) *session {
	s := c.sessions[id]
	if s == nil || time.Since(s.used) > keepFor {
		return nil
	}
	s.used = time.Now()
	return s
}

// The caller holds the lock.
func (c *cache) start(id string) *session {
	if c.sessions == nil {
		c.sessions = map[string]*session{}
	}
	var oldest string
	for key, s := range c.sessions {
		if time.Since(s.used) > keepFor {
			delete(c.sessions, key)
		} else if oldest == "" || s.used.Before(c.sessions[oldest].used) {
			oldest = key
		}
	}
	s := c.sessions[id]
	if s == nil {
		if len(c.sessions) >= keepMost {
			delete(c.sessions, oldest)
		}
		s = &session{pages: map[int]drawn{}, series: map[string]opened{}}
		c.sessions[id] = s
	}
	s.used = time.Now()
	return s
}

func (c *cache) get(id string, page int) (drawn, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := c.live(id); s != nil {
		d, ok := s.pages[page]
		return d, ok
	}
	return drawn{}, false
}

func (c *cache) put(id string, d drawn) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.start(id).pages[d.got.Page] = d
}

func (c *cache) opened(id, key string) (opened, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := c.live(id); s != nil {
		o, ok := s.series[key]
		return o, ok
	}
	return opened{}, false
}

func (c *cache) open(id, key string, o opened) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.start(id).series[key] = o
}

func (c *cache) forget(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.sessions, id)
}
