package github

import "testing"

func TestStarMilestones(t *testing.T) {
	for _, step := range []struct {
		action string
		stars  int
		posts  bool
	}{
		{"created", 49, false}, {"created", 50, true}, {"deleted", 49, false},
		{"created", 50, false}, {"created", 51, false}, {"deleted", 100, false}, {"created", 100, true},
	} {
		got := Embed("star", Payload{Action: step.action, Repository: Repo{Stars: step.stars}, Sender: User{Login: "fan"}})
		if got != nil && got.Author != nil {
			t.Errorf("milestone names %s", got.Author.Name)
		}
		if (got != nil) != step.posts {
			t.Errorf("%s at %d stars: posted %v", step.action, step.stars, got != nil)
		}
	}
}
