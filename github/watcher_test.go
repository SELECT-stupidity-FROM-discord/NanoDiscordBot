package github

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestPublish(t *testing.T) {
	event := func(id, branch string) Event {
		return Event{ID: id, Type: "DeleteEvent", Payload: Payload{Ref: branch, RefType: "branch"}}
	}
	var sent []string
	var fail error
	send := func(m *discordgo.MessageEmbed) error {
		if fail == nil {
			sent = append(sent, m.Title)
		}
		return fail
	}
	c, seen, ctx := NewClient("", "o/r"), map[string]bool{}, context.Background()

	c.publish(ctx, []Event{event("1", "old")}, seen, false, send)
	fail = errors.New("discord down")
	c.publish(ctx, []Event{event("1", "old"), event("2", "new")}, seen, true, send)
	fail = nil
	c.publish(ctx, []Event{event("1", "old"), event("2", "new")}, seen, true, send)
	c.publish(ctx, []Event{event("2", "new")}, seen, true, send)

	if want := []string{"Deleted branch new"}; !slices.Equal(sent, want) {
		t.Fatalf("sent %v, want %v", sent, want)
	}
}
