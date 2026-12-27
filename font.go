package ogimage

import "sort"

// fallbackGlyph is drawn for characters the font lacks.
const fallbackGlyph = '?'

// glyphIndex returns the glyph slot for r, or false when the font lacks it.
func glyphIndex(r rune) (int, bool) {
	i := sort.Search(len(fontCodepoints), func(i int) bool { return fontCodepoints[i] >= r })
	return i, i < len(fontCodepoints) && fontCodepoints[i] == r
}

// HasGlyph reports whether the built-in font can draw r.
func HasGlyph(r rune) bool {
	_, ok := glyphIndex(r)
	return ok
}

// glyphSlot returns the glyph slot for r, falling back to '?'.
func glyphSlot(r rune) int {
	if i, ok := glyphIndex(r); ok {
		return i
	}
	i, _ := glyphIndex(fallbackGlyph)
	return i
}

// glyphPixel reports whether font pixel (x, y) of glyph slot is set. With bold, the pixel
// also counts as set when one of the two pixels to its left is, which thickens vertical
// strokes.
func glyphPixel(slot, x, y int, bold bool) bool {
	if x < 0 || y < 0 || x >= fontCellW || y >= fontCellH {
		return false
	}
	// Pixel x is bit 31 - x, so pixels x - 1 and x - 2 are the next two bits up.
	bits := uint64(1)
	if bold {
		bits = 7
	}
	return uint64(fontRows[slot*fontCellH+y])&(bits<<(31-x)) != 0
}
