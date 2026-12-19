package main

import (
	"cmp"
	"log"
	"os"
)

type config struct {
	discordToken, webhookSecret, addr, clientSecret, publicURL string
}

func loadConfig() config {
	c := config{
		discordToken:  os.Getenv("DISCORD_TOKEN"),
		webhookSecret: os.Getenv("GITHUB_WEBHOOK_SECRET"),
		addr:          cmp.Or(os.Getenv("ADDR"), ":8080"),
		clientSecret:  os.Getenv("DISCORD_CLIENT_SECRET"),
		publicURL:     cmp.Or(os.Getenv("PUBLIC_URL"), "https://nano.shutbox.im"),
	}
	if c.discordToken == "" || c.webhookSecret == "" {
		log.Fatal("set DISCORD_TOKEN and GITHUB_WEBHOOK_SECRET")
	}
	return c
}
