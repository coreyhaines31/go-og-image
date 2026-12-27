package ogimage

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
)

func card(t *testing.T, title, bg string) Card {
	t.Helper()
	b := mustColor(t, bg)
	return Card{Title: title, BG: b, FG: ReadableOn(b)}
}

func rgbAt(px []byte, x, y int) RGB {
	i := (y*Width + x) * 4
	return RGB{px[i], px[i+1], px[i+2]}
}

func pngOf(t *testing.T, c Card) []byte {
	t.Helper()
	b, err := EncodePNG(Draw(c).Pixels)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// inkBox returns the bounding box of pixels that differ from bg.
func inkBox(px []byte, bg RGB) image.Rectangle {
	// A literal, since image.Rect would swap the empty starting corners.
	r := image.Rectangle{Min: image.Pt(Width, Height)}
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			if rgbAt(px, x, y) != bg {
				r.Min.X, r.Min.Y = min(r.Min.X, x), min(r.Min.Y, y)
				r.Max.X, r.Max.Y = max(r.Max.X, x), max(r.Max.Y, y)
			}
		}
	}
	return r
}

func TestEncodePNGWritesAValid1200x630PNG(t *testing.T) {
	b := pngOf(t, card(t, "Ship faster with fewer meetings", "#0f172a"))
	if !bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("bad PNG signature")
	}
	// The signature is followed by an IHDR chunk of length 13 holding width and height.
	if binary.BigEndian.Uint32(b[8:]) != 13 || string(b[12:16]) != "IHDR" {
		t.Fatal("IHDR is not the first chunk")
	}
	if w, h := binary.BigEndian.Uint32(b[16:]), binary.BigEndian.Uint32(b[20:]); w != 1200 || h != 630 {
		t.Fatalf("size %dx%d", w, h)
	}
	if string(b[len(b)-8:len(b)-4]) != "IEND" {
		t.Fatal("IEND is not the last chunk")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width != 1200 || cfg.Height != 630 {
		t.Fatalf("DecodeConfig = %+v, %v", cfg, err)
	}
}

func TestEncodePNGRejectsTheWrongNumberOfPixels(t *testing.T) {
	if _, err := EncodePNG(make([]byte, 16)); err == nil {
		t.Fatal("EncodePNG accepted 16 bytes")
	}
}

func decodedRGB(t *testing.T, b []byte) []RGB {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, Width, Height) {
		t.Fatalf("bounds %v", img.Bounds())
	}
	out := make([]RGB, 0, Width*Height)
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a != 0xffff {
				t.Fatalf("pixel (%d, %d) is not opaque", x, y)
			}
			out = append(out, RGB{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)})
		}
	}
	return out
}

func TestPNGDecodesBackToExactlyTheDrawnPixels(t *testing.T) {
	d := Draw(card(t, "Round trip", "#fde047"))
	b, err := EncodePNG(d.Pixels)
	if err != nil {
		t.Fatal(err)
	}
	got := decodedRGB(t, b)
	for i, c := range got {
		if want := rgbAt(d.Pixels, i%Width, i/Width); c != want {
			t.Fatalf("pixel %d = %v, want %v", i, c, want)
		}
	}
}

func TestDifferentTitlesDifferentImagesSameTitleSameBytes(t *testing.T) {
	a := pngOf(t, card(t, "Pricing that scales with you", "#1e40af"))
	b := pngOf(t, card(t, "Pricing that scales with your team", "#1e40af"))
	a2 := pngOf(t, card(t, "Pricing that scales with you", "#1e40af"))
	if bytes.Equal(a, b) {
		t.Error("different titles gave the same PNG")
	}
	if !bytes.Equal(a, a2) {
		t.Error("the same title gave different PNG bytes")
	}
}

func TestDrawsBackgroundAccentBarAndTextInTheChosenColor(t *testing.T) {
	bg, fg, accent := mustColor(t, "#14532d"), mustColor(t, "#fef08a"), mustColor(t, "#f97316")
	d := Draw(Card{Title: "MMMM", BG: bg, FG: fg, Accent: &accent})
	if c := rgbAt(d.Pixels, 0, Height-1); c != bg {
		t.Errorf("corner = %v, want background %v", c, bg)
	}
	if c := rgbAt(d.Pixels, Width/2, 3); c != accent {
		t.Errorf("top edge = %v, want accent %v", c, accent)
	}
	if c := rgbAt(d.Pixels, Width/2, AccentHeight); c != bg {
		t.Errorf("below the accent bar = %v, want background %v", c, bg)
	}
	solid := 0
	for i := 0; i < Width*Height; i++ {
		if rgbAt(d.Pixels, i%Width, i/Width) == fg {
			solid++
		}
	}
	if solid <= 1000 {
		t.Errorf("only %d pixels in the text color", solid)
	}
}

func TestAutoTextColorIsDarkOnALightBackground(t *testing.T) {
	d := Draw(card(t, "Light mode", "#f8fafc"))
	for i := 0; i < Width*Height; i++ {
		if rgbAt(d.Pixels, i%Width, i/Width) == Dark {
			return
		}
	}
	t.Error("no pixel in the dark text color")
}

func TestLongTitleWrapsInsideTheMargins(t *testing.T) {
	bg := RGB{0, 0, 0}
	title := "The complete guide to writing landing page headlines that convert visitors into customers without sounding like every other SaaS homepage"
	d := Draw(Card{Title: title, Subtitle: "With 40 before and after examples", Label: "example.com/blog", BG: bg, FG: Light})
	if d.Truncated {
		t.Error("title was truncated")
	}
	box := inkBox(d.Pixels, bg)
	if box.Min.X < PadX || box.Max.X >= Width-PadX || box.Min.Y < PadY || box.Max.Y >= Height-PadY {
		t.Errorf("ink box %v leaves the margins", box)
	}
}

func TestCenteredLinesAreSymmetricAboutTheMiddle(t *testing.T) {
	bg := RGB{0, 0, 0}
	d := Draw(Card{Title: "HH", BG: bg, FG: Light, Align: AlignCenter})
	box := inkBox(d.Pixels, bg)
	left, right := box.Min.X, Width-1-box.Max.X
	if diff := left - right; diff > 8 || diff < -8 {
		t.Errorf("left margin %d, right margin %d", left, right)
	}
}

func TestTextThatCannotFitIsReportedAsTruncated(t *testing.T) {
	if d := Draw(card(t, strings.Repeat("words ", 90), "#222222")); !d.Truncated || d.TitleSize != 48 {
		t.Errorf("truncated %v, title size %d", d.Truncated, d.TitleSize)
	}
	// A label that needs a second line is cut too.
	if d := Draw(Card{Title: "Hi", Label: strings.Repeat("label ", 40), BG: RGB{}, FG: Light}); !d.Truncated {
		t.Error("a long label was not reported as truncated")
	}
}

// TestMatchesBloodPixels draws the card from blood-og-image's golden fixture and checks that
// every pixel matches the PNG the Blood version wrote.
func TestMatchesBloodPixels(t *testing.T) {
	want, err := os.ReadFile("testdata/blood-launch-week.png")
	if err != nil {
		t.Fatal(err)
	}
	bg, accent := mustColor(t, "#1e40af"), mustColor(t, "#facc15")
	d := Draw(Card{
		Title: "Launch week: five features in five days", Subtitle: "Day 1: a faster dashboard",
		Label: "acme.dev", BG: bg, FG: ReadableOn(bg), Accent: &accent,
	})
	diff := 0
	for i, c := range decodedRGB(t, want) {
		if c != rgbAt(d.Pixels, i%Width, i/Width) {
			diff++
		}
	}
	if diff != 0 {
		t.Errorf("%d pixels differ from the Blood version", diff)
	}
}
