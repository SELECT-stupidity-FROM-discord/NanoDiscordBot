package level

// opt turns leveling on or off for a user in every server; off deletes what was counted.
func (l *Levels) opt(userID string, enabled bool) (string, error) {
	if enabled {
		_, err := l.db.Exec(`DELETE FROM optouts WHERE user_id = ?`, userID)
		return "✅ Leveling is on for you.", err
	}
	// The opt-out goes in first, so a message arriving now cannot be counted again.
	if _, err := l.db.Exec(`INSERT OR IGNORE INTO optouts VALUES (?)`, userID); err != nil {
		return "", err
	}
	_, err := l.db.Exec(`DELETE FROM levels WHERE user_id = ?`, userID)
	return "✅ You're out. Your XP, level and message count are deleted in every server. I only keep your ID, so I don't start counting you again.\n`/leveling enabled:True` brings you back, starting from zero.", err
}

func (l *Levels) optedOut(userID string) (out bool, err error) {
	err = l.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM optouts WHERE user_id = ?)`, userID).Scan(&out)
	return out, err
}
