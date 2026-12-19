package catalogue

import (
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var (
	errOffline = errors.New("NanoYomi isn't connected")
	errSlow    = errors.New("NanoYomi didn't answer in time")
)

const (
	pingEvery = 25 * time.Second
	patience  = 30 * time.Second
)

type request struct {
	ID       int    `json:"id"`
	Kind     string `json:"kind,omitempty"`
	NSFW     bool   `json:"nsfw"`
	Page     int    `json:"page"`
	PerPage  int    `json:"per_page"`
	Category int64  `json:"category"`
}

type reply struct {
	ID         int        `json:"id"`
	Page       int        `json:"page"`
	Pages      int        `json:"pages"`
	Total      int        `json:"total"`
	Items      []item     `json:"items"`
	Category   string     `json:"category"`
	Categories []category `json:"categories"`
}

type item struct {
	Title    string   `json:"title"`
	Source   string   `json:"source"`
	Unread   int      `json:"unread"`
	CaughtUp bool     `json:"caught_up"`
	Read     *float64 `json:"read"`
	Cover    []byte   `json:"cover"`
}

type peer struct {
	conn    *websocket.Conn
	gone    chan struct{}
	mu      sync.Mutex
	next    int
	waiting map[int]chan reply
}

type Hub struct {
	mu    sync.Mutex
	peers map[string]*peer
}

func (h *Hub) get(userID string) *peer {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.peers[userID]
}

func (h *Hub) Online(userID string) bool {
	return h.get(userID) != nil
}

func (h *Hub) drop(userID string) {
	if p := h.get(userID); p != nil {
		p.conn.Close()
	}
}

var upgrader = websocket.Upgrader{}

func (h *Hub) serve(w http.ResponseWriter, r *http.Request, userID string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	p := &peer{conn: conn, gone: make(chan struct{}), waiting: map[int]chan reply{}}
	h.mu.Lock()
	if h.peers == nil {
		h.peers = map[string]*peer{}
	}
	old := h.peers[userID]
	h.peers[userID] = p
	h.mu.Unlock()
	if old != nil {
		old.conn.Close()
	}
	defer func() {
		h.mu.Lock()
		if h.peers[userID] == p {
			delete(h.peers, userID)
		}
		h.mu.Unlock()
		close(p.gone)
		conn.Close()
	}()
	go p.ping()

	conn.SetReadLimit(4 << 20)
	alive := func(string) error { return conn.SetReadDeadline(time.Now().Add(3 * pingEvery)) }
	alive("")
	conn.SetPongHandler(alive)
	for {
		var got reply
		if conn.ReadJSON(&got) != nil {
			return
		}
		alive("")
		p.mu.Lock()
		if ch := p.waiting[got.ID]; ch != nil {
			delete(p.waiting, got.ID)
			ch <- got
		}
		p.mu.Unlock()
	}
}

func (p *peer) ping() {
	tick := time.NewTicker(pingEvery)
	defer tick.Stop()
	for {
		select {
		case <-p.gone:
			return
		case <-tick.C:
			p.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(10*time.Second))
		}
	}
}

func (h *Hub) ask(userID string, ask request, wait time.Duration) (reply, error) {
	p := h.get(userID)
	if p == nil {
		return reply{}, errOffline
	}
	ch := make(chan reply, 1)
	p.mu.Lock()
	p.next++
	ask.ID = p.next
	p.waiting[ask.ID] = ch
	p.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	err := p.conn.WriteJSON(ask)
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.waiting, ask.ID)
		p.mu.Unlock()
	}()
	if err != nil {
		return reply{}, errOffline
	}
	select {
	case got := <-ch:
		return got, nil
	case <-p.gone:
		return reply{}, errOffline
	case <-time.After(wait):
		return reply{}, errSlow
	}
}
