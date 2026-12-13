package github

import (
	"encoding/json"
	"os"
)

func loadSeen(path string) (map[string]bool, bool) {
	seen := map[string]bool{}
	data, err := os.ReadFile(path)
	return seen, err == nil && json.Unmarshal(data, &seen) == nil
}

func saveSeen(path string, seen map[string]bool) error {
	data, err := json.Marshal(seen)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func prune(seen map[string]bool, events []Event) map[string]bool {
	if len(seen) <= 1000 {
		return seen
	}
	kept := map[string]bool{}
	for _, e := range events {
		if seen[e.ID] {
			kept[e.ID] = true
		}
	}
	return kept
}
