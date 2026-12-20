package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

func register(s *discordgo.Session, db *sql.DB, appID string, commands []*discordgo.ApplicationCommand) (map[string]string, error) {
	data, err := json.Marshal(commands)
	if err != nil {
		return nil, err
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(append(data, appID...)))
	ids, err := saved(db)
	if err != nil || ids[""] == sum {
		return ids, err
	}
	registered, err := s.ApplicationCommandBulkOverwrite(appID, "", commands)
	if err != nil {
		return nil, err
	}
	log.Printf("registered %d commands", len(registered))
	ids = map[string]string{"": sum}
	for _, command := range registered {
		ids[command.Name] = command.ID
	}
	return ids, save(db, ids)
}

func saved(db *sql.DB) (map[string]string, error) {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS commands (name TEXT PRIMARY KEY, id TEXT NOT NULL)`); err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT name, id FROM commands`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := map[string]string{}
	for rows.Next() {
		var name, id string
		if err := rows.Scan(&name, &id); err != nil {
			return nil, err
		}
		ids[name] = id
	}
	return ids, rows.Err()
}

func save(db *sql.DB, ids map[string]string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM commands`); err != nil {
		return err
	}
	for name, id := range ids {
		if _, err := tx.Exec(`INSERT INTO commands VALUES (?, ?)`, name, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
