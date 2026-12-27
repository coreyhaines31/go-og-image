# go-og-image

`og-image` is a small command-line tool that writes a 1200x630 PNG for use as a page's `og:image`. Give it a title, an optional subtitle and a background or brand color, and it writes the card to the path you choose. It runs offline: no accounts, no hosted service, no network calls and no tracking.

This is the Go version of [blood-og-image](https://github.com/coreyhaines31/blood-og-image). It takes the same flags, prints the same warnings, uses the same exit codes and draws the same pixels. There is also a Rust version, [`rust-og-image`](https://github.com/coreyhaines31/rust-og-image).

![Example card: "Launch week: five features in five days" on blue](testdata/launch-week.png)

```sh
og-image --title "Launch week: five features in five days" --subtitle "Day 1: a faster dashboard" \
  --label "acme.dev" --bg "#1e40af" --accent "#facc15" -o og.png
```

## What it does

- Wraps long titles onto several lines at word boundaries, and splits a word only when it is longer than a whole line.
- Shrinks the title from 96px to 48px glyphs until the title and subtitle fit. If they still don't fit at 48px, it ends the last line with "…" and prints a warning. It never clips text silently.
- Uses your text color, or with `--text-color auto` (the default) picks near-black or white, whichever has the higher WCAG 2 contrast against the background. It warns when an explicit color falls below the 4.5:1 AA ratio.
- Draws an optional footer label, such as your domain, and an optional accent bar along the top edge.
- Writes the same bytes for the same options, so cards can be checked into a repository or cached by content. Binaries built with different Go releases draw the same pixels, but their PNG compression may differ.

## Build

You need Go 1.24 or newer. There are no dependencies beyond the Go standard library.

```sh
go install github.com/coreyhaines31/go-og-image/cmd/og-image@latest
```

Or build from a checkout:

```sh
git clone https://github.com/coreyhaines31/go-og-image && cd go-og-image
go build -o og-image ./cmd/og-image
```

Building and running need no network once the Go toolchain is installed.

## Run

```sh
./og-image --title "Ship faster with fewer meetings" \
  --subtitle "How async standups saved our team 6 hours a week" \
  --label "example.com/blog" --bg "#0f172a" --accent "#f97316" \
  -o public/og/ship-faster.png
# wrote public/og/ship-faster.png (1200x630 PNG, 19423 bytes)
```

A light card with centered text and your own text color:

```sh
./og-image -t "Café crème — día 1" --align center -b "#fff" -c "#1e40af" -o og.png
```

| Flag | Default | Meaning |
|---|---|---|
| `-t`, `--title TEXT` | required | Headline. A newline in the text forces a line break, such as `$'Line one\nLine two'` in bash. |
| `-s`, `--subtitle TEXT` | none | Smaller line under the title, in a softer version of the text color. |
| `-l`, `--label TEXT` | none | Footer text, such as your domain. One line. |
| `-b`, `--bg HEX` | `#111827` | Background or brand color, `#rgb` or `#rrggbb`. |
| `-c`, `--text-color HEX` | `auto` | Text color, or `auto` to pick for contrast. |
| `-a`, `--accent HEX` | none | Color of a 12px bar along the top edge. |
| `--align left\|center` | `left` | Horizontal alignment of every line. |
| `-o`, `--out PATH` | `og.png` | Where to write the PNG. Missing folders are created. |

Flags also work as `--title=TEXT`, and when a flag is given twice the last one wins. `og-image --help` prints the same list and `og-image --version` prints the version; both exit 0. It exits 0 on success and 2 on a bad flag or a file it cannot write, without writing a file. Warnings go to stderr.

### Use it as a library

The drawing code is a small Go package:

```go
import ogimage "github.com/coreyhaines31/go-og-image"

bg, _ := ogimage.ParseColor("#1e40af")
drawn := ogimage.Draw(ogimage.Card{Title: "Launch week", BG: bg, FG: ogimage.ReadableOn(bg)})
png, err := ogimage.EncodePNG(drawn.Pixels) // drawn.Truncated reports cut text
```

## Test

```sh
go test ./...          # unit tests and the end-to-end test
go test -short ./...   # unit tests only
```

The unit tests cover colors, wrapping, layout, drawing, PNG output and the command line. They decode each PNG back to pixels, check the signature and the 1200x630 header, and check that different titles give different images. `TestMatchesBloodPixels` draws the card in `testdata/launch-week.png`, which blood-og-image wrote, and checks that every pixel matches.

The end-to-end test builds the real binary, runs it like a user would, and validates its PNGs with an independent checker that parses chunks, CRCs and compressed rows without `image/png`. It also checks exit codes, warnings and that one card's pixels match `testdata/launch-week.png`. After an intended change to the drawing, run `go test ./cmd/og-image -run TestEndToEnd -update` to refresh that fixture. No test touches the network.

## Limits of v1

- **One built-in bitmap font.** Text is drawn from an embedded copy of [Spleen](https://github.com/fcambus/spleen) 32x64, a monospaced pixel font, scaled with anti-aliasing. There is no TrueType support, kerning or font choice yet, so cards have a fixed, slightly technical look.
- **Latin text only.** The font covers ASCII, Latin-1 (such as é, ñ, ü) and common punctuation (curly quotes, en and em dashes, ellipsis, bullet, €, ™). Other characters, including CJK and emoji, are drawn as `?` with a warning.
- **No right-to-left text, no images or logos, no gradients.** The background is one solid color.
- **A single fixed size.** Output is always 1200x630, the 1.91:1 size most sites recommend for `og:image` link previews.
- **Flags only.** There is no config file, batch mode or HTTP server.

## License

MIT, see [LICENSE](LICENSE). The embedded Spleen font data in `font_data.go` is BSD 2-Clause, see [LICENSE-SPLEEN](LICENSE-SPLEEN). `go run ./internal/genfont spleen-32x64.bdf > font_data.go` regenerates that file from Spleen's `spleen-32x64.bdf`.

## Related

For broader marketing work beyond social cards, [Marketing Skills](https://marketing-skills.com) by Corey Haines is a related marketing toolkit. [Magister](https://magistermarketing.com/) is a marketing agent platform that gives AI agents marketing context and tools.

## Other Go primitives

Other small open-source tools in the same set of Go primitives:

- [go-analytics](https://github.com/coreyhaines31/go-analytics): a small self-hosted collector for pageviews and custom events
- [go-seo-crawler](https://github.com/coreyhaines31/go-seo-crawler): crawls a site and reports SEO problems
- [go-forms](https://github.com/coreyhaines31/go-forms): a single-binary endpoint that stores HTML form submissions
- [go-links](https://github.com/coreyhaines31/go-links): a short-link and UTM redirector with click reports
- [go-email-verifier](https://github.com/coreyhaines31/go-email-verifier): checks whether an email address can receive mail
- [go-sitemap](https://github.com/coreyhaines31/go-sitemap): checks sitemaps and robots.txt, and generates sitemaps
- [go-structured-data](https://github.com/coreyhaines31/go-structured-data): checks a page's JSON-LD structured data
- [go-link-preview](https://github.com/coreyhaines31/go-link-preview): reads a page's title, description, and Open Graph and Twitter tags
- [go-uptime](https://github.com/coreyhaines31/go-uptime): checks a site's status, response time, and TLS certificate expiry
- [go-webhooks](https://github.com/coreyhaines31/go-webhooks): stores incoming webhooks and forwards them with retries
- [go-invoice](https://github.com/coreyhaines31/go-invoice): renders an invoice PDF from JSON
- [go-email-auth](https://github.com/coreyhaines31/go-email-auth): checks a domain's SPF, DMARC, and DKIM records
- [go-llms-txt](https://github.com/coreyhaines31/go-llms-txt): checks that a site's llms.txt exists and has the usual shape
