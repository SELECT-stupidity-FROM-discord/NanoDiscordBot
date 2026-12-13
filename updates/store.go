package updates

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"sync"
)

type Channels struct {
	mu      sync.Mutex
	path    string
	byGuild map[string]string
}

func Load(path string) (*Channels, error) {
	c := &Channels{path: path, byGuild: map[string]string{}}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	return c, json.Unmarshal(data, &c.byGuild)
}

func (c *Channels) set(guildID, channelID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.byGuild[guildID] = channelID
	data, err := json.Marshal(c.byGuild)
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0o600)
}

func (c *Channels) all() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Collect(maps.Values(c.byGuild))
}
