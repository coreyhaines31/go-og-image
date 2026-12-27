package ogimage

// titleSizes lists the title cell heights to try, largest first. Glyph cells are half as
// wide as they are tall.
var titleSizes = [...]int{96, 88, 80, 72, 64, 56, 48}

// minSubtitleSize is the smallest subtitle cell height.
const minSubtitleSize = 32

// ellipsis is drawn at the end of a cut line.
const ellipsis = '…'

// layout says where text goes and how big it is.
type layout struct {
	titleSize, subtitleSize int
	title, subtitle         [][]rune
	// truncated reports that text was cut because it could not fit even at the smallest size.
	truncated bool
}

// lineGap is the gap between lines of one block, for a cell height of size.
func lineGap(size int) int { return size / 8 }

// blockGap is the gap between the title and the subtitle.
func blockGap(titleSize int) int { return titleSize / 3 }

// subtitleSizeFor returns the subtitle cell height that goes with a title cell height.
func subtitleSizeFor(titleSize int) int { return max(minSubtitleSize, titleSize/2) }

// blockHeight is the height of lines lines of cell height size, with gaps between them.
func blockHeight(lines, size int) int {
	if lines == 0 {
		return 0
	}
	return lines*size + (lines-1)*lineGap(size)
}

// advance is the distance from one glyph to the next at cell height size. Spleen cells
// carry wide side bearings, so glyphs advance by 7/8 of the cell width.
func advance(size int) int { return size * 7 / 16 }

// lineWidth is the pixel width of n glyphs at cell height size.
func lineWidth(n, size int) int {
	if n == 0 {
		return 0
	}
	return (n-1)*advance(size) + size/2
}

// columns returns how many glyphs of cell height size fit in width pixels, at least 1.
func columns(width, size int) int {
	if width < size/2 {
		return 1
	}
	return (width-size/2)/advance(size) + 1
}

func isSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\r' || r == '\u00a0' }

// wrap splits text into lines of at most cols runes. It breaks at spaces, keeps \n as a
// hard break, collapses runs of spaces and splits words longer than a line.
func wrap(text string, cols int) [][]rune {
	if cols <= 0 {
		panic("ogimage: wrap needs cols > 0")
	}
	var lines [][]rune
	var line, word []rune
	for _, r := range text + "\n" {
		if r != '\n' && !isSpace(r) {
			word = append(word, r)
			continue
		}
		if len(word) > 0 {
			if len(line) > 0 && len(line)+1+len(word) <= cols {
				line = append(line, ' ')
			} else if len(line) > 0 {
				lines, line = append(lines, line), nil
			}
			for _, w := range word {
				if len(line) == cols {
					lines, line = append(lines, line), nil
				}
				line = append(line, w)
			}
			word = word[:0]
		}
		if r == '\n' && len(line) > 0 {
			lines, line = append(lines, line), nil
		}
	}
	return lines
}

// ellipsize cuts line to at most cols runes ending in an ellipsis.
func ellipsize(line []rune, cols int) []rune {
	if cols <= 0 {
		panic("ogimage: ellipsize needs cols > 0")
	}
	out := append([]rune(nil), line[:min(len(line), cols-1)]...)
	// Drop trailing spaces so the ellipsis sits against the last word.
	for len(out) > 0 && out[len(out)-1] == ' ' {
		out = out[:len(out)-1]
	}
	return append(out, ellipsis)
}

func totalHeight(titleLines, titleSize, subtitleLines, subtitleSize int) int {
	h := blockHeight(titleLines, titleSize)
	if subtitleLines == 0 {
		return h
	}
	return h + blockGap(titleSize) + blockHeight(subtitleLines, subtitleSize)
}

// fit lays out title and subtitle in a width by height pixel box, using the largest title
// size in titleSizes at which every line fits. When none fits, it uses the smallest size,
// drops subtitle lines and then title lines, ends the last kept line with an ellipsis and
// sets truncated.
func fit(title, subtitle string, width, height int) layout {
	for _, size := range titleSizes {
		subSize := subtitleSizeFor(size)
		t := wrap(title, columns(width, size))
		s := wrap(subtitle, columns(width, subSize))
		if totalHeight(len(t), size, len(s), subSize) <= height {
			return layout{titleSize: size, subtitleSize: subSize, title: t, subtitle: s}
		}
	}
	size := titleSizes[len(titleSizes)-1]
	subSize := subtitleSizeFor(size)
	t := wrap(title, columns(width, size))
	s := wrap(subtitle, columns(width, subSize))
	truncated := false
	for len(s) > 0 && totalHeight(len(t), size, len(s), subSize) > height {
		s = s[:len(s)-1]
		truncated = true
	}
	if truncated && len(s) > 0 {
		s[len(s)-1] = ellipsize(s[len(s)-1], columns(width, subSize))
	}
	cutTitle := false
	for len(t) > 1 && totalHeight(len(t), size, len(s), subSize) > height {
		t = t[:len(t)-1]
		cutTitle = true
	}
	if cutTitle {
		t[len(t)-1] = ellipsize(t[len(t)-1], columns(width, size))
		truncated = true
	}
	return layout{titleSize: size, subtitleSize: subSize, title: t, subtitle: s, truncated: truncated}
}
