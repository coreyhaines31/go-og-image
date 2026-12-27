package ogimage

import "testing"

func TestFindsASCIILatin1AndTypographicGlyphs(t *testing.T) {
	if i, ok := glyphIndex(' '); !ok || i != 0 {
		t.Errorf("glyphIndex(' ') = %d, %v", i, ok)
	}
	if i, ok := glyphIndex('A'); !ok || i != 'A'-0x20 {
		t.Errorf("glyphIndex('A') = %d, %v", i, ok)
	}
	for _, r := range []rune{'é', '’', '…', '€', '™'} {
		if !HasGlyph(r) {
			t.Errorf("HasGlyph(%q) = false", r)
		}
	}
	for _, r := range []rune{'中', '\x7f', '\n', 0x1f600} {
		if HasGlyph(r) {
			t.Errorf("HasGlyph(%q) = true", r)
		}
	}
	if glyphSlot('中') != glyphSlot('?') {
		t.Error("missing glyphs should fall back to '?'")
	}
}

func ink(slot int, bold bool) int {
	n := 0
	for y := 0; y < fontCellH; y++ {
		for x := 0; x < fontCellW; x++ {
			if glyphPixel(slot, x, y, bold) {
				n++
			}
		}
	}
	return n
}

func TestSpaceIsBlankAndCapitalIHasInkInItsMiddle(t *testing.T) {
	if n := ink(glyphSlot(' '), false); n != 0 {
		t.Errorf("space has %d inked pixels", n)
	}
	mid := 0
	for x := 0; x < fontCellW; x++ {
		if glyphPixel(glyphSlot('I'), x, 32, false) {
			mid++
		}
	}
	if mid == 0 {
		t.Error("capital I has no ink on row 32")
	}
	if glyphPixel(glyphSlot('I'), fontCellW, 32, true) || glyphPixel(glyphSlot('I'), 0, fontCellH, true) {
		t.Error("pixels outside the cell must be blank")
	}
}

func TestBoldAddsInkToTheRightOfEachStroke(t *testing.T) {
	l := glyphSlot('l')
	if regular, bold := ink(l, false), ink(l, true); bold <= regular {
		t.Errorf("bold ink %d <= regular ink %d", bold, regular)
	}
}
