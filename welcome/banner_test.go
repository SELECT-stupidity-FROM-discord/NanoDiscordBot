package welcome

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"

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
	face, name := b.fit(strings.Repeat("Wide", 20))
	if font.MeasureString(face, name).Ceil() > nameWidth || !strings.HasSuffix(name, "…") {
		t.Errorf("long name not trimmed: %q", name)
	}
	if covers(b.heavy, "ゆき") || !covers(b.heavy, "Sora") {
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
