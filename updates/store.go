package updates

import (
	"database/sql"
	"errors"
	"log"

	_ "modernc.org/sqlite"
)

type Channels struct{ db *sql.DB }

func Open(path string) (*Channels, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS channels (guild_id TEXT PRIMARY KEY, channel_id TEXT NOT NULL)`)
	return &Channels{db}, err
}

func (c *Channels) Close() error {
	return c.db.Close()
}

func (c *Channels) set(guildID, channelID string) error {
	_, err := c.db.Exec(`INSERT OR REPLACE INTO channels VALUES (?, ?)`, guildID, channelID)
	return err
}

func (c *Channels) Get(guildID string) string {
	var id string
	err := c.db.QueryRow(`SELECT channel_id FROM channels WHERE guild_id = ?`, guildID).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Print(err)
	}
	return id
}

func (c *Channels) all() ([]string, error) {
	rows, err := c.db.Query(`SELECT channel_id FROM channels`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
