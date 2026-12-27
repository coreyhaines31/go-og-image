// Package ogimage draws 1200x630 Open Graph cards from a title, an optional subtitle and
// colors, and encodes them as PNG. It uses only the Go standard library and draws text with
// an embedded copy of the Spleen 32x64 bitmap font.
package ogimage

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"strings"
)

const (
	// Width is the Open Graph image width in pixels.
	Width = 1200
	// Height is the Open Graph image height in pixels.
	Height = 630
	// PadX is the left and right margin.
	PadX = 80
	// PadY is the top and bottom margin.
	PadY = 72
	// LabelSize is the cell height of the footer label.
	LabelSize = 32
	// AccentHeight is the height of the accent bar along the top edge.
	AccentHeight = 12
)

// ss is the number of samples per axis for anti-aliasing; each pixel averages ss*ss font
// samples.
const ss = 4

// Align says how each line sits between the side margins.
type Align int

const (
	// AlignLeft starts every line at the left margin.
	AlignLeft Align = iota
	// AlignCenter centers every line on the card.
	AlignCenter
)

// Card is everything that goes on one card. FG is the resolved title color.
type Card struct {
	Title    string
	Subtitle string
	Label    string
	BG       RGB
	FG       RGB
	// Accent, when set, is the color of a bar along the top edge.
	Accent *RGB
	Align  Align
}

// Drawn is a drawn card.
type Drawn struct {
	// Pixels holds straight RGBA pixels, Width*Height*4 bytes, top row first.
	Pixels []byte
	// Truncated reports that some text did not fit and was cut with an ellipsis.
	Truncated bool
	// TitleSize is the title cell height that was used.
	TitleSize int
}

func fillRect(px []byte, x0, y0, w, h int, c RGB) {
	for y := y0; y < min(y0+h, Height); y++ {
		for x := x0; x < min(x0+w, Width); x++ {
			i := (y*Width + x) * 4
			px[i], px[i+1], px[i+2], px[i+3] = c.R, c.G, c.B, 255
		}
	}
}

// drawGlyph draws glyph slot with its cell's top-left corner at (x0, y0), size pixels tall
// and size/2 wide, blending c over what is already there by coverage.
func drawGlyph(px []byte, slot, x0, y0, size int, c RGB, bold bool) {
	cw := size / 2
	for py := 0; py < size; py++ {
		y := y0 + py
		if y >= Height {
			break
		}
		for pxl := 0; pxl < cw; pxl++ {
			x := x0 + pxl
			if x >= Width {
				break
			}
			hits := 0
			for j := 0; j < ss; j++ {
				// Sample at the center of each sub-pixel, mapped into the 32x64 font cell.
				fy := ((py*ss+j)*2 + 1) * fontCellH / (size * ss * 2)
				for i := 0; i < ss; i++ {
					fx := ((pxl*ss+i)*2 + 1) * fontCellW / (cw * ss * 2)
					if glyphPixel(slot, fx, fy, bold) {
						hits++
					}
				}
			}
			if hits == 0 {
				continue
			}
			t := hits * 256 / (ss * ss)
			k := (y*Width + x) * 4
			px[k] = mixChannel(px[k], c.R, t)
			px[k+1] = mixChannel(px[k+1], c.G, t)
			px[k+2] = mixChannel(px[k+2], c.B, t)
		}
	}
}

func lineX(n, size int, align Align) int {
	if align != AlignCenter {
		return PadX
	}
	w := lineWidth(n, size)
	if w >= Width {
		return 0
	}
	return (Width - w) / 2
}

func drawLine(px []byte, line []rune, y, size int, c RGB, bold bool, align Align) {
	x := lineX(len(line), size, align)
	for i, r := range line {
		if r == ' ' {
			continue
		}
		drawGlyph(px, glyphSlot(r), x+i*advance(size), y, size, c, bold)
	}
}

// Draw renders card at 1200x630. Long titles wrap and shrink from 96px to 48px glyphs to
// fit; text that still does not fit is cut with an ellipsis and Truncated is set.
func Draw(card Card) Drawn {
	px := make([]byte, Width*Height*4)
	fillRect(px, 0, 0, Width, Height, card.BG)
	if card.Accent != nil {
		fillRect(px, 0, 0, Width, AccentHeight, *card.Accent)
	}
	muted := mix(card.FG, card.BG, 72)
	contentW := Width - 2*PadX
	contentH := Height - 2*PadY
	if strings.TrimSpace(card.Label) != "" {
		contentH -= 2 * LabelSize
	}
	l := fit(card.Title, card.Subtitle, contentW, contentH)
	truncated := l.truncated
	used := blockHeight(len(l.title), l.titleSize)
	if len(l.subtitle) > 0 {
		used += blockGap(l.titleSize) + blockHeight(len(l.subtitle), l.subtitleSize)
	}
	y := PadY + (contentH-min(used, contentH))/2
	for _, line := range l.title {
		drawLine(px, line, y, l.titleSize, card.FG, true, card.Align)
		y += l.titleSize + lineGap(l.titleSize)
	}
	if len(l.subtitle) > 0 {
		y += blockGap(l.titleSize) - lineGap(l.titleSize)
		for _, line := range l.subtitle {
			drawLine(px, line, y, l.subtitleSize, muted, false, card.Align)
			y += l.subtitleSize + lineGap(l.subtitleSize)
		}
	}
	if labels := wrap(card.Label, columns(contentW, LabelSize)); len(labels) > 0 {
		line := labels[0]
		if len(labels) > 1 {
			truncated = true
			line = ellipsize(line, columns(contentW, LabelSize))
		}
		drawLine(px, line, Height-PadY-LabelSize, LabelSize, muted, false, card.Align)
	}
	return Drawn{Pixels: px, Truncated: truncated, TitleSize: l.titleSize}
}

// EncodePNG encodes drawn pixels as a 1200x630 PNG. The same pixels always give the same
// bytes.
func EncodePNG(pixels []byte) ([]byte, error) {
	if len(pixels) != Width*Height*4 {
		return nil, fmt.Errorf("ogimage: got %d bytes of pixels, want %d", len(pixels), Width*Height*4)
	}
	img := &image.NRGBA{Pix: pixels, Stride: Width * 4, Rect: image.Rect(0, 0, Width, Height)}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
