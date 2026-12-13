package github

import "time"

type Event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	Actor     User      `json:"actor"`
	Payload   Payload   `json:"payload"`
}

type User struct {
	Login     string `json:"login"`
	AvatarURL string `json:"avatar_url"`
}

type Payload struct {
	Action      string   `json:"action"`
	Ref         string   `json:"ref"`
	RefType     string   `json:"ref_type"`
	Before      string   `json:"before"`
	Head        string   `json:"head"`
	PullRequest *Item    `json:"pull_request"`
	Issue       *Item    `json:"issue"`
	Comment     *Comment `json:"comment"`
	Review      *Comment `json:"review"`
	Release     *Release `json:"release"`
}

type Item struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
	Merged  bool   `json:"merged"`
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

type comparison struct {
	HTMLURL      string `json:"html_url"`
	TotalCommits int    `json:"total_commits"`
	Commits      []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
		} `json:"commit"`
	} `json:"commits"`
}
