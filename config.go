package main

import (
	"cmp"
	"log"
	"os"
)

type config struct {
	discordToken, channelID, githubToken, repo, statePath string
}

func loadConfig() config {
	c := config{
		discordToken: os.Getenv("DISCORD_TOKEN"),
		channelID:    os.Getenv("DISCORD_CHANNEL_ID"),
		githubToken:  os.Getenv("GITHUB_TOKEN"),
		repo:         cmp.Or(os.Getenv("GITHUB_REPO"), "SELECT-stupidity-FROM-discord/NanoYomi"),
		statePath:    cmp.Or(os.Getenv("STATE_FILE"), "state.json"),
	}
	if c.discordToken == "" || c.channelID == "" {
		log.Fatal("set DISCORD_TOKEN and DISCORD_CHANNEL_ID")
	}
	return c
}
