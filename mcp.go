package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/suggest"
	"github.com/bwmarrin/discordgo"
)

func owner() string {
	s, err := discordgo.New("Bot " + os.Getenv("DISCORD_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}
	app, err := s.Application("@me")
	if err != nil {
		log.Fatal(err)
	}
	if app.Team != nil {
		return app.Team.OwnerID
	}
	return app.Owner.ID
}

func serveMCP() {
	db, err := sql.Open("sqlite", "bot.db?_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	ideas, err := suggest.New(db)
	if err != nil {
		log.Fatal(err)
	}
	if err := ideas.Serve(owner(), os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
