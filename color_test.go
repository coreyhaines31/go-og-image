package ogimage

import (
	"errors"
	"testing"
)

func mustColor(t *testing.T, s string) RGB {
	t.Helper()
	c, err := ParseColor(s)
	if err != nil {
		t.Fatalf("ParseColor(%q): %v", s, err)
	}
	return c
}

func TestParseColorLongAndShortWithOrWithoutHash(t *testing.T) {
	cases := map[string]RGB{
		"#1e40af": {0x1e, 0x40, 0xaf},
		"FFaa00":  {0xff, 0xaa, 0x00},
		"#0f8":    {0x00, 0xff, 0x88},
		" #ABC ":  {0xaa, 0xbb, 0xcc},
	}
	for in, want := range cases {
		if got := mustColor(t, in); got != want {
			t.Errorf("ParseColor(%q) = %v, want %v", in, got, want)
		}
	}
	if got := mustColor(t, " #ABC ").Hex(); got != "#aabbcc" {
		t.Errorf("Hex() = %q, want #aabbcc", got)
	}
}

func TestParseColorRejectsNonHex(t *testing.T) {
	for _, in := range []string{"", "#", "#12345", "#1234567", "#12345g", "blue", "##fff"} {
		if _, err := ParseColor(in); !errors.Is(err, ErrBadColor) {
			t.Errorf("ParseColor(%q) error = %v, want ErrBadColor", in, err)
		}
	}
}

func TestContrastMatchesWCAGReferenceValues(t *testing.T) {
	black, white := RGB{0, 0, 0}, RGB{255, 255, 255}
	if c := Contrast(black, white); c < 20.99 || c > 21.01 {
		t.Errorf("black on white = %v, want 21", c)
	}
	if c := Contrast(white, white); c != 1 {
		t.Errorf("white on white = %v, want 1", c)
	}
	// #777777 on white is 4.48:1, just under AA.
	if c := Contrast(RGB{0x77, 0x77, 0x77}, white); c < 4.47 || c > 4.49 {
		t.Errorf("#777 on white = %v, want 4.48", c)
	}
}

func TestReadableOnPicksTheHigherContrast(t *testing.T) {
	cases := map[string]RGB{
		"#0f172a": Light,
		"#1e40af": Light,
		"#ffffff": Dark,
		"#fde047": Dark,
		// Mid orange: dark text wins (about 7.6:1 against 2.5:1 for white).
		"#f97316": Dark,
	}
	for bg, want := range cases {
		if got := ReadableOn(mustColor(t, bg)); got != want {
			t.Errorf("ReadableOn(%s) = %v, want %v", bg, got, want)
		}
	}
}

func TestMixBlendsBetweenEndpoints(t *testing.T) {
	a, b := RGB{0, 100, 255}, RGB{255, 100, 0}
	if got := mix(a, b, 0); got != a {
		t.Errorf("mix(t=0) = %v", got)
	}
	if got := mix(a, b, 256); got != b {
		t.Errorf("mix(t=256) = %v", got)
	}
	if got := mix(a, b, 128); got != (RGB{128, 100, 128}) {
		t.Errorf("mix(t=128) = %v", got)
	}
}
