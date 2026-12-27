package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ogimage "github.com/coreyhaines31/go-og-image"
)

func argsWith(title, bg, textColor string) args {
	return args{title: title, bg: bg, textColor: textColor, align: "left", out: "og.png"}
}

func TestAutoTextColorComesFromTheBackground(t *testing.T) {
	p, err := cardFrom(argsWith("Hello", "#ffffff", "auto"))
	if err != nil {
		t.Fatal(err)
	}
	if p.card.FG != ogimage.Dark || len(p.warnings) != 0 {
		t.Errorf("fg %v, warnings %q", p.card.FG, p.warnings)
	}
}

func TestExplicitTextColorIsKeptAndLowContrastIsWarnedAbout(t *testing.T) {
	p, err := cardFrom(argsWith("Hello", "#777777", "#888888"))
	if err != nil {
		t.Fatal(err)
	}
	if p.card.FG != (ogimage.RGB{R: 0x88, G: 0x88, B: 0x88}) {
		t.Errorf("fg = %v", p.card.FG)
	}
	if len(p.warnings) != 1 || !strings.Contains(p.warnings[0], "contrast 1.2:1, below the 4.5:1") {
		t.Errorf("warnings = %q", p.warnings)
	}
	ok, err := cardFrom(argsWith("Hello", "#000000", "#ffffff"))
	if err != nil || len(ok.warnings) != 0 {
		t.Errorf("white on black: %v, %q", err, ok.warnings)
	}
}

func TestBadFlagsAreRefusedWithTheFlagsName(t *testing.T) {
	right := argsWith("Hello", "#000", "auto")
	right.align = "right"
	badAccent := argsWith("Hello", "#000", "auto")
	badAccent.accent = optional{value: "", set: true}
	cases := []struct {
		a    args
		want string
	}{
		{argsWith("Hello", "navy", "auto"), `--bg must be a hex color such as #1e40af or #fff, got "navy"`},
		{right, `--align must be left or center, got "right"`},
		{argsWith("   ", "#000", "auto"), "--title must not be empty"},
		{argsWith("Hi", "#000", "#ggg"), "--text-color"},
		{badAccent, "--accent"},
	}
	for _, c := range cases {
		_, err := cardFrom(c.a)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("cardFrom(%+v) error = %v, want %q", c.a, err, c.want)
		}
	}
}

func TestCharactersTheFontLacksAreReported(t *testing.T) {
	a := argsWith("Hello 世界", "#000", "auto")
	a.label = optional{value: "世 again", set: true}
	p, err := cardFrom(a)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.warnings) != 1 || !strings.Contains(p.warnings[0], `"世界"`) {
		t.Errorf("warnings = %q", p.warnings)
	}
	q, err := cardFrom(argsWith("Crème brûlée — 50% off…\nline two", "#000", "auto"))
	if err != nil || len(q.warnings) != 0 {
		t.Errorf("Latin text: %v, %q", err, q.warnings)
	}
}

func TestParseArgsShortAndLongFlagsAndLastWins(t *testing.T) {
	a, err := parseArgs([]string{"-t", "One", "--title=Two", "-s", "Sub", "--label", "x.dev",
		"-b", "#fff", "--bg", "#000", "-c", "#eee", "-a", "#f00", "--align", "center", "-o", "a/b.png"})
	if err != nil {
		t.Fatal(err)
	}
	want := args{title: "Two", bg: "#000", textColor: "#eee", align: "center", out: "a/b.png",
		subtitle: optional{"Sub", true}, label: optional{"x.dev", true}, accent: optional{"#f00", true}}
	if a != want {
		t.Errorf("parseArgs = %+v\nwant %+v", a, want)
	}
	d, err := parseArgs([]string{"--title", "x"})
	if err != nil || d.bg != "#111827" || d.textColor != "auto" || d.align != "left" || d.out != "og.png" || d.accent.set {
		t.Errorf("defaults = %+v, %v", d, err)
	}
}

func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		argv     []string
		code     int
		inStdout string
		inStderr string
	}{
		{[]string{"--help"}, 0, "Usage: og-image --title TEXT", ""},
		{[]string{"-h"}, 0, "--text-color HEX", ""},
		{[]string{"--version"}, 0, "og-image 0.1.0", ""},
		{[]string{"-o", filepath.Join(dir, "x.png")}, 2, "", "missing required flag --title"},
		{[]string{"--title"}, 2, "", "flag needs an argument"},
		{[]string{"--nope", "-t", "x"}, 2, "", "provided but not defined: -nope"},
		{[]string{"-t", "Hello", "world"}, 2, "", `unexpected argument "world"`},
		{[]string{"-t", "x", "-b", "navy", "-o", filepath.Join(dir, "x.png")}, 2, "", "--bg"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		code := run(c.argv, &stdout, &stderr)
		if code != c.code || !strings.Contains(stdout.String(), c.inStdout) || !strings.Contains(stderr.String(), c.inStderr) {
			t.Errorf("run(%q) = %d\nstdout: %s\nstderr: %s", c.argv, code, stdout.String(), stderr.String())
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "x.png")); !os.IsNotExist(err) {
		t.Error("a failed run wrote a file")
	}
}

func TestRunWritesThePNGCreatingMissingFolders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "cards", "launch.png")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-t", "Launch week", "-b", "#1e40af", "-o", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width != 1200 || cfg.Height != 630 {
		t.Fatalf("DecodeConfig = %+v, %v", cfg, err)
	}
	if want := "wrote " + path + " (1200x630 PNG, "; !strings.HasPrefix(stdout.String(), want) || stderr.Len() != 0 {
		t.Errorf("stdout %q, stderr %q", stdout.String(), stderr.String())
	}
}

func TestRunReportsAPathItCannotWrite(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-t", "x", "-o", dir}, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "could not write "+dir) {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

func TestRunSucceedsWhenStdoutIsClosedAfterWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "og.png")
	var stderr bytes.Buffer
	if code := run([]string{"-t", "x", "-o", path}, brokenWriter{}, &stderr); code != 0 || !strings.Contains(stderr.String(), "could not print to stdout") {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
	if _, err := os.Stat(path); err != nil {
		t.Error(err)
	}
}
