package level

import (
	"log"
	"sync"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	"github.com/bwmarrin/discordgo"
)

type entry struct {
	user        string
	rank, total int
}

func (l *Levels) top(guildID string) ([]entry, error) {
	rows, err := l.db.Query(`SELECT user_id, xp, RANK() OVER (ORDER BY xp DESC) FROM levels WHERE guild_id = ? ORDER BY xp DESC, user_id LIMIT 10`, guildID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.user, &e.total, &e.rank); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// faces looks up the name and photo of everyone on the board at once.
func faces(s *discordgo.Session, guildID, viewerID string, entries []entry) []row {
	rows := make([]row, len(entries))
	var wait sync.WaitGroup
	for i, e := range entries {
		wait.Add(1)
		go func() {
			defer wait.Done()
			m := member(s, guildID, e.user)
			avatar, err := canvas.Avatar(m.AvatarURL("128"))
			if err != nil {
				log.Print(err)
			}
			rows[i] = row{e.rank, e.total, named(m.DisplayName(), m.User.Username), avatar, e.user == viewerID}
		}()
	}
	wait.Wait()
	return rows
}

// member falls back to the bare account for someone who has left.
func member(s *discordgo.Session, guildID, userID string) *discordgo.Member {
	if found, err := s.State.Member(guildID, userID); err == nil {
		m := *found
		m.GuildID = guildID
		return &m
	}
	if m, err := s.GuildMember(guildID, userID); err == nil && m.User != nil {
		m.GuildID = guildID
		return m
	}
	user, err := s.User(userID)
	if err != nil {
		log.Print(err)
		user = &discordgo.User{ID: userID}
	}
	return &discordgo.Member{GuildID: guildID, User: user}
}
