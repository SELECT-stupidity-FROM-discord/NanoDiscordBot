package github

type Payload struct {
	Action      string   `json:"action"`
	Ref         string   `json:"ref"`
	RefType     string   `json:"ref_type"`
	Compare     string   `json:"compare"`
	Forced      bool     `json:"forced"`
	Commits     []Commit `json:"commits"`
	Sender      User     `json:"sender"`
	Repository  Repo     `json:"repository"`
	PullRequest *Item    `json:"pull_request"`
	Issue       *Item    `json:"issue"`
	Comment     *Comment `json:"comment"`
	Review      *Comment `json:"review"`
	Release     *Release `json:"release"`
}

type User struct {
	Login     string `json:"login"`
	AvatarURL string `json:"avatar_url"`
}

type Repo struct {
	FullName string `json:"full_name"`
	HTMLURL  string `json:"html_url"`
	Stars    int    `json:"stargazers_count"`
}

type Commit struct {
	ID      string `json:"id"`
	Message string `json:"message"`
	URL     string `json:"url"`
}

type Item struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
	Merged  bool   `json:"merged"`
	Head    struct {
		Repo Repo `json:"repo"`
	} `json:"head"`
}

type Comment struct {
	Body     string `json:"body"`
	HTMLURL  string `json:"html_url"`
	State    string `json:"state"`
	Path     string `json:"path"`
	CommitID string `json:"commit_id"`
}

type Release struct {
	Name    string `json:"name"`
	TagName string `json:"tag_name"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
}
