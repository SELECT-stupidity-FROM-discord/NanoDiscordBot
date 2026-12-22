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

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/catalogue"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/github"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/help"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/level"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/releases"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/steal"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/suggest"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/updates"
	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/welcome"
	"github.com/bwmarrin/discordgo"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		serveMCP()
		return
	}
	started := time.Now()
	cfg := loadConfig()
	s, err := discordgo.New("Bot " + cfg.discordToken)
	if err != nil {
		log.Fatal(err)
	}
	s.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages
	s.AddHandler(steal.OnInteraction)
	s.AddHandler(steal.OnReply)
	channels, err := updates.Open("bot.db?_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	defer channels.Close()
	s.AddHandler(channels.OnInteraction)
	levels, err := level.New(channels.DB())
	if err != nil {
		log.Fatal(err)
	}
	levelUps, err := channels.Table("levelup")
	if err != nil {
		log.Fatal(err)
	}
	levels.Get, levels.Set = levelUps.Get, levelUps.Set
	s.AddHandler(levels.OnMessage)
	s.AddHandler(levels.OnInteraction)
	feed, err := releases.New(channels.DB())
	if err != nil {
		log.Fatal(err)
	}
	s.AddHandler(feed.OnInteraction)
	ideas, err := suggest.New(channels.DB())
	if err != nil {
		log.Fatal(err)
	}
	s.AddHandler(ideas.OnInteraction)

	app, err := s.Application("@me")
	if err != nil {
		log.Fatal(err)
	}
	members := app.Flags&(1<<14|1<<15) != 0
	if members {
		s.Identify.Intents |= discordgo.IntentsGuildMembers
	} else {
		log.Print("joins are invisible: turn on Server Members Intent in the Developer Portal")
	}
	banner, err := welcome.Load("font.ttc")
	if err != nil {
		log.Fatal(err)
	}
	greetings, err := channels.Table("welcome")
	if err != nil {
		log.Fatal(err)
	}
	welcomer := &welcome.Welcomer{Banner: banner, Get: greetings.Get, Set: greetings.Set, Members: members}
	s.AddHandler(welcomer.OnInteraction)
	s.AddHandler(welcomer.OnJoin)
	link, err := catalogue.New(channels.DB(), app.ID, cfg.clientSecret, cfg.publicURL)
	if err != nil {
		log.Fatal(err)
	}
	s.AddHandler(link.OnEvent)

	if err := s.Open(); err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	commands := append(steal.Commands, updates.Command, welcome.Command, welcome.TestCommand, help.Command)
	commands = append(commands, level.Commands...)
	commands = append(commands, catalogue.Commands...)
	commands = append(commands, releases.Commands...)
	commands = append(commands, suggest.Command)
	for _, command := range commands {
		if command.IntegrationTypes == nil {
			command.IntegrationTypes = &[]discordgo.ApplicationIntegrationType{discordgo.ApplicationIntegrationGuildInstall}
		}
	}
	ids, err := register(s, app.ID, commands)
	if err != nil {
		log.Fatal(err)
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
	link.Routes(mux)
	server := &http.Server{Addr: cfg.addr, Handler: mux, ReadTimeout: 15 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go link.Watch(ctx, s)
	go feed.Watch(ctx, s)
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
