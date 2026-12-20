package level

import (
	"bytes"
	"database/sql"
	"errors"
	"image"
	"image/png"
	"log"
	"math/rand/v2"
	"time"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	"github.com/bwmarrin/discordgo"
)

const (
	cooldown = time.Minute
	base     = 500
)

type Levels struct {
	db  *sql.DB
	Get func(guildID string) string
	Set func(guildID, channelID string) error
}

func New(db *sql.DB) (*Levels, error) {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS levels (guild_id TEXT, user_id TEXT, xp INTEGER NOT NULL, messages INTEGER NOT NULL, counted INTEGER NOT NULL, PRIMARY KEY (guild_id, user_id));
		CREATE TABLE IF NOT EXISTS optouts (user_id TEXT PRIMARY KEY)`)
	return &Levels{db: db}, err
}

func (l *Levels) OnMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.GuildID == "" || m.Member == nil || m.Author.Bot || m.Type != discordgo.MessageTypeDefault && m.Type != discordgo.MessageTypeReply {
		return
	}
	reached, err := l.award(m.GuildID, m.Author.ID, 15+rand.IntN(11), time.Now())
	if err != nil {
		log.Print(err)
	}
	if reached == 0 {
		return
	}
	member := *m.Member
	member.User, member.GuildID = m.Author, m.GuildID
	avatar, err := canvas.Avatar(member.AvatarURL("256"))
	if err != nil {
		log.Print(err)
	}
	l.announce(s, m.GuildID, m.ChannelID, notice(avatar, named(member.DisplayName(), m.Author.Username), reached))
}

// announce posts in the chosen channel, or where the level was reached if there is none or it fails.
func (l *Levels) announce(s *discordgo.Session, guildID, from string, card image.Image) {
	channels := []string{from}
	if chosen := l.Get(guildID); chosen != "" && chosen != from {
		channels = []string{chosen, from}
	}
	for _, channelID := range channels {
		file, err := attach("level-up.png", card)
		if err == nil {
			_, err = s.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{Files: []*discordgo.File{file}})
		}
		if err == nil {
			return
		}
		log.Print(err)
	}
}

// award counts a message and returns the level it reached, or 0.
func (l *Levels) award(guildID, userID string, gain int, now time.Time) (int, error) {
	var xp int
	err := l.db.QueryRow(`INSERT INTO levels SELECT ?, ?, ?, 1, ? WHERE NOT EXISTS (SELECT 1 FROM optouts WHERE user_id = ?)
		ON CONFLICT DO UPDATE SET xp = xp + excluded.xp, messages = messages + 1, counted = excluded.counted WHERE excluded.counted - counted >= ?
		RETURNING xp`, guildID, userID, gain, now.Unix(), userID, int(cooldown.Seconds())).Scan(&xp)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = l.db.Exec(`UPDATE levels SET messages = messages + 1 WHERE guild_id = ? AND user_id = ?`, guildID, userID)
		return 0, err
	}
	if err != nil {
		return 0, err
	}
	before, _, _ := progress(xp - gain)
	if level, _, _ := progress(xp); level > before {
		return level, nil
	}
	return 0, nil
}

func (l *Levels) stats(guildID, userID string) (s stats, err error) {
	err = l.db.QueryRow(`SELECT xp, messages, 1 + (SELECT COUNT(*) FROM levels AS other WHERE other.guild_id = mine.guild_id AND other.xp > mine.xp)
		FROM levels AS mine WHERE guild_id = ? AND user_id = ?`, guildID, userID).Scan(&s.total, &s.messages, &s.rank)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	s.level, s.xp, s.needed = progress(s.total)
	return s, err
}

// progress splits total XP into the level, the XP into it, and the XP that level takes.
func progress(total int) (level, xp, needed int) {
	for needed = base; total >= needed; needed = 5*level*level + 50*level + base {
		total -= needed
		level++
	}
	return level, total, needed
}

func attach(name string, img image.Image) (*discordgo.File, error) {
	var out bytes.Buffer
	err := png.Encode(&out, img)
	return &discordgo.File{Name: name, ContentType: "image/png", Reader: &out}, err
}
