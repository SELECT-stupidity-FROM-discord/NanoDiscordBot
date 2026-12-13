package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscBot/steal"
	"github.com/bwmarrin/discordgo"
)

func main() {
	cfg := loadConfig()
	s, err := discordgo.New("Bot " + cfg.discordToken)
	if err != nil {
		log.Fatal(err)
	}
	s.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages
	s.AddHandler(steal.OnInteraction)
	s.AddHandler(steal.OnReply)
	if err := s.Open(); err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	if _, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, "", steal.Commands); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
}
