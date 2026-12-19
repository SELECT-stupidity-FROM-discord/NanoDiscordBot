package catalogue

type request struct {
	ID       int      `json:"id"`
	Kind     string   `json:"kind,omitempty"`
	NSFW     bool     `json:"nsfw"`
	Page     int      `json:"page"`
	PerPage  int      `json:"per_page"`
	Category int64    `json:"category"`
	List     string   `json:"list,omitempty"`
	Keys     []string `json:"keys,omitempty"`
	Key      string   `json:"key,omitempty"`
	Exclude  string   `json:"exclude,omitempty"`
}

type reply struct {
	ID         int        `json:"id"`
	Page       int        `json:"page"`
	Pages      int        `json:"pages"`
	Total      int        `json:"total"`
	Items      []item     `json:"items"`
	Category   string     `json:"category"`
	Categories []category `json:"categories"`
	Titles     []title    `json:"titles"`
	Series     *series    `json:"series"`
	Stats      *tally     `json:"stats"`
	Fresh      []chapter  `json:"fresh"`
}

type item struct {
	Key      string   `json:"key"`
	Title    string   `json:"title"`
	Source   string   `json:"source"`
	Unread   int      `json:"unread"`
	CaughtUp bool     `json:"caught_up"`
	Read     *float64 `json:"read"`
	Note     string   `json:"note"`
	Cover    []byte   `json:"cover"`
}

type title struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	NSFW  bool   `json:"nsfw"`
}

type series struct {
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Source      string   `json:"source"`
	Status      string   `json:"status"`
	Author      string   `json:"author"`
	Genres      []string `json:"genres"`
	Description string   `json:"description"`
	Chapters    int      `json:"chapters"`
	Unread      int      `json:"unread"`
	Latest      string   `json:"latest"`
	At          string   `json:"at"`
	Cover       []byte   `json:"cover"`
}

type tally struct {
	Series     int     `json:"series"`
	Read       int     `json:"read"`
	Unread     int     `json:"unread"`
	Reading    int     `json:"reading"`
	CaughtUp   int     `json:"caught_up"`
	Categories []count `json:"categories"`
	Sources    []count `json:"sources"`
}

type count struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type chapter struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Chapter string `json:"chapter"`
}
