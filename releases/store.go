package releases

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

type Store struct{ db *sql.DB }

func openStore(db *sql.DB) (*Store, error) {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS follows (user_id TEXT, series_id INTEGER, PRIMARY KEY (user_id, series_id));
		CREATE TABLE IF NOT EXISTS release_feeds (guild_id TEXT, adult INTEGER, channel_id TEXT NOT NULL, PRIMARY KEY (guild_id, adult));
		CREATE TABLE IF NOT EXISTS release_cursor (id INTEGER PRIMARY KEY CHECK (id = 1), last INTEGER NOT NULL);
		CREATE TABLE IF NOT EXISTS notified (user_id TEXT, series_id INTEGER, chapter TEXT, at INTEGER NOT NULL, PRIMARY KEY (user_id, series_id, chapter))`)
	if err != nil {
		return nil, err
	}
	var old int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'release_channels'`).Scan(&old); err != nil || old == 0 {
		return &Store{db}, err
	}
	_, err = db.Exec(`INSERT OR IGNORE INTO release_feeds SELECT guild_id, 0, channel_id FROM release_channels; DROP TABLE release_channels`)
	return &Store{db}, err
}

func (s *Store) follow(userID string, seriesID int64) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO follows VALUES (?, ?)`, userID, seriesID)
	return err
}

func (s *Store) unfollow(userID string, seriesID int64) error {
	_, err := s.db.Exec(`DELETE FROM follows WHERE user_id = ? AND series_id = ?`, userID, seriesID)
	return err
}

func (s *Store) followers(seriesID int64) ([]string, error) {
	rows, err := s.db.Query(`SELECT user_id FROM follows WHERE series_id = ?`, seriesID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		users = append(users, id)
	}
	return users, rows.Err()
}

func (s *Store) setChannel(guildID string, adult bool, channelID string) error {
	if channelID == "" {
		_, err := s.db.Exec(`DELETE FROM release_feeds WHERE guild_id = ? AND adult = ?`, guildID, adult)
		return err
	}
	_, err := s.db.Exec(`INSERT OR REPLACE INTO release_feeds VALUES (?, ?, ?)`, guildID, adult, channelID)
	return err
}

type feed struct {
	channel string
	adult   bool
}

func (s *Store) channels() ([]feed, error) {
	rows, err := s.db.Query(`SELECT channel_id, adult FROM release_feeds`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var found []feed
	for rows.Next() {
		var f feed
		if err := rows.Scan(&f.channel, &f.adult); err != nil {
			return nil, err
		}
		found = append(found, f)
	}
	return found, rows.Err()
}

func (s *Store) cursor() (last int64, ok bool, err error) {
	err = s.db.QueryRow(`SELECT last FROM release_cursor WHERE id = 1`).Scan(&last)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return last, err == nil, err
}

func (s *Store) setCursor(last int64) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO release_cursor VALUES (1, ?)`, last)
	return err
}

func plain(s string) string {
	return strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "~", `\~`, "`", "\\`", "|", `\|`, ">", `\>`, "[", `\[`, "]", `\]`, "#", `\#`).Replace(s)
}

func (s *Store) claim(userID string, seriesID int64, chapter string, now time.Time) (bool, error) {
	res, err := s.db.Exec(`INSERT OR IGNORE INTO notified VALUES (?, ?, ?, ?)`, userID, seriesID, chapter, now.Unix())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) forget(before time.Time) error {
	_, err := s.db.Exec(`DELETE FROM notified WHERE at < ?`, before.Unix())
	return err
}
