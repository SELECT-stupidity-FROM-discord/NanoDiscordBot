package github

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const (
	green  = 0x2ea043
	red    = 0xda3633
	purple = 0x8957e5
	blue   = 0x2f81f7
	grey   = 0x6e7681
)

var htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)

func (c *Client) Embed(ctx context.Context, e Event) *discordgo.MessageEmbed {
	m := c.describe(ctx, e)
	if m != nil {
		m.Title = clip(m.Title, 256)
		m.Description = clip(strings.TrimSpace(htmlComment.ReplaceAllString(m.Description, "")), 1000)
		m.Author = &discordgo.MessageEmbedAuthor{Name: e.Actor.Login, IconURL: e.Actor.AvatarURL}
		m.Timestamp = e.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	return m
}

func (c *Client) describe(ctx context.Context, e Event) *discordgo.MessageEmbed {
	p := e.Payload
	switch e.Type {
	case "PushEvent":
		return c.push(ctx, p)
	case "PullRequestEvent":
		return c.pull(ctx, p)
	case "PullRequestReviewEvent":
		if p.Action != "created" || p.Review.State == "commented" && p.Review.Body == "" {
			return nil
		}
		color := blue
		switch p.Review.State {
		case "approved":
			color = green
		case "changes_requested":
			color = red
		}
		title := fmt.Sprintf("Review (%s) on %s", strings.ReplaceAll(p.Review.State, "_", " "), c.label(ctx, p.PullRequest))
		return embed(title, p.Review.HTMLURL, p.Review.Body, color)
	case "PullRequestReviewCommentEvent":
		if p.Action == "created" {
			return embed("Review comment on "+c.label(ctx, p.PullRequest), p.Comment.HTMLURL, "`"+p.Comment.Path+"`\n"+p.Comment.Body, blue)
		}
	case "IssueCommentEvent":
		if p.Action == "created" {
			return embed(fmt.Sprintf("Comment on #%d: %s", p.Issue.Number, p.Issue.Title), p.Comment.HTMLURL, p.Comment.Body, blue)
		}
	case "CommitCommentEvent":
		return embed(fmt.Sprintf("Comment on commit %.7s", p.Comment.CommitID), p.Comment.HTMLURL, p.Comment.Body, blue)
	case "IssuesEvent":
		colors := map[string]int{"opened": green, "reopened": green, "closed": purple}
		if color, ok := colors[p.Action]; ok {
			return embed(fmt.Sprintf("Issue %s: #%d %s", p.Action, p.Issue.Number, p.Issue.Title), p.Issue.HTMLURL, p.Issue.Body, color)
		}
	case "CreateEvent":
		if p.RefType != "repository" {
			return embed(fmt.Sprintf("Created %s %s", p.RefType, p.Ref), c.web("tree/"+p.Ref), "", green)
		}
	case "DeleteEvent":
		return embed(fmt.Sprintf("Deleted %s %s", p.RefType, p.Ref), c.web("branches"), "", grey)
	case "ReleaseEvent":
		if p.Action == "published" {
			return embed("Release "+cmp.Or(p.Release.Name, p.Release.TagName), p.Release.HTMLURL, p.Release.Body, purple)
		}
	}
	return nil
}

func (c *Client) push(ctx context.Context, p Payload) *discordgo.MessageEmbed {
	branch := strings.TrimPrefix(p.Ref, "refs/heads/")
	var diff comparison
	if err := c.get(ctx, "compare/"+p.Before+"..."+p.Head, &diff); err != nil {
		log.Print(err)
		return embed("Pushed to "+branch, c.web("commit/"+p.Head), "", grey)
	}
	var body strings.Builder
	for _, commit := range diff.Commits[max(0, len(diff.Commits)-10):] {
		line, _, _ := strings.Cut(commit.Commit.Message, "\n")
		fmt.Fprintf(&body, "[`%.7s`](%s) %s\n", commit.SHA, c.web("commit/"+commit.SHA), clip(line, 72))
	}
	return embed(fmt.Sprintf("Pushed %d commit(s) to %s", diff.TotalCommits, branch), diff.HTMLURL, body.String(), grey)
}

func (c *Client) pull(ctx context.Context, p Payload) *discordgo.MessageEmbed {
	action := p.Action
	switch action {
	case "opened", "reopened", "closed", "merged":
	default:
		return nil
	}
	pr := c.pullRequest(ctx, p.PullRequest.Number)
	if action == "closed" && pr.Merged {
		action = "merged"
	}
	color, body := green, ""
	switch action {
	case "merged":
		color = purple
	case "closed":
		color = red
	default:
		body = pr.Body
	}
	return embed(fmt.Sprintf("PR %s: #%d %s", action, pr.Number, pr.Title), pr.HTMLURL, body, color)
}

func (c *Client) pullRequest(ctx context.Context, number int) Item {
	pr := Item{Number: number, HTMLURL: c.web(fmt.Sprintf("pull/%d", number))}
	if err := c.get(ctx, fmt.Sprintf("pulls/%d", number), &pr); err != nil {
		log.Print(err)
	}
	return pr
}

func (c *Client) label(ctx context.Context, item *Item) string {
	pr := c.pullRequest(ctx, item.Number)
	return fmt.Sprintf("#%d %s", pr.Number, pr.Title)
}

func (c *Client) web(path string) string {
	return "https://github.com/" + c.repo + "/" + path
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
