package catalogue

import (
	"sync"
	"time"
)

const (
	keepFor  = 15 * time.Minute
	keepMost = 50
)

type drawn struct {
	picture []byte
	got     reply
}

type session struct {
	pages map[int]drawn
	used  time.Time
}

// Pages already drawn, per /catalogue message.
type cache struct {
	mu       sync.Mutex
	sessions map[string]*session
}

func (c *cache) get(id string, page int) (drawn, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.sessions[id]
	if s == nil || time.Since(s.used) > keepFor {
		return drawn{}, false
	}
	s.used = time.Now()
	d, ok := s.pages[page]
	return d, ok
}

func (c *cache) put(id string, d drawn) {
	c.mu.Lock()
	defer c.mu.Unlock()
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
		s = &session{pages: map[int]drawn{}}
		c.sessions[id] = s
	}
	s.pages[d.got.Page] = d
	s.used = time.Now()
}

func (c *cache) forget(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.sessions, id)
}
