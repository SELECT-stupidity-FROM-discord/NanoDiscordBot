package main

import (
	"database/sql"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

type discord func() string

func (d discord) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(d())), Header: http.Header{}, Request: r}, nil
}

func TestRegister(t *testing.T) {
	calls := 0
	s, err := discordgo.New("Bot test")
	if err != nil {
		t.Fatal(err)
	}
	s.Client = &http.Client{Transport: discord(func() string {
		calls++
		return `[{"id":"9","name":"rank"}]`
	})}
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()

	commands := []*discordgo.ApplicationCommand{{Name: "rank", Description: "one"}}
	for _, step := range []struct {
		description string
		calls       int
	}{{"one", 1}, {"one", 1}, {"two", 2}, {"two", 2}} {
		commands[0].Description = step.description
		ids, err := register(s, db, "1", commands)
		if err != nil || calls != step.calls || ids["rank"] != "9" {
			t.Fatalf("%q: %d calls, %v, %v", step.description, calls, ids, err)
		}
	}
}
