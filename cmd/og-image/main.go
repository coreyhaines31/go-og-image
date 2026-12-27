// Command og-image writes a 1200x630 Open Graph PNG from a title, an optional subtitle and
// colors.
//
// It exits 0 on success and 2 on a bad flag or a file it cannot write. Warnings go to
// stderr. Run og-image --help for the flags.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	ogimage "github.com/coreyhaines31/go-og-image"
)

const version = "0.1.0"

const usage = `og-image ` + version + `
Writes a 1200x630 Open Graph PNG card.

Usage: og-image --title TEXT [options]

Options:
  -t, --title TEXT          headline; long titles wrap and shrink to fit
  -s, --subtitle TEXT       smaller line under the title
  -l, --label TEXT          footer text, such as your domain
  -b, --bg HEX              background or brand color, #rgb or #rrggbb (default #111827)
  -c, --text-color HEX      text color, or auto to pick black or white for contrast (default auto)
  -a, --accent HEX          draw a bar of this color along the top edge
      --align left|center   horizontal text alignment (default left)
  -o, --out PATH            where to write the PNG (default og.png)
  -h, --help                print this help
  -V, --version             print the version

Example:
  og-image --title "Launch week" --subtitle "Five features in five days" --bg "#1e40af" -o og.png
`

// optional is a string flag that remembers whether it was given.
type optional struct {
	value string
	set   bool
}

func (o *optional) String() string { return o.value }

func (o *optional) Set(s string) error {
	o.value, o.set = s, true
	return nil
}

// args holds the parsed flags.
type args struct {
	title, bg, textColor, align, out string
	subtitle, label, accent          optional
	help, version                    bool
}

// usageError is a problem with the options, reported on stderr with exit code 2.
type usageError struct{ message string }

func (e *usageError) Error() string { return e.message }

func stop(format string, a ...any) error { return &usageError{fmt.Sprintf(format, a...)} }

func parseArgs(argv []string) (args, error) {
	a := args{bg: "#111827", textColor: "auto", align: "left", out: "og.png"}
	var title optional
	fs := flag.NewFlagSet("og-image", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	for _, name := range []string{"t", "title"} {
		fs.Var(&title, name, "")
	}
	for _, name := range []string{"s", "subtitle"} {
		fs.Var(&a.subtitle, name, "")
	}
	for _, name := range []string{"l", "label"} {
		fs.Var(&a.label, name, "")
	}
	for _, name := range []string{"a", "accent"} {
		fs.Var(&a.accent, name, "")
	}
	for name, p := range map[string]*string{
		"b": &a.bg, "bg": &a.bg,
		"c": &a.textColor, "text-color": &a.textColor,
		"align": &a.align,
		"o":     &a.out, "out": &a.out,
	} {
		fs.StringVar(p, name, *p, "")
	}
	for _, name := range []string{"h", "help"} {
		fs.BoolVar(&a.help, name, false, "")
	}
	for _, name := range []string{"V", "version"} {
		fs.BoolVar(&a.version, name, false, "")
	}
	if err := fs.Parse(argv); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			a.help = true
			return a, nil
		}
		return a, stop("%v", err)
	}
	if a.help || a.version {
		return a, nil
	}
	if fs.NArg() > 0 {
		return a, stop("unexpected argument %q; quote text that has spaces", fs.Arg(0))
	}
	if !title.set {
		return a, stop("missing required flag --title")
	}
	a.title = title.value
	return a, nil
}

// plan is what cardFrom decided, plus warnings to print.
type plan struct {
	card     ogimage.Card
	warnings []string
}

func colorFlag(name, text string) (ogimage.RGB, error) {
	c, err := ogimage.ParseColor(text)
	if err != nil {
		return c, stop("--%s must be a hex color such as #1e40af or #fff, got %q", name, text)
	}
	return c, nil
}

// unsupportedChars returns each character of text the built-in font lacks, once, in order.
func unsupportedChars(text string) string {
	var seen strings.Builder
	for _, r := range text {
		if r == '\n' || ogimage.HasGlyph(r) || strings.ContainsRune(seen.String(), r) {
			continue
		}
		seen.WriteRune(r)
	}
	return seen.String()
}

// cardFrom turns parsed flags into a card, or explains which flag is wrong.
func cardFrom(a args) (plan, error) {
	var p plan
	if strings.TrimSpace(a.title) == "" {
		return p, stop("--title must not be empty")
	}
	bg, err := colorFlag("bg", a.bg)
	if err != nil {
		return p, err
	}
	fg := ogimage.ReadableOn(bg)
	if a.textColor != "auto" {
		if fg, err = colorFlag("text-color", a.textColor); err != nil {
			return p, err
		}
		if ratio := ogimage.Contrast(fg, bg); ratio < ogimage.MinContrast {
			tenths := int(ratio * 10)
			p.warnings = append(p.warnings, fmt.Sprintf(
				"text color %s on %s has contrast %d.%d:1, below the 4.5:1 WCAG AA minimum; --text-color auto picks %s",
				fg.Hex(), bg.Hex(), tenths/10, tenths%10, ogimage.ReadableOn(bg).Hex()))
		}
	}
	var accent *ogimage.RGB
	if a.accent.set {
		c, err := colorFlag("accent", a.accent.value)
		if err != nil {
			return p, err
		}
		accent = &c
	}
	var align ogimage.Align
	switch a.align {
	case "left":
		align = ogimage.AlignLeft
	case "center":
		align = ogimage.AlignCenter
	default:
		return p, stop("--align must be left or center, got %q", a.align)
	}
	if missing := unsupportedChars(a.title + a.subtitle.value + a.label.value); missing != "" {
		p.warnings = append(p.warnings, fmt.Sprintf("the built-in font has no glyph for %q; drawing ? instead", missing))
	}
	p.card = ogimage.Card{
		Title: a.title, Subtitle: a.subtitle.value, Label: a.label.value,
		BG: bg, FG: fg, Accent: accent, Align: align,
	}
	return p, nil
}

func writePNG(path string, b []byte) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return stop("could not create %s: %v", dir, errors.Unwrap(err))
		}
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return stop("could not write %s: %v", path, errors.Unwrap(err))
	}
	return nil
}

// run is the whole program; it returns the exit code.
func run(argv []string, stdout, stderr io.Writer) int {
	a, err := parseArgs(argv)
	if err == nil && a.help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if err == nil && a.version {
		fmt.Fprintln(stdout, "og-image", version)
		return 0
	}
	var p plan
	if err == nil {
		p, err = cardFrom(a)
	}
	if err != nil {
		fmt.Fprintf(stderr, "og-image: %v\nRun 'og-image --help' for usage.\n", err)
		return 2
	}
	for _, w := range p.warnings {
		fmt.Fprintf(stderr, "og-image: warning: %s\n", w)
	}
	drawn := ogimage.Draw(p.card)
	if drawn.Truncated {
		fmt.Fprintln(stderr, "og-image: warning: text did not fit at the smallest size and was cut with an ellipsis; shorten the title, subtitle or label")
	}
	png, err := ogimage.EncodePNG(drawn.Pixels)
	if err != nil {
		fmt.Fprintf(stderr, "og-image: could not encode PNG: %v\n", err)
		return 2
	}
	if err := writePNG(a.out, png); err != nil {
		fmt.Fprintf(stderr, "og-image: %v\n", err)
		return 2
	}
	// The PNG is already written, so a closed stdout is reported but not treated as failure.
	if _, err := fmt.Fprintf(stdout, "wrote %s (1200x630 PNG, %d bytes)\n", a.out, len(png)); err != nil {
		fmt.Fprintf(stderr, "og-image: wrote %s but could not print to stdout: %v\n", a.out, err)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
