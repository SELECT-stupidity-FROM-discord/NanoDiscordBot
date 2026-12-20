package releases

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	api        = "https://api.mangaupdates.com/v1"
	keepSeries = 12 * time.Hour
)

type group struct{ Name, URL string }

type release struct {
	ID, SeriesID, Time     int64
	Pos                    int
	Title, Volume, Chapter string
	Date                   string
	Groups                 []group
	URL                    string
}

type series struct {
	ID                            int64
	Title, Type, Year, Cover, URL string
	Genres                        []string
	Rating                        float64
	Art                           []byte
}

func (s series) adult() bool {
	return slices.ContainsFunc(s.Genres, func(genre string) bool {
		return genre == "Adult" || genre == "Hentai" || genre == "Smut"
	})
}

type MU struct {
	base   string
	client *http.Client
	mu     sync.Mutex
	known  map[int64]remembered
}

type remembered struct {
	series series
	until  time.Time
}

func NewMU() *MU {
	return &MU{base: api, client: &http.Client{Timeout: 15 * time.Second}, known: map[int64]remembered{}}
}

func (m *MU) call(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, m.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "NanoDiscordBot")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("mangaupdates %s: %s", path, res.Status)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(out)
}

func text(raw json.RawMessage) string {
	if s := strings.Trim(string(raw), `"`); s != "null" {
		return s
	}
	return ""
}

type seriesJSON struct {
	ID     int64           `json:"series_id"`
	Title  string          `json:"title"`
	URL    string          `json:"url"`
	Type   string          `json:"type"`
	Year   json.RawMessage `json:"year"`
	Rating json.RawMessage `json:"bayesian_rating"`
	Image  *struct {
		URL struct {
			Original string `json:"original"`
		} `json:"url"`
	} `json:"image"`
	Genres []struct {
		Genre string `json:"genre"`
	} `json:"genres"`
}

func (j seriesJSON) series() series {
	s := series{ID: j.ID, Title: j.Title, URL: j.URL, Type: j.Type, Year: text(j.Year)}
	s.Rating, _ = strconv.ParseFloat(text(j.Rating), 64)
	if j.Image != nil {
		s.Cover = j.Image.URL.Original
	}
	for _, g := range j.Genres {
		s.Genres = append(s.Genres, g.Genre)
	}
	return s
}

func (m *MU) Releases() ([]release, error) {
	var page struct {
		Results []struct {
			Record struct {
				ID      int64           `json:"id"`
				Title   string          `json:"title"`
				Volume  json.RawMessage `json:"volume"`
				Chapter json.RawMessage `json:"chapter"`
				Date    string          `json:"release_date"`
				Groups  []struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"groups"`
				Added struct {
					Timestamp int64 `json:"timestamp"`
				} `json:"time_added"`
			} `json:"record"`
			Metadata struct {
				Series struct {
					ID  int64  `json:"series_id"`
					URL string `json:"url"`
				} `json:"series"`
			} `json:"metadata"`
		} `json:"results"`
	}
	if err := m.call("GET", "/releases/days?include_metadata=true", nil, &page); err != nil {
		return nil, err
	}
	var list []release
	for pos, item := range page.Results {
		r := item.Record
		found := release{ID: r.ID, Pos: pos, SeriesID: item.Metadata.Series.ID, Time: r.Added.Timestamp, Title: r.Title, Date: r.Date, Volume: text(r.Volume), Chapter: text(r.Chapter), URL: item.Metadata.Series.URL}
		for _, g := range r.Groups {
			found.Groups = append(found.Groups, group{g.Name, g.URL})
		}
		list = append(list, found)
	}
	slices.SortFunc(list, func(a, b release) int { return int(a.ID - b.ID) })
	return list, nil
}

func (m *MU) Series(id int64) (series, error) {
	m.mu.Lock()
	known, ok := m.known[id]
	m.mu.Unlock()
	if ok && time.Now().Before(known.until) {
		return known.series, nil
	}
	var j seriesJSON
	if err := m.call("GET", "/series/"+strconv.FormatInt(id, 10), nil, &j); err != nil {
		return series{}, err
	}
	found := j.series()
	found.Art = m.art(found.Cover)
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, old := range m.known {
		if time.Now().After(old.until) {
			delete(m.known, key)
		}
	}
	m.known[id] = remembered{found, time.Now().Add(keepSeries)}
	return found, nil
}

func (m *MU) art(url string) []byte {
	if url == "" {
		return nil
	}
	res, err := m.client.Get(url)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil
	}
	shrunk, err := shrink(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		log.Print(err)
	}
	return shrunk
}

func (m *MU) cached(id int64) (series, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	known, ok := m.known[id]
	return known.series, ok
}

func (m *MU) Search(query string) (found []series, total int, err error) {
	var page struct {
		Total   int `json:"total_hits"`
		Results []struct {
			Record seriesJSON `json:"record"`
		} `json:"results"`
	}
	if err := m.call("POST", "/series/search", map[string]any{"search": query}, &page); err != nil {
		return nil, 0, err
	}
	for _, item := range page.Results {
		found = append(found, item.Record.series())
	}
	return found, page.Total, nil
}
