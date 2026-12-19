package welcome

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/SELECT-stupidity-FROM-discord/NanoDiscordBot/canvas"
	"golang.org/x/image/font"
)

func TestBanner(t *testing.T) {
	const path = "/System/Library/Fonts/Avenir Next.ttc"
	if _, err := os.Stat(path); err != nil {
		t.Skip("needs Avenir Next")
	}
	b, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if size, lines := b.wrap("Sora"); size != 92 || len(lines) != 1 {
		t.Errorf("short name: %v %q", size, lines)
	}
	for _, name := range []string{"SELECT stupidity FROM discord", "this_is_a_really_long_username", strings.Repeat("W", 32)} {
		size, lines := b.wrap(name)
		got := strings.ReplaceAll(strings.Join(lines, ""), " ", "")
		if len(lines) != 2 || got != strings.ReplaceAll(name, " ", "") {
			t.Errorf("%q wrapped as %q", name, lines)
		}
		for _, line := range lines {
			if font.MeasureString(canvas.Face(b.heavy, size), line).Ceil() > nameWidth {
				t.Errorf("%q is too wide", line)
			}
		}
	}
	if canvas.Covers(b.heavy, "ゆき") || !canvas.Covers(b.heavy, "Sora") {
		t.Error("glyph coverage check is wrong")
	}
	out, err := b.Render(image.NewRGBA(image.Rect(0, 0, 8, 8)), "ゆき", "yuki", 1248)
	if err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(out))
	if err != nil || got.Bounds().Size() != image.Pt(1200, 500) {
		t.Fatalf("bad banner: %v", err)
	}
}
