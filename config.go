package main

import (
	"cmp"
	"log"
	"os"
)

type config struct {
	discordToken, channelID, webhookSecret, addr string
}

func loadConfig() config {
	c := config{
		discordToken:  os.Getenv("DISCORD_TOKEN"),
		channelID:     os.Getenv("DISCORD_CHANNEL_ID"),
		webhookSecret: os.Getenv("GITHUB_WEBHOOK_SECRET"),
		addr:          cmp.Or(os.Getenv("ADDR"), ":8080"),
	}
	if c.discordToken == "" || c.channelID == "" || c.webhookSecret == "" {
		log.Fatal("set DISCORD_TOKEN, DISCORD_CHANNEL_ID and GITHUB_WEBHOOK_SECRET")
	}
	return c
}
