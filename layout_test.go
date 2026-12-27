package ogimage

import (
	"reflect"
	"strings"
	"testing"
)

func texts(lines [][]rune) []string {
	out := []string{}
	for _, l := range lines {
		out = append(out, string(l))
	}
	return out
}

func checkWrap(t *testing.T, text string, cols int, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := texts(wrap(text, cols)); !reflect.DeepEqual(got, want) {
		t.Errorf("wrap(%q, %d) = %q, want %q", text, cols, got, want)
	}
}

func TestWrapAtSpacesWithinTheColumnLimit(t *testing.T) {
	checkWrap(t, "The quick brown fox jumps over the lazy dog", 10,
		"The quick", "brown fox", "jumps over", "the lazy", "dog")
}

func TestWrapWordThatExactlyFillsTheLineStaysOnIt(t *testing.T) {
	checkWrap(t, "abcde fghij", 5, "abcde", "fghij")
	checkWrap(t, "ab cd", 5, "ab cd")
}

func TestWrapSplitsWordsLongerThanALine(t *testing.T) {
	checkWrap(t, "supercalifragilistic", 8, "supercal", "ifragili", "stic")
	checkWrap(t, "hi supercalifragilistic", 8, "hi", "supercal", "ifragili", "stic")
}

func TestWrapCollapsesSpacesAndHonorsNewlines(t *testing.T) {
	checkWrap(t, "  one   two  ", 20, "one two")
	checkWrap(t, "one\ntwo three", 20, "one", "two three")
	checkWrap(t, "one\t two\r\n\n\nthree", 20, "one two", "three")
	checkWrap(t, "", 20)
	checkWrap(t, " \n \n", 20)
}

func TestWrapCountsRunesNotBytes(t *testing.T) {
	checkWrap(t, "café crème brûlée", 10, "café crème", "brûlée")
}

func TestEllipsizeKeepsTheLineWithinTheLimit(t *testing.T) {
	cut := ellipsize(wrap("hello world", 20)[0], 7)
	if string(cut) != "hello…" || len(cut) > 7 {
		t.Errorf("ellipsize = %q", string(cut))
	}
	if got := string(ellipsize([]rune("hi"), 7)); got != "hi…" {
		t.Errorf("ellipsize short line = %q", got)
	}
}

func TestFitShortTitlesGetTheLargestSize(t *testing.T) {
	l := fit("Launch week", "", 1040, 486)
	if l.titleSize != 96 || l.truncated || len(l.title) != 1 {
		t.Errorf("fit = size %d, truncated %v, %d lines", l.titleSize, l.truncated, len(l.title))
	}
}

func TestFitLongTitlesShrinkAndWrapButKeepEveryWord(t *testing.T) {
	title := "How we cut our onboarding time in half by deleting three steps from the signup flow and moving billing after the first project"
	l := fit(title, "A short case study", 1040, 486)
	if l.truncated || l.titleSize >= 96 || len(l.title) < 2 {
		t.Fatalf("fit = size %d, truncated %v, %d lines", l.titleSize, l.truncated, len(l.title))
	}
	if joined := strings.Join(texts(l.title), " "); joined != title {
		t.Errorf("lines rejoin to %q", joined)
	}
	for _, line := range l.title {
		if len(line) > columns(1040, l.titleSize) {
			t.Errorf("line %q is longer than %d columns", string(line), columns(1040, l.titleSize))
		}
	}
}

func TestFitTextTooLongIsCutWithAnEllipsisAndFlagged(t *testing.T) {
	title := strings.Repeat("overflow ", 80)
	l := fit(title, "subtitle", 1040, 486)
	if !l.truncated || l.titleSize != 48 {
		t.Fatalf("fit = size %d, truncated %v", l.titleSize, l.truncated)
	}
	last := l.title[len(l.title)-1]
	if last[len(last)-1] != ellipsis {
		t.Errorf("last line %q does not end with an ellipsis", string(last))
	}
	if h := totalHeight(len(l.title), 48, len(l.subtitle), l.subtitleSize); h > 486 {
		t.Errorf("height %d > 486", h)
	}
}

func TestFitLongSubtitleIsCutBeforeTheTitle(t *testing.T) {
	l := fit("Short title", strings.Repeat("subtitle words ", 200), 1040, 486)
	if !l.truncated || len(l.title) != 1 || len(l.subtitle) == 0 {
		t.Fatalf("fit = truncated %v, %d title lines, %d subtitle lines", l.truncated, len(l.title), len(l.subtitle))
	}
	last := l.subtitle[len(l.subtitle)-1]
	if last[len(last)-1] != ellipsis {
		t.Errorf("last subtitle line %q does not end with an ellipsis", string(last))
	}
}

func TestColumnsIsTheMostGlyphsWhoseInkBoxFitsTheWidth(t *testing.T) {
	for _, size := range titleSizes {
		n := columns(1040, size)
		if lineWidth(n, size) > 1040 || lineWidth(n+1, size) <= 1040 {
			t.Errorf("columns(1040, %d) = %d", size, n)
		}
	}
	if columns(10, 96) != 1 {
		t.Error("columns must be at least 1")
	}
}
