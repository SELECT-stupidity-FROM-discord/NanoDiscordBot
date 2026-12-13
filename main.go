package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/github"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/help"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/steal"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/updates"
	"github.com/bwmarrin/discordgo"
)

func main() {
	started := time.Now()
	cfg := loadConfig()
	s, err := discordgo.New("Bot " + cfg.discordToken)
	if err != nil {
		log.Fatal(err)
	}
	s.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages
	s.AddHandler(steal.OnInteraction)
	s.AddHandler(steal.OnReply)
	channels, err := updates.Open("bot.db")
	if err != nil {
		log.Fatal(err)
	}
	defer channels.Close()
	s.AddHandler(channels.OnInteraction)
	if err := s.Open(); err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	registered, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, "", append(steal.Commands, updates.Command, help.Command))
	if err != nil {
		log.Fatal(err)
	}
	ids := map[string]string{}
	for _, command := range registered {
		ids[command.Name] = command.ID
	}
	icon, err := help.Icon(s, s.State.User.ID)
	if err != nil {
		log.Print(err)
	}
	s.AddHandler((&help.Help{Commands: ids, Channel: channels.Get, Icon: icon, Started: started}).OnInteraction)

	mux := http.NewServeMux()
	mux.Handle("POST /github", github.Handler(cfg.webhookSecret, func(m *discordgo.MessageEmbed) error {
		return channels.Send(s, m)
	}))
	server := &http.Server{Addr: cfg.addr, Handler: mux, ReadTimeout: 15 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	context.AfterFunc(ctx, func() {
		timeout, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		server.Shutdown(timeout)
		close(done)
	})
	log.Printf("listening on %s", cfg.addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-done
}
