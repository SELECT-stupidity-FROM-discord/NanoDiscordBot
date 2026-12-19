package catalogue

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var client = &http.Client{Timeout: 15 * time.Second}

type pending struct {
	port    int
	nonce   string
	expires time.Time
}

type Link struct {
	Hub                              Hub
	db                               *sql.DB
	clientID, clientSecret, redirect string
	discord                          string
	mu                               sync.Mutex
	states                           map[string]pending
	cache                            cache
}

func New(db *sql.DB, clientID, clientSecret, publicURL string) (*Link, error) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS links (user_id TEXT PRIMARY KEY, token_hash TEXT NOT NULL UNIQUE);
		CREATE TABLE IF NOT EXISTS pings (user_id TEXT PRIMARY KEY, nsfw INTEGER NOT NULL);
		CREATE TABLE IF NOT EXISTS pinged (user_id TEXT NOT NULL, chapter TEXT NOT NULL, PRIMARY KEY (user_id, chapter));
	`)
	return &Link{db: db, clientID: clientID, clientSecret: clientSecret, redirect: publicURL + "/link/callback", discord: "https://discord.com", states: map[string]pending{}}, err
}

func (l *Link) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /link/start", l.start)
	mux.HandleFunc("GET /link/callback", l.callback)
	mux.HandleFunc("GET /link/ws", func(w http.ResponseWriter, r *http.Request) {
		userID := l.owner(r)
		if userID == "" {
			http.Error(w, "sign in again", http.StatusUnauthorized)
			return
		}
		l.Hub.serve(w, r, userID)
	})
	mux.HandleFunc("DELETE /link/session", func(w http.ResponseWriter, r *http.Request) {
		userID := l.owner(r)
		if userID == "" {
			return
		}
		if _, err := l.db.Exec(`DELETE FROM links WHERE user_id = ?`, userID); err != nil {
			log.Print(err)
			http.Error(w, "couldn't sign out", http.StatusInternalServerError)
			return
		}
		l.Hub.drop(userID)
	})
}

func random() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (l *Link) owner(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		return ""
	}
	var userID string
	err := l.db.QueryRow(`SELECT user_id FROM links WHERE token_hash = ?`, digest(token)).Scan(&userID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Print(err)
	}
	return userID
}

func (l *Link) start(w http.ResponseWriter, r *http.Request) {
	port, err := strconv.Atoi(r.URL.Query().Get("port"))
	nonce := r.URL.Query().Get("nonce")
	if err != nil || port < 1024 || port > 65535 || len(nonce) < 16 || len(nonce) > 128 {
		http.Error(w, "start the sign-in from NanoYomi", http.StatusBadRequest)
		return
	}
	if l.clientSecret == "" {
		http.Error(w, "sign-in isn't set up on the server yet", http.StatusServiceUnavailable)
		return
	}
	state := random()
	l.mu.Lock()
	for key, p := range l.states {
		if time.Now().After(p.expires) {
			delete(l.states, key)
		}
	}
	full := len(l.states) >= 1000
	if !full {
		l.states[state] = pending{port, nonce, time.Now().Add(5 * time.Minute)}
	}
	l.mu.Unlock()
	if full {
		http.Error(w, "too many sign-ins, try again shortly", http.StatusTooManyRequests)
		return
	}
	http.Redirect(w, r, l.discord+"/oauth2/authorize?"+url.Values{
		"client_id":     {l.clientID},
		"redirect_uri":  {l.redirect},
		"response_type": {"code"},
		"scope":         {"identify"},
		"state":         {state},
	}.Encode(), http.StatusFound)
}

func (l *Link) callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	l.mu.Lock()
	p, ok := l.states[q.Get("state")]
	delete(l.states, q.Get("state"))
	l.mu.Unlock()
	if !ok || time.Now().After(p.expires) {
		http.Error(w, "this sign-in expired, start again from NanoYomi", http.StatusBadRequest)
		return
	}
	back := url.Values{"nonce": {p.nonce}}
	if code := q.Get("code"); code == "" {
		back.Set("error", "cancelled")
	} else {
		userID, name, err := l.identify(code)
		if err != nil {
			log.Print(err)
			http.Error(w, "Discord didn't confirm the sign-in", http.StatusBadGateway)
			return
		}
		token := random()
		if _, err := l.db.Exec(`INSERT OR REPLACE INTO links VALUES (?, ?)`, userID, digest(token)); err != nil {
			log.Print(err)
			http.Error(w, "couldn't save the sign-in", http.StatusInternalServerError)
			return
		}
		l.Hub.drop(userID)
		back.Set("token", token)
		back.Set("name", name)
	}
	w.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(w, r, fmt.Sprintf("http://127.0.0.1:%d/discord?%s", p.port, back.Encode()), http.StatusFound)
}

func (l *Link) identify(code string) (string, string, error) {
	res, err := client.PostForm(l.discord+"/api/oauth2/token", url.Values{
		"client_id":     {l.clientID},
		"client_secret": {l.clientSecret},
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {l.redirect},
	})
	if err != nil {
		return "", "", err
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := decode(res, &token); err != nil {
		return "", "", err
	}
	ask, err := http.NewRequest("GET", l.discord+"/api/users/@me", nil)
	if err != nil {
		return "", "", err
	}
	ask.Header.Set("Authorization", "Bearer "+token.AccessToken)
	if res, err = client.Do(ask); err != nil {
		return "", "", err
	}
	var user struct{ ID, Username string }
	if err := decode(res, &user); err != nil {
		return "", "", err
	}
	if user.ID == "" {
		return "", "", errors.New("discord sent no user")
	}
	return user.ID, user.Username, nil
}

func decode(res *http.Response, into any) error {
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("discord answered %s", res.Status)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(into)
}
