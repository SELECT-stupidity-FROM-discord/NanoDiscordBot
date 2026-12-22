package suggest

import "database/sql"

type item struct {
	id             int64
	category, text string
	status         int
}

type Store struct{ db *sql.DB }

func New(db *sql.DB) (*Store, error) {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS suggestions (id INTEGER PRIMARY KEY, user_id TEXT NOT NULL, category TEXT NOT NULL, text TEXT NOT NULL, status INTEGER NOT NULL DEFAULT 0)`)
	return &Store{db}, err
}

func (s *Store) add(userID, category, text string) error {
	_, err := s.db.Exec(`INSERT INTO suggestions (user_id, category, text) VALUES (?, ?, ?)`, userID, category, text)
	return err
}

func (s *Store) list(userID, category string, status int) ([]item, error) {
	rows, err := s.db.Query(`SELECT id, category, text, status FROM suggestions WHERE user_id = ? AND (? = '' OR category = ?) AND (? < 0 OR status = ?) ORDER BY category, status, id`, userID, category, category, status, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.category, &it.text, &it.status); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) mark(userID string, id int64, status int) (string, error) {
	var text string
	err := s.db.QueryRow(`UPDATE suggestions SET status = ? WHERE id = ? AND user_id = ? RETURNING text`, status, id, userID).Scan(&text)
	return text, err
}

func (s *Store) remove(userID string, id int64) (string, error) {
	var text string
	err := s.db.QueryRow(`DELETE FROM suggestions WHERE id = ? AND user_id = ? RETURNING text`, id, userID).Scan(&text)
	return text, err
}
