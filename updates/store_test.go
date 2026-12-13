package updates

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestChannelsSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bot.db")
	channels, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range [][2]string{{"guild", "old"}, {"guild", "new"}, {"other", "second"}} {
		if err := channels.Set(set[0], set[1]); err != nil {
			t.Fatal(err)
		}
	}
	other, err := channels.Table("welcome")
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Set("guild", "hello"); err != nil {
		t.Fatal(err)
	}
	if err := channels.Close(); err != nil {
		t.Fatal(err)
	}
	reloaded, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reloaded.Close()
	if one, none := reloaded.Get("guild"), reloaded.Get("missing"); one != "new" || none != "" {
		t.Fatalf("got %q and %q", one, none)
	}
	got, err := reloaded.all()
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if want := []string{"new", "second"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
