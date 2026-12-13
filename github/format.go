package github

import (
	"cmp"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	green  = 0x2ea043
	red    = 0xda3633
	purple = 0x8957e5
	blue   = 0x2f81f7
	grey   = 0x6e7681
	gold   = 0xe3b341
)

var (
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	milestones  sync.Map
)

func Embed(event string, p Payload) *discordgo.MessageEmbed {
	m := describe(event, p)
	if m != nil {
		m.Title = clip(m.Title, 256)
		m.Description = clip(strings.TrimSpace(htmlComment.ReplaceAllString(m.Description, "")), 2000)
		m.Timestamp = time.Now().Format(time.RFC3339)
		if event != "star" {
			m.Author = &discordgo.MessageEmbedAuthor{Name: p.Sender.Login, IconURL: p.Sender.AvatarURL}
		}
	}
	return m
}

func describe(event string, p Payload) *discordgo.MessageEmbed {
	switch event {
	case "push":
		return push(p)
	case "pull_request":
		return pull(p)
	case "pull_request_review":
		if p.Action != "submitted" || p.Review.State == "commented" && p.Review.Body == "" {
			return nil
		}
		color := blue
		switch p.Review.State {
		case "approved":
			color = green
		case "changes_requested":
			color = red
		}
		title := fmt.Sprintf("Review (%s) on %s", strings.ReplaceAll(p.Review.State, "_", " "), label(p.PullRequest))
		return embed(title, p.Review.HTMLURL, p.Review.Body, color)
	case "pull_request_review_comment":
		if p.Action == "created" {
			return embed("Review comment on "+label(p.PullRequest), p.Comment.HTMLURL, "`"+p.Comment.Path+"`\n"+p.Comment.Body, blue)
		}
	case "issue_comment":
		if p.Action == "created" {
			return embed("Comment on "+label(p.Issue), p.Comment.HTMLURL, p.Comment.Body, blue)
		}
	case "commit_comment":
		return embed(fmt.Sprintf("Comment on commit %.7s", p.Comment.CommitID), p.Comment.HTMLURL, p.Comment.Body, blue)
	case "issues":
		colors := map[string]int{"opened": green, "reopened": green, "closed": purple}
		if color, ok := colors[p.Action]; ok {
			return embed("Issue "+p.Action+": "+label(p.Issue), p.Issue.HTMLURL, p.Issue.Body, color)
		}
	case "star":
		if stars := p.Repository.Stars; p.Action == "created" && stars%50 == 0 {
			if _, announced := milestones.LoadOrStore(stars, true); !announced {
				return embed(fmt.Sprintf("⭐ %s reached %d stars", p.Repository.FullName, stars), p.Repository.HTMLURL+"/stargazers", "", gold)
			}
		}
	case "create":
		return embed("Created "+p.RefType+" "+p.Ref, p.Repository.HTMLURL+"/tree/"+(&url.URL{Path: p.Ref}).EscapedPath(), "", green)
	case "delete":
		return embed("Deleted "+p.RefType+" "+p.Ref, p.Repository.HTMLURL+"/branches", "", grey)
	case "release":
		if p.Action == "published" {
			return embed("Release "+cmp.Or(p.Release.Name, p.Release.TagName), p.Release.HTMLURL, p.Release.Body, purple)
		}
	}
	return nil
}

func push(p Payload) *discordgo.MessageEmbed {
	branch, ok := strings.CutPrefix(p.Ref, "refs/heads/")
	if !ok || len(p.Commits) == 0 && !p.Forced {
		return nil
	}
	verb := "Pushed"
	if p.Forced {
		verb = "Force-pushed"
	}
	var body strings.Builder
	for _, c := range p.Commits[max(0, len(p.Commits)-10):] {
		line, _, _ := strings.Cut(c.Message, "\n")
		fmt.Fprintf(&body, "[`%.7s`](%s) %s\n", c.ID, c.URL, clip(line, 72))
	}
	return embed(fmt.Sprintf("%s %d commit(s) to %s", verb, len(p.Commits), branch), p.Compare, body.String(), grey)
}

func pull(p Payload) *discordgo.MessageEmbed {
	pr, action := p.PullRequest, p.Action
	color, body := green, ""
	switch {
	case action == "opened" || action == "reopened":
		body = pr.Body
	case action == "synchronize" && pr.Head.Repo.FullName != p.Repository.FullName:
		action, color = "updated", blue
	case action == "closed" && pr.Merged:
		action, color = "merged", purple
	case action == "closed":
		color = red
	default:
		return nil
	}
	return embed("PR "+action+": "+label(pr), pr.HTMLURL, body, color)
}

func label(item *Item) string {
	return fmt.Sprintf("#%d %s", item.Number, item.Title)
}

func embed(title, url, body string, color int) *discordgo.MessageEmbed {
	return &discordgo.MessageEmbed{Title: title, URL: url, Description: body, Color: color}
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
