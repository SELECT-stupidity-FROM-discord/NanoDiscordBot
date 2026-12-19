package updates

import (
	"database/sql"
	"errors"
	"log"

	_ "modernc.org/sqlite"
)

type Channels struct {
	db    *sql.DB
	table string
}

func Open(path string) (*Channels, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return (&Channels{db: db}).Table("channels")
}

func (c *Channels) Table(name string) (*Channels, error) {
	_, err := c.db.Exec(`CREATE TABLE IF NOT EXISTS ` + name + ` (guild_id TEXT PRIMARY KEY, channel_id TEXT NOT NULL)`)
	return &Channels{c.db, name}, err
}

func (c *Channels) DB() *sql.DB {
	return c.db
}

func (c *Channels) Close() error {
	return c.db.Close()
}

func (c *Channels) Set(guildID, channelID string) error {
	_, err := c.db.Exec(`INSERT OR REPLACE INTO `+c.table+` VALUES (?, ?)`, guildID, channelID)
	return err
}

func (c *Channels) Get(guildID string) string {
	var id string
	err := c.db.QueryRow(`SELECT channel_id FROM `+c.table+` WHERE guild_id = ?`, guildID).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Print(err)
	}
	return id
}

func (c *Channels) all() ([]string, error) {
	rows, err := c.db.Query(`SELECT channel_id FROM ` + c.table)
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
