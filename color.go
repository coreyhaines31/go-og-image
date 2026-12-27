package ogimage

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// RGB is an opaque sRGB color.
type RGB struct {
	R, G, B uint8
}

// ErrBadColor reports text that is not a #rgb or #rrggbb hex color.
var ErrBadColor = errors.New("not a #rgb or #rrggbb hex color")

var (
	// Light is the text color used on dark backgrounds.
	Light = RGB{0xff, 0xff, 0xff}
	// Dark is the text color used on light backgrounds.
	Dark = RGB{0x11, 0x11, 0x11}
)

// MinContrast is the contrast ratio WCAG 2 asks for in normal-size text (AA).
const MinContrast = 4.5

func hexDigit(c byte) (uint8, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// ParseColor parses #rgb or #rrggbb, ignoring surrounding spaces. The # is optional.
func ParseColor(text string) (RGB, error) {
	t := strings.TrimPrefix(strings.TrimSpace(text), "#")
	var d [6]uint8
	if len(t) != 3 && len(t) != 6 {
		return RGB{}, fmt.Errorf("%q: %w", text, ErrBadColor)
	}
	for i := 0; i < len(t); i++ {
		v, ok := hexDigit(t[i])
		if !ok {
			return RGB{}, fmt.Errorf("%q: %w", text, ErrBadColor)
		}
		d[i] = v
	}
	if len(t) == 3 {
		return RGB{d[0] * 17, d[1] * 17, d[2] * 17}, nil
	}
	return RGB{d[0]*16 + d[1], d[2]*16 + d[3], d[4]*16 + d[5]}, nil
}

// Hex formats c as lowercase #rrggbb.
func (c RGB) Hex() string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func channelLuminance(v uint8) float64 {
	s := float64(v) / 255
	if s <= 0.04045 {
		return s / 12.92
	}
	return math.Pow((s+0.055)/1.055, 2.4)
}

// Luminance returns the WCAG 2 relative luminance of c, from 0 (black) to 1 (white).
func Luminance(c RGB) float64 {
	return 0.2126*channelLuminance(c.R) + 0.7152*channelLuminance(c.G) + 0.0722*channelLuminance(c.B)
}

// Contrast returns the WCAG 2 contrast ratio between a and b, from 1 to 21.
func Contrast(a, b RGB) float64 {
	la, lb := Luminance(a), Luminance(b)
	if la > lb {
		return (la + 0.05) / (lb + 0.05)
	}
	return (lb + 0.05) / (la + 0.05)
}

// ReadableOn picks Light or Dark, whichever contrasts more with bg.
func ReadableOn(bg RGB) RGB {
	if Contrast(Light, bg) >= Contrast(Dark, bg) {
		return Light
	}
	return Dark
}

// mix blends a toward b: t = 0 gives a, t = 256 gives b.
func mix(a, b RGB, t int) RGB {
	return RGB{mixChannel(a.R, b.R, t), mixChannel(a.G, b.G, t), mixChannel(a.B, b.B, t)}
}

// mixChannel blends one channel: t = 0 gives a, t = 256 gives b, rounding to nearest.
func mixChannel(a, b uint8, t int) uint8 {
	return uint8((int(a)*(256-t) + int(b)*t + 128) / 256)
}
