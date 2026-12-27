package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"flag"
	"fmt"
	"hash/crc32"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/launch-week.png from the built binary")

// golden is the card shown in the README. It was written by blood-og-image, so matching it
// shows that both versions draw the same pixels.
const golden = "../../testdata/launch-week.png"

// samePixels reports whether two PNGs decode to the same opaque pixels. Bytes are not
// compared because Go's PNG encoder may compress differently between Go releases.
func samePixels(a, b []byte) (bool, error) {
	ia, err := png.Decode(bytes.NewReader(a))
	if err != nil {
		return false, err
	}
	ib, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return false, err
	}
	if ia.Bounds() != ib.Bounds() {
		return false, nil
	}
	r := ia.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1, a1 := ia.At(x, y).RGBA()
			r2, g2, b2, a2 := ib.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
				return false, nil
			}
		}
	}
	return true, nil
}

// buildBinary compiles og-image into a temporary folder.
func buildBinary(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping the end-to-end test in -short mode")
	}
	bin := filepath.Join(t.TempDir(), "og-image")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// checkPNG validates a PNG without the image/png package: the signature, every chunk CRC,
// that IHDR says 1200x630 8-bit RGB or RGBA, that IDAT inflates to exactly the bytes the
// header implies with valid row filters, and that the file ends with IEND.
func checkPNG(data []byte) error {
	if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		return fmt.Errorf("bad signature")
	}
	type chunk struct {
		kind string
		body []byte
	}
	var chunks []chunk
	for pos := 8; pos < len(data); {
		if pos+12 > len(data) {
			return fmt.Errorf("truncated chunk")
		}
		n := int(binary.BigEndian.Uint32(data[pos:]))
		if n < 0 || pos+12+n > len(data) {
			return fmt.Errorf("truncated chunk")
		}
		kind, body := data[pos+4:pos+8], data[pos+8:pos+8+n]
		if crc32.ChecksumIEEE(data[pos+4:pos+8+n]) != binary.BigEndian.Uint32(data[pos+8+n:]) {
			return fmt.Errorf("bad CRC in %q", kind)
		}
		chunks = append(chunks, chunk{string(kind), body})
		pos += 12 + n
	}
	if len(chunks) == 0 || chunks[0].kind != "IHDR" || len(chunks[0].body) != 13 {
		return fmt.Errorf("IHDR is not first")
	}
	if chunks[len(chunks)-1].kind != "IEND" {
		return fmt.Errorf("IEND is not last")
	}
	h := chunks[0].body
	w, ht := binary.BigEndian.Uint32(h), binary.BigEndian.Uint32(h[4:])
	if w != 1200 || ht != 630 {
		return fmt.Errorf("size is %dx%d, want 1200x630", w, ht)
	}
	depth, color := h[8], h[9]
	if depth != 8 || (color != 2 && color != 6) || h[10] != 0 || h[11] != 0 || h[12] != 0 {
		return fmt.Errorf("unexpected format depth=%d color=%d interlace=%d", depth, color, h[12])
	}
	var idat []byte
	for _, c := range chunks {
		if c.kind == "IDAT" {
			idat = append(idat, c.body...)
		}
	}
	zr, err := zlib.NewReader(bytes.NewReader(idat))
	if err != nil {
		return err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return err
	}
	channels := 3
	if color == 6 {
		channels = 4
	}
	stride := 1 + int(w)*channels
	if want := int(ht) * stride; len(raw) != want {
		return fmt.Errorf("pixel data is %d bytes, want %d", len(raw), want)
	}
	for y := 0; y < int(ht); y++ {
		if raw[y*stride] > 4 {
			return fmt.Errorf("bad row filter type")
		}
	}
	return nil
}

func TestCheckPNGCatchesCorruptFiles(t *testing.T) {
	good, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkPNG(good); err != nil {
		t.Fatalf("golden fixture: %v", err)
	}
	flipped := bytes.Clone(good)
	flipped[len(flipped)/2] ^= 0xff
	for name, b := range map[string][]byte{
		"truncated":   good[:len(good)-20],
		"flipped bit": flipped,
		"not a PNG":   []byte("GIF89a"),
	} {
		if checkPNG(b) == nil {
			t.Errorf("checkPNG accepted a %s file", name)
		}
	}
}

func TestEndToEnd(t *testing.T) {
	bin := buildBinary(t)
	out := t.TempDir()
	path := func(name string) string { return filepath.Join(out, name) }
	ogImage := func(args ...string) (code int, stdout, stderr string) {
		t.Helper()
		cmd := exec.Command(bin, args...)
		var o, e bytes.Buffer
		cmd.Stdout, cmd.Stderr = &o, &e
		err := cmd.Run()
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), o.String(), e.String()
		} else if err != nil {
			t.Fatal(err)
		}
		return 0, o.String(), e.String()
	}
	mustRun := func(args ...string) {
		t.Helper()
		if code, _, stderr := ogImage(args...); code != 0 {
			t.Fatalf("og-image %q exited %d: %s", args, code, stderr)
		}
	}
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(path(name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	mustRun("--title", "Ship faster with fewer meetings", "--subtitle", "How async standups saved us 6 hours a week",
		"--label", "example.com/blog", "--bg", "#0f172a", "--accent", "#f97316", "-o", path("a.png"))
	mustRun("-t", "Ship faster with more meetings", "-s", "How async standups saved us 6 hours a week",
		"-l", "example.com/blog", "-b", "#0f172a", "-a", "#f97316", "-o", path("b.png"))
	mustRun("-t", "The complete guide to writing landing page headlines that convert visitors into customers without sounding like every other SaaS homepage",
		"-b", "#fde047", "-o", path("nested/dir/long.png"))
	mustRun("-t", "Café crème — día 1", "--align", "center", "-b", "#fff", "-c", "#1e40af", "-o", path("c.png"))

	t.Run("every file is a valid 1200x630 PNG", func(t *testing.T) {
		for _, name := range []string{"a.png", "b.png", "nested/dir/long.png", "c.png"} {
			if err := checkPNG(read(name)); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	})

	t.Run("different titles give different images", func(t *testing.T) {
		if bytes.Equal(read("a.png"), read("b.png")) {
			t.Error("a.png and b.png are identical")
		}
	})

	t.Run("same options give identical bytes", func(t *testing.T) {
		mustRun("--title", "Ship faster with fewer meetings", "--subtitle", "How async standups saved us 6 hours a week",
			"--label", "example.com/blog", "--bg", "#0f172a", "--accent", "#f97316", "-o", path("a2.png"))
		if !bytes.Equal(read("a.png"), read("a2.png")) {
			t.Error("a.png and a2.png differ")
		}
	})

	t.Run("output matches the golden fixture", func(t *testing.T) {
		code, stdout, _ := ogImage("-t", "Launch week: five features in five days", "-s", "Day 1: a faster dashboard",
			"-l", "acme.dev", "-b", "#1e40af", "-a", "#facc15", "-o", path("golden.png"))
		got := read("golden.png")
		if code != 0 || stdout != fmt.Sprintf("wrote %s (1200x630 PNG, %d bytes)\n", path("golden.png"), len(got)) {
			t.Errorf("exit %d, stdout %q", code, stdout)
		}
		if *update {
			if err := os.WriteFile(golden, got, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("updated %s", golden)
			return
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatal(err)
		}
		same, err := samePixels(got, want)
		if err != nil {
			t.Fatal(err)
		}
		if !same {
			t.Errorf("output pixels differ from %s; run go test ./cmd/og-image -update after an intended change", golden)
		}
		other, _ := os.ReadFile(path("a.png"))
		if same, _ := samePixels(other, want); same {
			t.Error("a different card matched the golden fixture")
		}
	})

	t.Run("bad color exits 2, names the flag and writes nothing", func(t *testing.T) {
		code, _, stderr := ogImage("-t", "x", "-b", "navy", "-o", path("x.png"))
		if code != 2 || !strings.Contains(stderr, "--bg") {
			t.Errorf("exit %d, stderr %q", code, stderr)
		}
		if _, err := os.Stat(path("x.png")); !os.IsNotExist(err) {
			t.Error("x.png was written")
		}
	})

	t.Run("missing --title exits 2", func(t *testing.T) {
		if code, _, _ := ogImage("-o", path("y.png")); code != 2 {
			t.Errorf("exit %d", code)
		}
	})

	t.Run("--help exits 0 and lists every flag", func(t *testing.T) {
		code, stdout, _ := ogImage("--help")
		for _, f := range []string{"--title", "--subtitle", "--label", "--bg", "--text-color", "--accent", "--align", "--out"} {
			if !strings.Contains(stdout, f) {
				t.Errorf("--help does not mention %s", f)
			}
		}
		if code != 0 {
			t.Errorf("exit %d", code)
		}
	})

	t.Run("truncation is reported, not silent", func(t *testing.T) {
		code, _, stderr := ogImage("-t", strings.Repeat("overflow ", 120), "-o", path("cut.png"))
		if code != 0 || !strings.Contains(stderr, "cut with an ellipsis") {
			t.Errorf("exit %d, stderr %q", code, stderr)
		}
	})

	t.Run("missing glyphs and low contrast are warned about", func(t *testing.T) {
		code, _, stderr := ogImage("-t", "Hello 世界", "-b", "#fff", "-c", "#eee", "-o", path("warn.png"))
		if code != 0 || !strings.Contains(stderr, `no glyph for "世界"`) || !strings.Contains(stderr, "below the 4.5:1 WCAG AA minimum") {
			t.Errorf("exit %d, stderr %q", code, stderr)
		}
	})
}
